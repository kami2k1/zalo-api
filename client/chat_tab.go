package client

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/kami2k1/zalo-api/internal/endpoints"
	"github.com/kami2k1/zalo-api/internal/ws"
	"github.com/kami2k1/zalo-api/model"
)

// ChatTab identifies a conversation list on PC. Zero is a real tab ID.
type ChatTab int

const (
	ChatTabFocused ChatTab = -1
	ChatTabOther   ChatTab = 0
)

func (tab ChatTab) valid() bool {
	return tab == ChatTabFocused || tab == ChatTabOther
}

// TabSeen is independent of ordinary read receipts. The two milestones
// advance separately even if timestamps and message IDs arrive out of order.
type TabSeen struct {
	Tab         ChatTab
	MessageID   model.ID
	TimestampMS int64
}

type tabScope struct {
	Scope int     `json:"sct"`
	ID    ChatTab `json:"id"`
	MsgID string  `json:"msgId,omitempty"`
	Time  string  `json:"ts,omitempty"`
}

func validTabMessageID(id model.ID) bool {
	s := id.String()
	return len(s) > 0 && len(s) <= 128 && strings.Trim(s, "0") != "" && strings.Trim(s, "0123456789") == ""
}

// DecodeTabSeen accepts items from clearUnreadInfo (578) or live
// clearUnreads. ChatFolder (scope 2) uses another ID space.
func DecodeTabSeen(raw json.RawMessage) (TabSeen, bool) {
	var v struct {
		Type  model.ID `json:"type"`
		ID    model.ID `json:"idTo"`
		Scope model.ID `json:"sct"`
		Last  model.ID `json:"lastMsgId"`
		Time  model.ID `json:"ts"`
	}
	if json.Unmarshal(raw, &v) != nil || (v.Type != "" && v.Type != "2") || (v.ID != "-1" && v.ID != "0") {
		return TabSeen{}, false
	}
	result := TabSeen{Tab: ChatTabOther}
	if v.ID == "-1" {
		result.Tab = ChatTabFocused
	}
	switch v.Scope {
	case "1":
		if !validTabMessageID(v.Last) {
			return TabSeen{}, false
		}
		result.MessageID = v.Last
	case "3":
		ts, err := strconv.ParseInt(v.Time.String(), 10, 64)
		if err != nil || ts <= 0 {
			return TabSeen{}, false
		}
		result.TimestampMS = ts
	default:
		return TabSeen{}, false
	}
	return result, true
}

// GetLastSeenTabs only uses the control socket. The regular 577 fallback
// reports individual conversation reads and cannot answer a tab query.
func (s *ConvService) GetLastSeenTabs(ctx context.Context, tabs []ChatTab) ([]TabSeen, error) {
	if s == nil || s.client == nil || len(tabs) == 0 || len(tabs) > 2 {
		return nil, errors.New("zalo: invalid chat tab query")
	}
	byTime := s.client.ReceiptConfig().TabSeenByTime
	requested := map[ChatTab]bool{}
	var scopes []tabScope
	for _, tab := range tabs {
		if !tab.valid() || requested[tab] {
			return nil, errors.New("zalo: invalid or duplicate chat tab")
		}
		requested[tab] = true
		scopes = append(scopes, tabScope{Scope: 1, ID: tab})
		if byTime {
			scopes = append(scopes, tabScope{Scope: 3, ID: tab})
		}
	}
	raw, err := s.client.requestSocket(ctx, ws.CmdGetLastSeenChatContainer, map[string]any{"subtabs": scopes}, 3*time.Second)
	if err != nil {
		return nil, err
	}
	data, err := preloadResponse(raw, int(ws.CmdGetLastSeenChatContainer))
	if err != nil {
		return nil, err
	}
	var answer struct {
		Clear []json.RawMessage `json:"clearUnreadInfo"`
	}
	if json.Unmarshal(data, &answer) != nil || answer.Clear == nil {
		return nil, errors.New("zalo: invalid chat tab reply")
	}
	var out []TabSeen
	for _, item := range answer.Clear {
		v, ok := DecodeTabSeen(item)
		if ok && requested[v.Tab] && (byTime || v.TimestampMS == 0) {
			out = append(out, v)
		}
	}
	return out, nil
}

// MarkTabsSeen clears only the subtab indicators. It never marks any
// individual message or reaction as read.
func (s *ConvService) MarkTabsSeen(ctx context.Context, tabs []TabSeen) error {
	if s == nil || s.client == nil || len(tabs) == 0 || len(tabs) > 2 {
		return errors.New("zalo: invalid chat tab receipt")
	}
	byTime := s.client.ReceiptConfig().TabSeenByTime
	var seens []tabScope
	for i, v := range tabs {
		if !v.Tab.valid() || i > 0 && tabs[0].Tab == v.Tab || v.TimestampMS < 0 || v.MessageID != "" && !validTabMessageID(v.MessageID) || v.MessageID == "" && (!byTime || v.TimestampMS == 0) {
			return errors.New("zalo: invalid chat tab milestone")
		}
		if v.MessageID != "" {
			seens = append(seens, tabScope{Scope: 1, ID: v.Tab, MsgID: v.MessageID.String()})
		}
		if byTime && v.TimestampMS > 0 {
			seens = append(seens, tabScope{Scope: 3, ID: v.Tab, Time: strconv.FormatInt(v.TimestampMS, 10)})
		}
	}
	info, err := json.Marshal(map[string]any{"seens": seens})
	if err != nil {
		return err
	}
	env, err := s.client.http.SessionPostTabSeen(ctx, endpoints.DomainChat, "/api/subtab/seen", 16214, requestPayload{"msgInfos": string(info), "imei": identityIMEI(s.client)})
	if err != nil {
		return err
	}
	if err := checkEnvelope(env, 16214); err != nil {
		return err
	}
	var result struct {
		Status model.ID `json:"status"`
	}
	if json.Unmarshal(replyObject(env.Data), &result) != nil || result.Status != "0" {
		return errors.New("zalo: chat tab receipt not acknowledged")
	}
	return nil
}
