package model

import (
	"encoding/json"
	"testing"
)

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
