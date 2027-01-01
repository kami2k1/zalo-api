package client

import (
	"encoding/json"
	"testing"
)

func TestMultiGroupInfoRetainsPerGroupFields(t *testing.T) {
	for _, src := range []string{
		`{"gridInfoMap":{"9":{"name":"One","topMember":[{"id":7,"isAdmin":true}],"visibility":1},"10":null}}`,
		`{"9":{"name":"One","topMember":[{"id":7,"isAdmin":true}],"visibility":1}}`,
	} {
		groups, err := decodeMultiGroupInfo([]byte(src))
		if err != nil || len(groups) != 1 {
			t.Fatalf("entries=%d err=%v", len(groups), err)
		}
		var fields map[string]json.RawMessage
		if g := groups["9"]; g.Name != "One" || json.Unmarshal(g.Raw, &fields) != nil ||
			string(fields["visibility"]) != "1" || len(fields["topMember"]) == 0 || fields["setting"] != nil {
			t.Fatal("missing, synthesized or combined role fields")
		}
	}
	groups, err := decodeMultiGroupInfo([]byte(`{"gridInfoMap":{}}`))
	if err != nil || len(groups) != 0 {
		t.Fatal("empty wrapper treated as a group")
	}
}
