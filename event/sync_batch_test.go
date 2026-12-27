package event

import (
	"encoding/json"
	"testing"
)

func TestSyncBatchFlexibleNumbers(t *testing.T) {
	for _, raw := range []string{
		`{"syncId":"s","idx":"3","totalChunks":"4","err":"0","isLast":"1","batchType":2,"msgUrl":"https://example.invalid/file","scopes":[{"partition":9007199254740993,"from":"12","to":9207199254740993}]}`,
		`{"syncId":"s","idx":3,"totalChunks":4,"err":0,"isLast":true,"batchType":2,"msgUrl":"https://example.invalid/file","scopes":[{"partition":"9007199254740993","from":12,"to":"9207199254740993"}]}`,
	} {
		s := SyncState{Data: json.RawMessage(raw)}
		b, err := s.DecodeUploadBatch()
		if err != nil || b.SyncID != "s" || b.Idx != 3 || !b.IsLast || b.TotalChunks != 4 || b.MsgURL == "" || len(b.Scopes) != 1 || b.Scopes[0] != (SyncV2Scope{Partition: "9007199254740993", From: 12, To: 9207199254740993}) {
			t.Fatalf("batch: %+v, err=%v", b, err)
		}
	}
	for _, raw := range []string{`{"idx":"a"}`, `{"idx":1.5}`, `{"err":{}}`, `{"scopes":[{"from":"bad"}]}`, `{"isLast":4}`, `{"totalChunks":-1}`} {
		if _, err := (SyncState{Data: json.RawMessage(raw)}).DecodeUploadBatch(); err == nil {
			t.Errorf("accepted %s", raw)
		}
	}
}
