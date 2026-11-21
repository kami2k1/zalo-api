package zalo

import (
	"encoding/json"
	"errors"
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

type Config struct {
	SessionFile     string
	OnSessionChange func(SessionSnapshot)
	DeviceName      string
	SkipOldMessages bool
	AutoAckQueue    bool
	HandlerWorkers  int
	ProxyURL        string
	HTTPClient      *http.Client
	Logger          *slog.Logger
	Output          io.Writer
	Language        string
	AuthDomain      string
}

type SessionSnapshot struct {
	Version         int                       `json:"version"`
	SelfID          model.ID                  `json:"self_id,omitempty"`
	Send2MeID       model.ID                  `json:"send2me_id,omitempty"`
	DecryptKey      string                    `json:"decrypt_key,omitempty"`
	IMEI            string                    `json:"imei,omitempty"`
	ComputerName    string                    `json:"computer_name,omitempty"`
	Language        string                    `json:"language,omitempty"`
	FirstLaunchTime int64                     `json:"first_launch_time,omitempty"`
	ZPWVersion      int                       `json:"zpw_ver,omitempty"`
	ZPWType         int                       `json:"zpw_type,omitempty"`
	LoginType       int                       `json:"login_type,omitempty"`
	Cookies         []httpclient.StoredCookie `json:"cookies,omitempty"`
	WSEndpoints     []string                  `json:"ws_endpoints,omitempty"`
	ServiceDomains  map[string]string         `json:"service_domains,omitempty"`
	SavedAt         time.Time                 `json:"saved_at,omitempty"`
}

func readSessionSnapshot(path string) (SessionSnapshot, error) {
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
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return err
	}
	return os.Chmod(path, 0o600)
}
