package client

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"github.com/kami2k1/zalo-api/internal/endpoints"
	"github.com/kami2k1/zalo-api/model"
)

// ConversationWatermark identifies the last message that should be removed.
// A zero sender represents the signed-in account. These fields describe the
// original message, independently of the new operation's client ID.
type ConversationWatermark struct {
	OwnerID     model.ID `json:"ownerId"`
	CliMsgID    string   `json:"cliMsgId"`
	GlobalMsgID model.ID `json:"globalMsgId"`
}

func (c *Client) deleteConversationAt(ctx context.Context, id model.ID, last ConversationWatermark, group, encrypted bool) (json.RawMessage, error) {
	if last.OwnerID == "0" {
		last.OwnerID = c.SelfID()
	}
	if strings.TrimSpace(id.String()) == "" || (group && id.StripGroupPrefix() == "") || last.OwnerID.IsEmpty() || strings.TrimSpace(last.CliMsgID) == "" || last.GlobalMsgID.IsEmpty() {
		return nil, errors.New("zalo: deleting a conversation requires its target, last author and both message IDs")
	}
	imei, _, _, _ := c.http.Identity()
	op := strconv.FormatInt(nextClientID(), 10)
	if op == last.CliMsgID {
		op = strconv.FormatInt(nextClientID(), 10)
	}
	payload := map[string]any{"cliMsgId": op, "conver": last, "onlyMe": 1, "imei": imei}
	domain, path, cmd := endpoints.DomainChat, "/api/message/deleteconver", 11778
	if group {
		payload["grid"] = id.StripGroupPrefix()
		if encrypted {
			return c.E2EE.GroupDeleteConversation(ctx, payload)
		}
		domain, path, cmd = endpoints.DomainGroup, "/api/group/deleteconver", 11835
	} else {
		payload["toid"] = c.Message.resolveTargetUID(id)
		if encrypted {
			payload["destType"] = 3
			return c.E2EE.DeleteConversation(ctx, payload)
		}
	}
	env, err := c.http.SessionPostCommand(ctx, domain, path, cmd, payload, nil)
	if err != nil {
		return nil, err
	}
	if err = checkEnvelope(env, cmd); err != nil {
		return nil, err
	}
	return env.Data, nil
}
