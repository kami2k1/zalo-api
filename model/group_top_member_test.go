package model

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestGroupAdminPreviewIsPartialAndPreservesExplicitRevocation(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
		want []ID
	}{
		{"preview only", `{"creatorId":"1","topMember":[{"id":1,"isAdmin":true},{"id":"7","isAdmin":1},{"id":"7","isAdmin":true}]}`, []ID{"7"}},
		{"explicit flags", `{"adminIds":["4","7","8","9"],"topMember":[{"id":7,"isAdmin":false},{"id":8,"isAdmin":"0"},{"id":9},{"id":5,"isAdmin":"1"}]}`, []ID{"4", "9", "5"}},
		{"missing or unknown", `{"adminIds":[4],"topMember":[{"id":4,"isAdmin":null},{"id":3,"isAdmin":-1},{"id":"","isAdmin":true}]}`, []ID{"4"}},
		{"no roster", `{"creatorId":1,"topMember":null}`, nil},
		{"unsupported preview", `{"adminIds":["9"],"topMember":["9"]}`, []ID{"9"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var g GroupInfo
			if err := json.Unmarshal([]byte(tc.body), &g); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(g.AdminIDs, tc.want) {
				t.Fatalf("got %v want %v", g.AdminIDs, tc.want)
			}
			if tc.name == "preview only" && g.CreatorID != "1" {
				t.Fatal("missing creator")
			}
		})
	}
}

func TestGroupTypeAliasesAndExplicitZero(t *testing.T) {
	for _, tc := range []struct {
		body string
		want int
	}{
		{`{"groupType":"2"}`, 2},
		{`{"type":0,"groupType":1}`, 0},
		{`{"type":"3","groupType":0}`, 3},
		{`{"groupType":null}`, 0},
	} {
		var g GroupInfo
		if err := json.Unmarshal([]byte(tc.body), &g); err != nil || g.Type != tc.want {
			t.Fatalf("type=%d err=%v expected=%d", g.Type, err, tc.want)
		}
	}
}
