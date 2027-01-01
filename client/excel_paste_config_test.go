package client

import (
	"encoding/json"
	"testing"
)

func TestExcelPastePromptServerInfoAndRestore(t *testing.T) {
	c := &Client{}
	update := func(key string, raw any) bool {
		c.ingestServerInfoConfig(map[string]any{key: map[string]any{"features": map[string]any{"enable_popup_copy_excel": raw}}})
		return c.ChatDisplayConfig().DisableExcelPastePrompt
	}
	if (*Client)(nil).ChatDisplayConfig().DisableExcelPastePrompt || update("settings", false) {
		t.Fatal("default changed without a server-info update")
	}
	if !update("setttings", false) || !update("setttings", nil) || !update("setttings", "invalid") {
		t.Fatal("failed to retain disable flag")
	}
	raw, err := json.Marshal(c.session)
	if err != nil {
		t.Fatal(err)
	}
	next := &Client{}
	if err := json.Unmarshal(raw, &next.session); err != nil {
		t.Fatal(err)
	}
	if !next.ChatDisplayConfig().DisableExcelPastePrompt || update("setttings", 2) || !next.ChatDisplayConfig().DisableExcelPastePrompt {
		t.Fatal("saved preference leaked between sessions")
	}
}
