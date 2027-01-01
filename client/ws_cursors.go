package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/kami2k1/zalo-api/internal/ws"
	"github.com/kami2k1/zalo-api/model"
)

const (
	maxQueuePreIDs           = 10
	maxOfflinePullPages      = 500
	maxRepeatedOfflineCursor = 3
)

// FormatQueueKey builds Zalo's canonical "<cmd>_<subCmd>" offline queue key
// (for example, "510_0", "511_0", "603_0", "610_0", or "611_0").
func FormatQueueKey(cmd uint16, subCmd uint8) string {
	return fmt.Sprintf("%d_%d", cmd, subCmd)
}

// ParseQueueKey splits a "<cmd>_<subCmd>" queue key back into command numbers.
func ParseQueueKey(queueKey string) (cmd uint16, subCmd uint8, ok bool) {
	left, right, found := strings.Cut(strings.TrimSpace(queueKey), "_")
	if !found {
		return 0, 0, false
	}
	c, err := strconv.ParseUint(left, 10, 16)
	if err != nil {
		return 0, 0, false
	}
	s, err := strconv.ParseUint(right, 10, 8)
	if err != nil {
		return 0, 0, false
	}
	return uint16(c), uint8(s), true
}

func isNoneIDsQueue(cmd uint16) bool {
	return cmd == ws.CmdOfflineAckOneOne || cmd == ws.CmdOfflineAckGroup
}

func isOfflinePullCmd(cmd uint16) bool {
	switch cmd {
	case ws.CmdOfflineOneOne,
		ws.CmdOfflineGroup,
		ws.CmdOfflineE2EEOneOne,
		ws.CmdOfflineE2EEGroupMsg,
		ws.CmdOfflineE2EEWeb,
		ws.CmdOfflineE2EESession,
		ws.CmdOfflineE2EESessionWeb,
		ws.CmdOfflineAckOneOne,
		ws.CmdOfflineAckGroup,
		ws.CmdOfflineControl,
		ws.CmdOfflineVoIP,
		ws.CmdOfflineReactOneOne,
		ws.CmdOfflineReactGroup,
		ws.CmdOfflineBackupOneOne,
		ws.CmdOfflineBackupGroup,
		ws.CmdOfflineBackupE2EEOneOne,
		ws.CmdOfflineBackupE2EEWeb:
		return true
	default:
		return false
	}
}

func isGroupQueueCmd(cmd uint16) bool {
	switch cmd {
	case ws.CmdPushGroup,
		ws.CmdOfflineGroup,
		ws.CmdOfflineBackupGroup,
		ws.CmdOfflineE2EEGroupMsg,
		ws.CmdOfflineE2EEWeb,
		ws.CmdOfflineBackupE2EEWeb,
		ws.CmdOfflineReactGroup,
		ws.CmdOfflineAckGroup,
		552:
		return true
	default:
		return false
	}
}

func isE2EEQueueCmd(cmd uint16) bool {
	switch cmd {
	case 551, 552,
		ws.CmdOfflineE2EEOneOne,
		ws.CmdOfflineE2EEGroupMsg,
		ws.CmdOfflineE2EEWeb,
		ws.CmdOfflineBackupE2EEOneOne,
		ws.CmdOfflineBackupE2EEWeb:
		return true
	default:
		return false
	}
}

func isGroupQueueKey(queueKey string) bool {
	trimmed := strings.TrimSpace(queueKey)
	if strings.HasPrefix(trimmed, "g") {
		return true
	}
	if cmd, _, ok := ParseQueueKey(trimmed); ok {
		return isGroupQueueCmd(cmd)
	}
	return strings.Contains(trimmed, "_521") || strings.Contains(trimmed, "_511") ||
		strings.Contains(trimmed, "_711") || strings.Contains(trimmed, "_611")
}

