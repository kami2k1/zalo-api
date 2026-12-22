package model

import (
	"encoding/json"
	"testing"
)

func TestGroupInfoWireVersion(t *testing.T) {
	for _, raw := range []string{
		`{"groupId":"17","grid":"18","version":"9007199254740993","name":"Nhóm","totalMember":4}`,
		`{"grid":17,"version":9007199254740993,"name":"Nhóm","totalMember":4}`,
	} {
		var g GroupInfo
		if err := json.Unmarshal([]byte(raw), &g); err != nil || g.GroupID != "17" || g.Name != "Nhóm" || g.TotalMember != 4 || g.Version != "9007199254740993" {
			t.Fatalf("bad group metadata: %+v %v", g, err)
		}
	}
}
