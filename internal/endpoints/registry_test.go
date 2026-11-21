package endpoints_test

import (
	"testing"

	"github.com/kami2k1/zalo-api/internal/endpoints"
)

func TestDefaultRegistryVersionsAndDomains(t *testing.T) {
	registry := endpoints.NewRegistry()
	zpwVer, zpwType, loginType := registry.Versions()
	if zpwVer != endpoints.DefaultZPWVer || zpwType != endpoints.DefaultZPWType || loginType != endpoints.DefaultLoginType {
		t.Fatalf("unexpected versions: %d/%d/%d", zpwVer, zpwType, loginType)
	}
	if got := registry.Resolve(endpoints.DomainAuth); got != endpoints.DefaultAuthDomain {
		t.Fatalf("auth domain = %q", got)
	}
	if got := registry.Resolve("https://example.test/"); got != "https://example.test" {
		t.Fatalf("explicit domain = %q", got)
	}
}

func TestIngestServerConfigNormalizesUpstreamDomainKeys(t *testing.T) {
	registry := endpoints.NewRegistry()
	registry.IngestServerConfig(map[string]any{
		"zpw_service_map_new": map[string]any{
			"apichatdomain":  "https://chat-fixture.example",
			"apigroupdomain": "https://group-fixture.example",
		},
		"zpw_service_map_v3": map[string]any{
			"chat": []any{"https://chat-a.example", "https://chat-b.example"},
		},
	})
	if got := registry.Resolve(endpoints.DomainChat); got != "https://chat-fixture.example" {
		t.Fatalf("chat domain = %q", got)
	}
	if got := registry.Resolve(endpoints.DomainGroup); got != "https://group-fixture.example" {
		t.Fatalf("group domain = %q", got)
	}
}

func TestIngestServerConfigAndSocketRotation(t *testing.T) {
	registry := endpoints.NewRegistry()
	registry.IngestServerConfig(map[string]any{
		"zpw_ver":  700,
		"zpw_type": 31,
		"zpw_ws":   []any{"wss://socket-a.example/ws", "wss://socket-b.example/ws"},
		"zpw_service_map_v3": map[string]any{
			endpoints.DomainChat: []any{"https://chat-a.example", "https://chat-b.example"},
		},
		"zpw_service_map_new": map[string]any{
			endpoints.DomainChat: "https://chat-new.example/",
		},
	})
	if ver, typ, loginType := registry.Versions(); ver != 700 || typ != 31 || loginType != endpoints.DefaultLoginType {
		t.Fatalf("unexpected versions after config: %d/%d/%d", ver, typ, loginType)
	}
	if got := registry.Resolve(endpoints.DomainChat); got != "https://chat-new.example" {
		t.Fatalf("chat domain = %q", got)
	}
	if got := registry.CurrentWSURL(); got != "wss://socket-a.example/ws?zpw_ver=700&zpw_type=31" {
		t.Fatalf("first socket URL = %q", got)
	}
	if got := registry.RotateWSURL(); got != "wss://socket-b.example/ws?zpw_ver=700&zpw_type=31" {
		t.Fatalf("rotated socket URL = %q", got)
	}
}
