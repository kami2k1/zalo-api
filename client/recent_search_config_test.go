package client

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRecentSearchConfigAndVersion(t *testing.T) {
	c := &Client{}
	c.session.ChatDisplay = ChatDisplayConfig{CommunityThreshold: 100, SuggestedStickers: 3}
	cfg := c.ChatDisplayConfig()
	if cfg.RecentSearchSync || cfg.RecentSearchContactLimit != 5 || cfg.RecentSearchKeywordLimit != 5 {
		t.Fatalf("old session %+v", cfg)
	}
	c.ingestServerInfoConfig(map[string]any{"setttings": map[string]any{"features": map[string]any{"sync_recent_search": map[string]any{"enable_sync": "1", "num_item_db": 0, "num_item_kw": "8"}}}})
	c.ingestServerInfoConfig(map[string]any{"settings": map[string]any{"features": map[string]any{"sync_recent_search": map[string]any{"num_item_db": -1, "num_item_kw": 0.9}}}})
	data, err := json.Marshal(c.session)
	if err != nil {
		t.Fatal(err)
	}
	var other Client
	if err = json.Unmarshal(data, &other.session); err != nil {
		t.Fatal(err)
	}
	cfg = other.ChatDisplayConfig()
	if !cfg.RecentSearchSync || cfg.RecentSearchContactLimit != 0 || cfg.RecentSearchKeywordLimit != 8 || cfg.SuggestedStickers != 3 {
		t.Fatalf("partial config lost %+v", cfg)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, err := encryptedPayloadFromRequest(r)
		if err != nil || r.URL.Path != "/api/recentsearch/list" || r.Method != "GET" || p["version"] != float64(37) || len(p) != 2 {
			t.Errorf("unexpected list query %+v %v", p, err)
		}
		fmt.Fprint(w, `{"error_code":0,"data":{"version":37}}`)
	}))
	defer srv.Close()
	client := newServiceTestClient(t, srv.URL)
	defer client.Close()
	if _, err := client.Setting.ListRecentSearchAt(t.Context(), 37); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Setting.ListRecentSearchAt(t.Context(), -1); err == nil {
		t.Error("negative version allowed")
	}
}
