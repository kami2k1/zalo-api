package event

import (
	"encoding/json"

	"github.com/kami2k1/zalo-api/model"
)

type Connected struct {
	Endpoint    string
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
	TimestampMS int64 // Timestamp of this control, not the arrival time of the offline batch.
	Cmd         uint16
	SubCmd      uint8
	Action      string
	ActType     string
	Data        json.RawMessage
	Raw         json.RawMessage
}

// SyncMsgInfo represents a Sync V1 syncmsgmb/syncmsg_info payload.
// Note: UID is mobile's un-noised rawUid (plainUserId), NOT the PC-noised userId;
// authenticate incoming chunks via PublicKey matching the active RSA keypair.
type SyncMsgInfo struct {
	UID            model.ID        `json:"uid,omitempty"`
	FromSeqID      int64           `json:"from_seq_id,omitempty"`
	IsFullTransfer int             `json:"is_full_transfer,omitempty"`
	FileName       string          `json:"file_name,omitempty"`
	URL            string          `json:"url,omitempty"`
	ChecksumCode   string          `json:"checksum_code,omitempty"`
	Checksum       string          `json:"checksum,omitempty"`
	PublicKey      string          `json:"public_key,omitempty"`
	EncryptedKey   string          `json:"encrypted_key,omitempty"`
	DBInfo         json.RawMessage `json:"db_info,omitempty"`
}

// SyncV2Scope describes a partition time range in a Sync V2 upload_batch event.
type SyncV2Scope struct {
	Partition string `json:"partition,omitempty"`
	From      int64  `json:"from,omitempty"`
	To        int64  `json:"to,omitempty"`
}

// SyncV2UploadBatch represents a transfer_sync2/upload_batch payload.
type SyncV2UploadBatch struct {
	SyncID      string        `json:"syncId,omitempty"`
	Idx         int           `json:"idx,omitempty"`
	TotalChunks int           `json:"totalChunks,omitempty"`
	ErrorCode   int           `json:"errorCode,omitempty"`
	IsLast      bool          `json:"isLast,omitempty"`
	Err         int           `json:"err,omitempty"`
	BatchType   any           `json:"batchType,omitempty"`
	MsgURL      string        `json:"msgUrl,omitempty"`
	URL         string        `json:"url,omitempty"`
	Scopes      []SyncV2Scope `json:"scopes,omitempty"`
}

// SyncV2TransferStatus represents a transfer_sync2/transfer_status payload.
type SyncV2TransferStatus struct {
	SyncID     string `json:"syncId,omitempty"`
	Status     any    `json:"status,omitempty"`
	FromDevice int    `json:"fromDevice,omitempty"`
	Err        int    `json:"err,omitempty"`
}

// DecodeSyncMsgInfo decodes SyncState.Data as a syncmsgmb/syncmsg_info payload.
func (s SyncState) DecodeSyncMsgInfo() (*SyncMsgInfo, error) {
	var info SyncMsgInfo
	if err := json.Unmarshal(s.Data, &info); err != nil {
		return nil, err
	}
	return &info, nil
}

// DecodeUploadBatch decodes SyncState.Data as a transfer_sync2/upload_batch payload.
func (s SyncState) DecodeUploadBatch() (*SyncV2UploadBatch, error) {
	var batch SyncV2UploadBatch
	if err := json.Unmarshal(s.Data, &batch); err != nil {
		return nil, err
	}
	return &batch, nil
}

// DecodeTransferStatus decodes SyncState.Data as a transfer_sync2/transfer_status payload.
func (s SyncState) DecodeTransferStatus() (*SyncV2TransferStatus, error) {
	var st SyncV2TransferStatus
	if err := json.Unmarshal(s.Data, &st); err != nil {
		return nil, err
	}
	return &st, nil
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

// QueueOverflow is emitted when the server reports evict == 1 in queueStatus
// for one or more offline WebSocket queues, indicating that server-side queue
// retention overflowed and Cloud history verification (/api/cm/* or grOfl) is needed.
type QueueOverflow struct {
	PreviousLastIDs map[string]model.ID `json:"previousLastIds,omitempty"`
	Cmd             uint16              `json:"cmd"`
	SubCmd          uint8               `json:"subCmd"`
	Queues          []string            `json:"queues"`
	IsGroup         bool                `json:"isGroup"`
	Raw             json.RawMessage     `json:"raw,omitempty"`
}
