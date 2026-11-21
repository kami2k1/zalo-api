package model

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
)

const (
	GroupIDPrefix = "g"
	OAIDPrefix    = "o"
	MentionAllID  = ID("-1")
)

type ID string

func (id ID) String() string {
	return string(id)
}

func (id ID) IsEmpty() bool {
	return len(strings.TrimSpace(string(id))) == 0
}

func (id ID) StripGroupPrefix() string {
	return strings.TrimPrefix(string(id), GroupIDPrefix)
}

func (id ID) WithGroupPrefix() ID {
	raw := strings.TrimSpace(string(id))
	if raw == "" || strings.HasPrefix(raw, GroupIDPrefix) {
		return ID(raw)
	}
	return ID(GroupIDPrefix + raw)
}

func (id ID) Int64() (int64, error) {
	return strconv.ParseInt(id.StripGroupPrefix(), 10, 64)
}

func (id ID) Uint64() (uint64, error) {
	return strconv.ParseUint(id.StripGroupPrefix(), 10, 64)
}

func (id *ID) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*id = ""
		return nil
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return err
		}
		*id = ID(s)
		return nil
	}
	*id = ID(string(trimmed))
	return nil
}

func (id ID) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(id))
}

func StripGroupIDs(ids []ID) []string {
	out := make([]string, len(ids))
	for i, item := range ids {
		out[i] = item.StripGroupPrefix()
	}
	return out
}

func StringsFromIDs(ids []ID) []string {
	out := make([]string, len(ids))
	for i, item := range ids {
		out[i] = string(item)
	}
	return out
}
