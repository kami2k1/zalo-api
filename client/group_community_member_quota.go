package client

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/kami2k1/zalo-api/internal/endpoints"
	"github.com/kami2k1/zalo-api/model"
)

// CommunityMemberQuota describes a particular successor. OthersCanUpgrade
// allows the UI to offer a different member. It never qualifies this one.
type CommunityMemberQuota struct {
	CanUpgrade       bool            `json:"canUpgr"`
	OthersCanUpgrade bool            `json:"othersCanUpgr"`
	Content          json.RawMessage `json:"content,omitempty"`
}

// CheckQuotaCommunityMember checks the selected member before transferring
// community ownership. The PC endpoint takes one group and one user ID.
func (s *GroupService) CheckQuotaCommunityMember(ctx context.Context, groupID, uid model.ID) (*CommunityMemberQuota, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	gid := strings.TrimSpace(groupID.StripGroupPrefix())
	user := strings.TrimSpace(uid.String())
	if gid == "" || gid == "0" || user == "" || user == "0" {
		return nil, errors.New("zalo: group and successor IDs are required")
	}
	language := s.client.Session().Language
	if language == "" {
		language = "vi"
	}
	payload := map[string]any{"grId": gid, "uid": user, "language": language}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroup, "/api/group/quota/members-comm", 12182, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12182); err != nil {
		return nil, err
	}
	data, err := responseData(env.Data)
	if err != nil {
		return nil, err
	}
	var wire struct {
		CanUpgrade       json.RawMessage `json:"canUpgr"`
		OthersCanUpgrade json.RawMessage `json:"othersCanUpgr"`
		Content          json.RawMessage `json:"content"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return nil, err
	}
	can, ok := communityQuotaFlag(wire.CanUpgrade)
	if !ok {
		return nil, errors.New("zalo: invalid community member quota")
	}
	others := false
	if len(wire.OthersCanUpgrade) > 0 {
		others, ok = communityQuotaFlag(wire.OthersCanUpgrade)
		if !ok {
			return nil, errors.New("zalo: invalid community member quota")
		}
	}
	return &CommunityMemberQuota{CanUpgrade: can, OthersCanUpgrade: others, Content: wire.Content}, nil
}

func communityQuotaFlag(raw json.RawMessage) (bool, bool) {
	switch string(raw) {
	case "true", "1", `"true"`, `"1"`:
		return true, true
	case "false", "0", `"false"`, `"0"`:
		return false, true
	}
	return false, false
}
