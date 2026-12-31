package httpclient

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
)

// These PC group operations use the same response handler. Ownership,
// membership and upgrade state must not change on an ambiguous reply.
func groupMutation(commandID int) bool {
	switch commandID {
	case 11189, 10063, 11832, 12180: // leave, change owner, disperse, upgrade
		return true
	}
	return false
}

func groupDecision(commandID int) bool {
	return groupMutation(commandID) || commandID == 12181 || commandID == 12182
}

var errInvalidGroupDecision = errors.New("invalid PC group response status")

func groupDecisionHTTP(status int, path string, body []byte) (*Envelope, error) {
	if status != http.StatusOK {
		return nil, &HTTPError{StatusCode: status, Path: path}
	}
	return parseGroupDecision(body)
}

func parseGroupDecision(body []byte) (*Envelope, error) {
	// A missing or null status must never become the Go zero value. The PC
	// accepts both a numeric code and a decimal string.
	var reply struct {
		ErrorCode    json.Number     `json:"error_code"`
		ErrorMessage string          `json:"error_message"`
		Data         json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &reply); err != nil {
		return nil, errInvalidGroupDecision
	}
	code, err := strconv.Atoi(reply.ErrorCode.String())
	if err != nil {
		return nil, errInvalidGroupDecision
	}
	return &Envelope{ErrorCode: code, ErrorMessage: reply.ErrorMessage, Data: reply.Data}, nil
}

// A transport may already supply a decoded business object. A data member
// alone does not make it another response envelope.
func groupDecisionObject(env *Envelope) (*Envelope, error) {
	var nested struct {
		Code json.RawMessage `json:"error_code"`
	}
	if json.Unmarshal(env.Data, &nested) == nil && nested.Code != nil {
		return parseGroupDecision(env.Data)
	}
	return env, nil
}
