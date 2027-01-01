package client

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/kami2k1/zalo-api/internal/httpclient"
	"github.com/kami2k1/zalo-api/model"
)

const sessionSnapshotVersion = 1

var ErrUnsupportedSessionVersion = errors.New("zalo: unsupported session snapshot version")

// SessionCodec allows native clients to protect the complete session file
// with the current OS user's key. A nil codec preserves the JSON format.
type SessionCodec interface {
	Seal([]byte) ([]byte, error)
	Open([]byte) ([]byte, error)
}

// QueueCursor holds the persisted WebSocket offline queue watermark for a
// queue key such as "510_0", "511_0", "603_0", "610_0", or "611_0".
type QueueCursor struct {
	LastActionID model.ID   `json:"last_action_id"`
	PreIDs       []model.ID `json:"pre_ids,omitempty"`
}

// QueueCursorStore persists per-queue WebSocket offline sync cursors across
// reconnects and restarts. Implementations must be safe for concurrent use.
type QueueCursorStore interface {
	LoadQueueCursor(queueKey string) (QueueCursor, bool)
	SaveQueueCursor(queueKey string, cursor QueueCursor) error
}

type Config struct {
	// DesktopVersion selects the app's installed PC protocol version and
	// platform at startup and when importing a saved desktop session. The
	// zero value preserves the library's usual version restoration rules.
	DesktopVersion   int
	SessionFile      string
	SessionCodec     SessionCodec
	OnSessionChange  func(SessionSnapshot)
	QueueCursorStore QueueCursorStore
	DeviceName       string
	SkipOldMessages  bool
	AutoAckQueue     bool
	HandlerWorkers   int
	ProxyURL         string
	HTTPClient       *http.Client
	Logger           *slog.Logger
	Output           io.Writer
	Language         string
	AuthDomain       string
}

type SessionSnapshot struct {
	Version              int                       `json:"version"`
	SelfID               model.ID                  `json:"self_id,omitempty"`
	RawUIN               model.ID                  `json:"raw_uin,omitempty"`
	Send2MeID            model.ID                  `json:"send2me_id,omitempty"`
	MyDocumentNewIcon    bool                      `json:"my_document_new_icon,omitempty"`
	MyDocumentNewIconSet bool                      `json:"my_document_new_icon_set,omitempty"`
	Send2MeName          map[string]string         `json:"send2me_name,omitempty"`
	Send2MeLegacyName    map[string]string         `json:"send2me_legacy_name,omitempty"`
	PhoneSync            *PhoneSyncConfig          `json:"phone_sync,omitempty"`
	Forward              ForwardConfig             `json:"forward,omitzero"`
	ChatDisplay          ChatDisplayConfig         `json:"chat_display,omitzero"`
	MediaStore           MediaStoreConfig          `json:"media_store,omitzero"`
	ImageLoad            ImageLoadConfig           `json:"image_load,omitzero"`
	Receipts             ReceiptConfig             `json:"receipts,omitzero"`
	DecryptKey           string                    `json:"decrypt_key,omitempty"`
	IMEI                 string                    `json:"imei,omitempty"`
	ComputerName         string                    `json:"computer_name,omitempty"`
	Language             string                    `json:"language,omitempty"`
	FirstLaunchTime      int64                     `json:"first_launch_time,omitempty"`
	ZPWVersion           int                       `json:"zpw_ver,omitempty"`
	ZPWType              int                       `json:"zpw_type,omitempty"`
	LoginType            int                       `json:"login_type,omitempty"`
	Cookies              []httpclient.StoredCookie `json:"cookies,omitempty"`
	WSEndpoints          []string                  `json:"ws_endpoints,omitempty"`
	ServiceDomains       map[string]string         `json:"service_domains,omitempty"`
	SavedAt              time.Time                 `json:"saved_at,omitempty"`
}

func readSessionSnapshot(path string) (SessionSnapshot, error) {
	return loadSessionFile(path, nil)
}

func loadSessionFile(path string, codec SessionCodec) (SessionSnapshot, error) {
	if path == "" {
		return SessionSnapshot{}, nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return SessionSnapshot{}, nil
	}
	if err != nil {
		return SessionSnapshot{}, err
	}
	if codec != nil {
		data, err = codec.Open(data)
		if err != nil {
			return SessionSnapshot{}, fmt.Errorf("unlock session: %w", err)
		}
		defer clear(data)
	}
	var snapshot SessionSnapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return SessionSnapshot{}, err
	}
	if snapshot.Version != 0 && snapshot.Version != sessionSnapshotVersion {
		return SessionSnapshot{}, ErrUnsupportedSessionVersion
	}
	snapshot.Version = sessionSnapshotVersion
	return snapshot, nil
}

func writeSessionSnapshot(path string, snapshot SessionSnapshot) error {
	return saveSessionFile(path, snapshot, nil)
}

func saveSessionFile(path string, snapshot SessionSnapshot, codec SessionCodec) error {
	if path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	snapshot.Version = sessionSnapshotVersion
	snapshot.SavedAt = time.Now().UTC()
	data, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return err
	}
	if codec != nil {
		defer clear(data)
		data, err = codec.Seal(data)
		if err != nil {
			return fmt.Errorf("protect session: %w", err)
		}
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".zalo-session-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