func isValidActionID(id model.ID) bool {
	s := strings.TrimSpace(id.String())
	return s != "" && s != "0" && s != "-1" && s != "null" && s != "undefined"
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func compareActionID(a, b model.ID) int {
	sa := strings.TrimSpace(a.String())
	sb := strings.TrimSpace(b.String())
	if sa == sb {
		return 0
	}
	if ua, errA := strconv.ParseUint(sa, 10, 64); errA == nil {
		if ub, errB := strconv.ParseUint(sb, 10, 64); errB == nil {
			if ua < ub {
				return -1
			}
			if ua > ub {
				return 1
			}
			return 0
		}
	}
	if isAllDigits(sa) && isAllDigits(sb) {
		ta := strings.TrimLeft(sa, "0")
		tb := strings.TrimLeft(sb, "0")
		if len(ta) != len(tb) {
			if len(ta) < len(tb) {
				return -1
			}
			return 1
		}
		return strings.Compare(ta, tb)
	}
	return strings.Compare(sa, sb)
}

func maxActionID(current, candidate model.ID) model.ID {
	if !isValidActionID(candidate) {
		return current
	}
	if !isValidActionID(current) || strings.TrimSpace(current.String()) == "1" {
		return model.ID(strings.TrimSpace(candidate.String()))
	}
	if strings.TrimSpace(candidate.String()) == "1" {
		return current
	}
	if compareActionID(candidate, current) > 0 {
		return model.ID(strings.TrimSpace(candidate.String()))
	}
	return current
}

func mergePreIDs(existing, incoming []model.ID) []model.ID {
	if len(incoming) == 0 {
		if len(existing) == 0 {
			return nil
		}
		return append([]model.ID(nil), existing...)
	}
	merged := make([]model.ID, 0, len(existing)+len(incoming))
	seen := make(map[model.ID]struct{}, len(existing)+len(incoming))
	for _, id := range existing {
		if !isValidActionID(id) {
			continue
		}
		clean := model.ID(strings.TrimSpace(id.String()))
		if _, dup := seen[clean]; dup {
			continue
		}
		seen[clean] = struct{}{}
		merged = append(merged, clean)
	}
	for _, id := range incoming {
		if !isValidActionID(id) {
			continue
		}
		clean := model.ID(strings.TrimSpace(id.String()))
		if _, dup := seen[clean]; dup {
			continue
		}
		seen[clean] = struct{}{}
		merged = append(merged, clean)
	}
	if len(merged) > maxQueuePreIDs {
		merged = merged[len(merged)-maxQueuePreIDs:]
	}
	return merged
}

func cloneQueueCursor(c QueueCursor) QueueCursor {
	out := QueueCursor{LastActionID: c.LastActionID}
	if len(c.PreIDs) > 0 {
		out.PreIDs = append([]model.ID(nil), c.PreIDs...)
	}
	return out
}

type authenQueueEntry struct {
	Cmd    uint16     `json:"cmd"`
	SubCmd uint8      `json:"subCmd"`
	LastID model.ID   `json:"lastId"`
	PreIDs []model.ID `json:"preIds"`
}

func parseAuthenQueueEntry(raw json.RawMessage) (authenQueueEntry, bool) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return authenQueueEntry{}, false
	}
	var obj authenQueueEntry
	if json.Unmarshal(trimmed, &obj) == nil && obj.Cmd != 0 {
		return obj, true
	}
	var cmdNum uint16
	if json.Unmarshal(trimmed, &cmdNum) == nil && cmdNum != 0 {
		return authenQueueEntry{Cmd: cmdNum}, true
	}
	var keyStr string
	if json.Unmarshal(trimmed, &keyStr) == nil {
		if cmd, subCmd, ok := ParseQueueKey(keyStr); ok && cmd != 0 {
			return authenQueueEntry{Cmd: cmd, SubCmd: subCmd}, true
		}
	}
	return authenQueueEntry{}, false
}

func parseBackupQueueTarget(raw json.RawMessage) (uint16, uint8, bool) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return 0, 0, false
	}
	var keyStr string
	if json.Unmarshal(trimmed, &keyStr) == nil {
		return ParseQueueKey(keyStr)
	}
	var obj struct {
		Cmd    uint16 `json:"cmd"`
		SubCmd uint8  `json:"subCmd"`
	}
	if json.Unmarshal(trimmed, &obj) == nil && obj.Cmd != 0 {
		return obj.Cmd, obj.SubCmd, true
	}
	return 0, 0, false
}

type queueStatusEntry struct {
	Evict  json.RawMessage   `json:"evict"`
	LastID model.ID          `json:"lastId"`
	IDs    []json.RawMessage `json:"ids"`
}

func (e queueStatusEntry) isEvicted() bool {
	evicted, _ := parseFlexibleBool(e.Evict)
	return evicted
}

func extractQueueStatusIDs(rawIDs []json.RawMessage) []model.ID {
	if len(rawIDs) == 0 {
		return nil
	}
	out := make([]model.ID, 0, len(rawIDs))
	for _, rawID := range rawIDs {
		var obj struct {
			ActionID model.ID `json:"actionId"`
			MsgID    model.ID `json:"msgId"`
		}
		if json.Unmarshal(rawID, &obj) == nil {
			if isValidActionID(obj.ActionID) {
				out = append(out, obj.ActionID)
				continue
			}
			if isValidActionID(obj.MsgID) {
				out = append(out, obj.MsgID)
				continue
			}
		}
		var id model.ID
		if json.Unmarshal(rawID, &id) == nil && isValidActionID(id) {
			out = append(out, id)
		}
	}
	return out
}

type queueCursorState struct {
	mu            sync.Mutex
	store         QueueCursorStore
	cursors       map[string]QueueCursor
	pageCounts    map[string]int
	lastRequested map[string]model.ID
	repeatCounts  map[string]int
}

func (s *queueCursorState) setStore(store QueueCursorStore) {
	s.mu.Lock()
	s.store = store
	s.cursors = nil
	s.mu.Unlock()
}

func (s *queueCursorState) resetInMemory() {
	s.mu.Lock()
	s.cursors = nil
	s.pageCounts = nil
	s.lastRequested = nil
	s.repeatCounts = nil
	s.mu.Unlock()
}

