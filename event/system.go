package event

import "encoding/json"

type Connected struct {
	Endpoint  string
	Reconnected bool
}

type Disconnected struct {
	Code      int
	Err       error
	WillRetry bool
}

type CloudUpdate struct {
	Cmd    uint16
	SubCmd uint8
	Raw    json.RawMessage
}

type SyncState struct {
	Cmd    uint16
	SubCmd uint8
	Raw    json.RawMessage
}

type E2EESignal struct {
	Cmd    uint16
	SubCmd uint8
	Raw    json.RawMessage
}

type RawFrame struct {
	Version uint8
	Cmd     uint16
	SubCmd  uint8
	Payload json.RawMessage
}
