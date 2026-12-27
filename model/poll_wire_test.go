package model

import (
	"encoding/json"
	"testing"
)

func TestPollPCFieldsAndLegacyArchives(t *testing.T) {
	for _, tc := range []struct {
		name, data string
		hidden     bool
		votes      int
		voted      string
	}{
		{"anonymous", `{"is_hide_vote_preview":true,"options":[{"votes":7,"voted":true}]}`, true, 7, "true"},
		{"explicit zero", `{"is_hide_vote_preview":false,"hide_vote_preview":true,"options":[{"vote":7,"votes":0,"voted":false}]}`, false, 0, "false"},
		{"legacy archive", `{"hide_vote_preview":true,"options":[{"vote":3}]}`, true, 3, "null"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := []byte(tc.data)
			for pass := 0; pass < 2; pass++ {
				var p Poll
				if err := json.Unmarshal(data, &p); err != nil {
					t.Fatal(err)
				}
				if p.HideVotePreview != tc.hidden || len(p.Options) != 1 || p.Options[0].Votes != tc.votes {
					t.Fatalf("pass %d: poll decoded as %+v", pass, p)
				}
				voted, err := json.Marshal(p.Options[0].Voted)
				if err != nil || string(voted) != tc.voted {
					t.Fatalf("pass %d: voted=%s err=%v", pass, voted, err)
				}
				data, err = json.Marshal(p)
				if err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}
