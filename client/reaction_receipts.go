package client

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/kami2k1/zalo-api/model"
)

// Accept existing callers using string or integer slices while preserving
// exact IDs. Object entries can refer to target messages, so reject them.
func reactionEnvelopeIDs(input any) ([]model.ID, error) {
	raw, err := json.Marshal(input)
	if err != nil {
		return nil, err
	}
	var values []model.ID
	if err = json.Unmarshal(raw, &values); err != nil || len(values) == 0 {
		return nil, errors.New("zalo: expected a nonempty list of reaction IDs")
	}
	for _, id := range values {
		if strings.Trim(id.String(), "0") == "" || strings.Trim(id.String(), "0123456789") != "" {
			return nil, errors.New("zalo: invalid reaction ID")
		}
	}
	return values, nil
}
