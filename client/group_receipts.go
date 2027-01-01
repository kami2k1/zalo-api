package client

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/kami2k1/zalo-api/internal/endpoints"
	"github.com/kami2k1/zalo-api/model"
)

// GetMemberStatus requests read and delivery cursors, keyed by member ID.
// The group endpoint expects member IDs in ids, not message IDs.
func (s *GroupService) GetMemberStatus(ctx context.Context, group model.ID, members []model.ID) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if e := requireGroupID(group); e != nil {
		return nil, e
	}
	if len(members) == 0 {
		return nil, errors.New("zalo: missing group members")
	}
	for _, id := range members {
		if id.IsEmpty() || id == "0" {
			return nil, errors.New("zalo: invalid group member")
		}
	}
	raw, e := json.Marshal(map[string]any{"data": []map[string]any{{"tId": group.StripGroupPrefix(), "ids": members}}})
	if e != nil {
		return nil, e
	}
	env, e := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroup, "/api/group/getStatusMsg", 12017, map[string]any{"param": string(raw)}, nil)
	if e != nil {
		return nil, e
	}
	if e = checkEnvelope(env, 12017); e != nil {
		return nil, e
	}
	return env.Data, nil
}

func receiptRoster(info *model.GroupInfo, self model.ID) []model.ID {
	var ids []model.ID
	seen := map[model.ID]bool{}
	add := func(id model.ID) {
		if id.IsEmpty() || id == "0" || id == self || seen[id] {
			return
		}
		seen[id] = true
		ids = append(ids, id)
	}
	for _, id := range info.MemberIDs {
		add(id)
	}
	for _, member := range info.CurrentMems {
		add(member.UID)
	}
	if len(ids) == 0 {
		var raw struct {
			TopMember []model.MiniProfile `json:"topMember"`
		}
		if json.Unmarshal(info.Raw, &raw) == nil {
			for _, member := range raw.TopMember {
				add(member.UID)
			}
		}
	}
	return ids
}
