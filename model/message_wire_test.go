package model

import (
	"encoding/json"
	"testing"
)

func TestMessageCountUnreadOptionalMetadata(t *testing.T) {
	var m Message
	for _, tc := range []struct {
		ext  string
		skip bool
	}{
		{`{"countUnread":0}`, true},
		{`"{\"countUnread\":\"0\"}"`, true},
		{`{"countUnread":false}`, true},
		{`{"countUnread":1}`, false},
		{`{"countUnread":null}`, false},
		{`"malformed"`, false},
		{`null`, false},
		{`{}`, false},
	} {
		if err := json.Unmarshal([]byte(`{"msgId":"91","paramsExt":`+tc.ext+`}`), &m); err != nil || m.SkipUnread != tc.skip {
			t.Fatalf("paramsExt %s: skip=%t err=%v", tc.ext, m.SkipUnread, err)
		}
	}
}

func TestMessageWireUnmarshalPopulatesDecodedFields(t *testing.T) {
	var got Message
	raw := []byte(`{"msgId":1234567890123456789,"cliMsgId":"c1","msgType":"webchat","uidFrom":"42","idTo":"99","ts":"1700000000123","content":"hello","quote":{"ownerId":"42","cliMsgId":"q1","globalMsgId":"987654321012345678","cliMsgType":7,"ts":1699999999000,"msg":"quoted","attach":"{\"href\":\"x\"}"}}`)
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got.MsgID != ID("1234567890123456789") || got.Content != "hello" || got.TimestampMS != 1700000000123 || got.Timestamp.UnixMilli() != got.TimestampMS {
		t.Fatalf("message = %+v", got)
	}
	quote := got.QuoteRef()
	if quote.OwnerUID != ID("42") || quote.MsgID != ID("987654321012345678") || quote.CliMsgID != "q1" || quote.CliMsgType != 7 || quote.Timestamp != 1699999999000 {
		t.Fatalf("quote ref = %+v", quote)
	}
	if len(got.Raw) == 0 || len(got.RawContent) == 0 {
		t.Fatal("expected raw message and content to be preserved")
	}
}

func TestMessageWireUnmarshalAttachmentContent(t *testing.T) {
	var got Message
	if err := json.Unmarshal([]byte(`{"msgId":"1","uidFrom":"2","idTo":"3","msgType":"share.link","content":{"href":"https://example.test","title":"Title","description":"Desc","thumb":"thumb","params":"p"}}`), &got); err != nil {
		t.Fatal(err)
	}
	if got.Content != "Title" || got.Link == nil || got.Link.URL != "https://example.test" || got.Attachment == nil || got.Attachment.Title != "Title" {
		t.Fatalf("message content = %+v", got)
	}
}

func TestMsgTypePCCliMsgTypeAndLegacyCompat(t *testing.T) {
	cases := []struct {
		typ    MsgType
		legacy int
		pc     int
	}{
		{MsgTypeText, 1, 1},
		{MsgTypeVoice, 3, 31},
		{MsgTypePhoto, 2, 32},
		{MsgTypeSticker, 4, 36},
		{MsgType("chat.doodle"), 1, 37},
		{MsgTypeContact, 17, 38},
		{MsgTypeLink, 1, 40},
		{MsgTypeLocation, 6, 43},
		{MsgTypeVideo, 5, 44},
		{MsgTypeUndo, 1, 45},
		{MsgTypeFile, 19, 46},
		{MsgTypeGIF, 7, 49},
	}
	for _, tc := range cases {
		if got := tc.typ.CliMsgType(); got != tc.legacy {
			t.Errorf("%s.CliMsgType() = %d, want legacy %d", tc.typ, got, tc.legacy)
		}
		if got := tc.typ.PCCliMsgType(); got != tc.pc {
			t.Errorf("%s.PCCliMsgType() = %d, want PC %d", tc.typ, got, tc.pc)
		}
	}
}

func TestMsgTypeReactionMsgTypeMatchesZaloPC(t *testing.T) {
	cases := []struct {
		typ  MsgType
		want int
	}{
		{MsgTypeText, 1},
		{MsgTypePhoto, 2},
		{MsgTypeVoice, 3},
		{MsgTypeSticker, 4},
		{MsgTypeDoodle, 5},
		{MsgTypeContact, 6},
		{MsgTypeGIF, 7},
		{MsgTypeLocation, 17},
		{MsgTypeVideo, 18},
		{MsgTypeFile, 19},
		{MsgTypeUndo, 20},
		{MsgTypeOA, 21},
		{MsgType("unknown"), 1},
	}
	for _, tc := range cases {
		if got := tc.typ.ReactionMsgType(); got != tc.want {
			t.Errorf("%s.ReactionMsgType() = %d, want %d", tc.typ, got, tc.want)
		}
	}
}

func TestMessageWireOAArrayPayloadDecodesCleanly(t *testing.T) {
	raw := []byte(`{
		"msgId": "9007199254741234",
		"cliMsgId": "1734567890",
		"msgType": "chat.list.action",
		"uidFrom": "333444",
		"idTo": "999",
		"ts": "1734567890123",
		"content": [
			{"type":"l.a.item","title":"Item 1"},
			{"type":"l.a.header.full","title":"\uD83D\uDCB3 \u0110\u1EB7c quy\u1EC1n tr\u1ECDn \u0111\u1EDDi","thumb":"https://img.example/oa.jpg","href":"https://vib.com.vn"}
		]
	}`)
	var msg Message
	if err := json.Unmarshal(raw, &msg); err != nil {
		t.Fatalf("unmarshal OA array message: %v", err)
	}
	wantTitle := "💳 Đặc quyền trọn đời"
	if msg.Content != wantTitle {
		t.Fatalf("Content = %q, want %q", msg.Content, wantTitle)
	}
	if msg.Attachment == nil || msg.Attachment.Thumb != "https://img.example/oa.jpg" || msg.Attachment.Href != "https://vib.com.vn" {
		t.Fatalf("unexpected OA attachment: %+v", msg.Attachment)
	}
	if len(msg.RawContent) == 0 || msg.RawContent[0] != '[' {
		t.Fatalf("expected RawContent to preserve original JSON array, got %s", msg.RawContent)
	}

	// Empty array or null content must not leak raw JSON strings into Content.
	for _, wire := range []string{
		`{"msgId":"1","msgType":"chat.list.action","content":[]}`,
		`{"msgId":"2","msgType":"webchat","content":null}`,
	} {
		var m Message
		if err := json.Unmarshal([]byte(wire), &m); err != nil {
			t.Fatal(err)
		}
		if m.Content != "" {
			t.Errorf("wire %s leaked Content=%q", wire, m.Content)
		}
	}
}
