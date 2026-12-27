package event

import (
	"bytes"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
)

// Quoted integers occur in forwarded control envelopes. Keep integer precision
// through decoding, and reject malformed values instead of treating them as 0.
func syncInt(raw json.RawMessage, bits int) (int64, error) {
	v := bytes.TrimSpace(raw)
	if len(v) == 0 || bytes.Equal(v, []byte("null")) {
		return 0, nil
	}
	s := string(v)
	if v[0] == '"' {
		if json.Unmarshal(v, &s) != nil {
			return 0, errors.New("sync: malformed integer")
		}
		s = strings.TrimSpace(s)
	}
	n, err := strconv.ParseInt(s, 10, bits)
	if err != nil {
		return 0, errors.New("sync: expected integer")
	}
	return n, nil
}

func (s *SyncV2Scope) UnmarshalJSON(data []byte) error {
	var w struct{ Partition, From, To json.RawMessage }
	if err := json.Unmarshal(data, &w); err != nil {
		return err
	}
	var v SyncV2Scope
	if p := bytes.TrimSpace(w.Partition); len(p) > 0 && string(p) != "null" {
		if p[0] == '"' {
			if err := json.Unmarshal(p, &v.Partition); err != nil {
				return err
			}
		} else {
			if _, err := strconv.ParseUint(string(p), 10, 64); err != nil {
				return errors.New("sync: invalid partition")
			}
			v.Partition = string(p)
		}
	}
	var err error
	if v.From, err = syncInt(w.From, 64); err != nil {
		return err
	}
	if v.To, err = syncInt(w.To, 64); err != nil {
		return err
	}
	*s = v
	return nil
}

func (b *SyncV2UploadBatch) UnmarshalJSON(data []byte) error {
	// Keep all ordinary fields on the alias so new optional fields still work.
	type plain SyncV2UploadBatch
	var w struct {
		plain
		Idx         json.RawMessage `json:"idx"`
		TotalChunks json.RawMessage `json:"totalChunks"`
		Err         json.RawMessage `json:"err"`
		ErrorCode   json.RawMessage `json:"errorCode"`
		IsLast      json.RawMessage `json:"isLast"`
	}
	if err := json.Unmarshal(data, &w); err != nil {
		return err
	}
	for _, f := range []struct {
		raw json.RawMessage
		dst *int
	}{
		{w.Idx, &w.plain.Idx}, {w.TotalChunks, &w.plain.TotalChunks},
		{w.Err, &w.plain.Err}, {w.ErrorCode, &w.plain.ErrorCode},
	} {
		n, err := syncInt(f.raw, strconv.IntSize)
		if err != nil {
			return err
		}
		*f.dst = int(n)
	}
	if w.plain.Idx < 0 || w.plain.TotalChunks < 0 {
		return errors.New("sync: negative batch index or count")
	}
	switch string(bytes.TrimSpace(w.IsLast)) {
	case "", "null", "false", "0", `"0"`, `"false"`:
	case "true", "1", `"1"`, `"true"`:
		w.plain.IsLast = true
	default:
		return errors.New("sync: invalid final batch flag")
	}
	*b = SyncV2UploadBatch(w.plain)
	return nil
}
