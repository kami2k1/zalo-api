package client

import (
	"encoding/json"
	"testing"
)

func TestGroupReadDoesNotNameDeliveryOnlyPeers(t *testing.T) {
	for _, tc := range []struct {
		name              string
		raw               string
		group, seen, read bool
		want              []string
	}{
		{"group flag with unnamed reader", `{"groupId":51,"msgId":62,"seen":1,"deliveredUids":[12,13]}`, false, false, true, nil},
		{"group seen envelope", `{"idTo":"g51","msgId":62,"deliveredUids":[12,13]}`, true, true, true, nil},
		{"explicit readers", `{"groupId":51,"msgId":62,"seenUids":[11,14],"deliveredUids":[12,13,14]}`, true, true, true, []string{"14"}},
		{"group delivery", `{"groupId":51,"msgId":62,"seen":0,"deliveredUids":[11,12,13]}`, true, false, false, []string{"12", "13"}},
		{"direct peer from delivery", `{"msgId":62,"seen":1,"deliveredUids":[11,12]}`, false, false, true, []string{"12"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v, ok := DecodeMessageReceipt(json.RawMessage(tc.raw), "11", tc.group, tc.seen)
			if !ok || v.Seen != tc.read || len(v.UIDs) != len(tc.want) {
				t.Fatalf("seen=%v peers=%v accepted=%v, want seen=%v peers=%v", v.Seen, v.UIDs, ok, tc.read, tc.want)
			}
			for i, uid := range v.UIDs {
				if uid.String() != tc.want[i] {
					t.Fatalf("peer %d is %s, want %s", i, uid, tc.want[i])
				}
			}
		})
	}
}