func (s *queueCursorState) resetSessionPagination() {
	s.mu.Lock()
	s.pageCounts = nil
	s.lastRequested = nil
	s.repeatCounts = nil
	s.mu.Unlock()
}

func (s *queueCursorState) load(queueKey string) (QueueCursor, bool) {
	if queueKey == "" {
		return QueueCursor{}, false
	}
	s.mu.Lock()
	if cur, ok := s.cursors[queueKey]; ok {
		out := cloneQueueCursor(cur)
		s.mu.Unlock()
		return out, true
	}
	store := s.store
	s.mu.Unlock()

	if store == nil {
		return QueueCursor{}, false
	}
	loaded, ok := store.LoadQueueCursor(queueKey)
	if !ok {
		return QueueCursor{}, false
	}
	normalized := QueueCursor{
		LastActionID: model.ID(strings.TrimSpace(loaded.LastActionID.String())),
		PreIDs:       mergePreIDs(nil, loaded.PreIDs),
	}
	s.mu.Lock()
	if s.cursors == nil {
		s.cursors = make(map[string]QueueCursor)
	}
	if existing, exists := s.cursors[queueKey]; exists {
		normalized.LastActionID = maxActionID(existing.LastActionID, normalized.LastActionID)
		normalized.PreIDs = mergePreIDs(existing.PreIDs, normalized.PreIDs)
	}
	s.cursors[queueKey] = cloneQueueCursor(normalized)
	s.mu.Unlock()
	return normalized, true
}

func (s *queueCursorState) loadForRequest(queueKey string) QueueCursor {
	cur, ok := s.load(queueKey)
	if !ok || !isValidActionID(cur.LastActionID) {
		cur.LastActionID = model.ID("1")
	}
	if cur.PreIDs == nil {
		cur.PreIDs = []model.ID{}
	}
	return cur
}

func (s *queueCursorState) record(queueKey string, lastID model.ID, ids []model.ID) (QueueCursor, bool, error) {
	if queueKey == "" {
		return QueueCursor{}, false, nil
	}
	if !isValidActionID(lastID) && len(ids) == 0 {
		return QueueCursor{}, false, nil
	}
	// Ensure any persisted cursor is loaded before advancing monotonically.
	_, _ = s.load(queueKey)

	s.mu.Lock()
	if s.cursors == nil {
		s.cursors = make(map[string]QueueCursor)
	}
	prev := s.cursors[queueKey]
	nextLast := maxActionID(prev.LastActionID, lastID)
	nextPreIDs := mergePreIDs(prev.PreIDs, ids)
	if !isValidActionID(nextLast) && len(nextPreIDs) > 0 {
		nextLast = nextPreIDs[len(nextPreIDs)-1]
	}
	changed := nextLast != prev.LastActionID || !slices.Equal(nextPreIDs, prev.PreIDs)
	updated := QueueCursor{LastActionID: nextLast, PreIDs: nextPreIDs}
	if changed {
		s.cursors[queueKey] = cloneQueueCursor(updated)
	}
	store := s.store
	s.mu.Unlock()

	if changed && store != nil {
		if err := store.SaveQueueCursor(queueKey, cloneQueueCursor(updated)); err != nil {
			return updated, true, err
		}
	}
	return updated, changed, nil
}

func (s *queueCursorState) nextPageCursor(cmd uint16, subCmd uint8, candidate model.ID) (QueueCursor, bool) {
	queueKey := FormatQueueKey(cmd, subCmd)
	noneIDs := isNoneIDsQueue(cmd)

	var current QueueCursor
	if !noneIDs {
		current = s.loadForRequest(queueKey)
	} else {
		current = QueueCursor{LastActionID: model.ID("1"), PreIDs: []model.ID{}}
	}

	nextLast := current.LastActionID
	if !noneIDs && isValidActionID(candidate) {
		nextLast = model.ID(strings.TrimSpace(candidate.String()))
	}
	if !isValidActionID(nextLast) {
		nextLast = model.ID("1")
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pageCounts == nil {
		s.pageCounts = make(map[string]int)
	}
	if s.lastRequested == nil {
		s.lastRequested = make(map[string]model.ID)
	}
	if s.repeatCounts == nil {
		s.repeatCounts = make(map[string]int)
	}
	if s.pageCounts[queueKey] >= maxOfflinePullPages {
		return QueueCursor{}, false
	}
	if !noneIDs {
		if prev, seen := s.lastRequested[queueKey]; seen && prev == nextLast {
			s.repeatCounts[queueKey]++
			if s.repeatCounts[queueKey] >= maxRepeatedOfflineCursor {
				return QueueCursor{}, false
			}
		} else {
			s.repeatCounts[queueKey] = 0
			s.lastRequested[queueKey] = nextLast
		}
	}
	s.pageCounts[queueKey]++
	return QueueCursor{
		LastActionID: nextLast,
		PreIDs:       append([]model.ID{}, current.PreIDs...),
	}, true
}
