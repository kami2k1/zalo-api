package client

import (
	"encoding/json"
	"fmt"
	"github.com/kami2k1/zalo-api/model"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPCMediaStorePreviewAndRemove(t *testing.T) {
	type call struct {
		path    string
		payload map[string]any
	}
	calls := make(chan call, 8)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		payload, err := encryptedPayloadFromRequest(r)
		if err != nil {
			t.Errorf("payload: %v", err)
		}
		calls <- call{r.Method + " " + r.URL.Path, payload}
		fmt.Fprint(w, `{"error_code":0,"data":[]}`)
	}))
	defer server.Close()
	c := newServiceTestClient(t, server.URL)
	defer c.Close()
	list := MediaStoreListReq{TargetID: "g42", IsGroup: true, Type: 2, StartTime: 1, EndTime: 2, LastMsgID: "123"}
	if _, err := c.File.PreviewMediaStore(t.Context(), list); err != nil {
		t.Fatal(err)
	}
	if got := <-calls; got.path != "POST /api/mediastore/preview" || len(got.payload) != 3 || got.payload["group_id"] != "42" || got.payload["imei"] == nil || got.payload["limit"] != float64(50) {
		t.Fatalf("group preview: %+v", got)
	}
	if _, err := c.File.PreviewOneOneMedia(t.Context(), MediaStoreListReq{}); err != nil {
		t.Fatal(err)
	}
	if got := <-calls; got.path != "POST /api/media/oneone/preview" || len(got.payload) != 1 || got.payload["limit"] != float64(50) {
		t.Fatalf("cloud preview: %+v", got)
	}
	if _, err := c.File.ListMediaStore(t.Context(), list); err != nil {
		t.Fatal(err)
	}
	if got := <-calls; len(got.payload) != 4 || got.payload["media_type"] != "file" || got.payload["last_id"] != "123" {
		t.Fatalf("list: %+v", got)
	}
	req := MediaStoreRemoveReq{TargetID: "g42", IsGroup: true, MediaID: "9007199254740993521", MediaType: "file"}
	if _, err := c.File.RemoveMediaStore(t.Context(), req); err != nil {
		t.Fatal(err)
	}
	if got := <-calls; got.path != "POST /api/mediastore/remove" || len(got.payload) != 3 || got.payload["media_id"] != req.MediaID.String() || got.payload["group_id"] != "42" || got.payload["media_type"] != "file" {
		t.Fatalf("group remove: %+v", got)
	}
	req.IsGroup = false
	req.MediaType = "media"
	if _, err := c.File.RemoveOneOneMedia(t.Context(), req); err != nil {
		t.Fatal(err)
	}
	if got := <-calls; got.path != "POST /api/media/oneone/remove" || len(got.payload) != 2 || got.payload["media_id"] != req.MediaID.String() || got.payload["media_type"] != "media" {
		t.Fatalf("cloud remove: %+v", got)
	}
	for _, bad := range []MediaStoreRemoveReq{{MsgIDs: []model.ID{"42"}}, {MediaType: "link"}, {MediaID: "12"}, {MediaID: "12", MediaType: "link", MsgIDs: []model.ID{"12"}}} {
		if _, err := c.File.RemoveOneOneMedia(t.Context(), bad); err == nil {
			t.Fatalf("accepted invalid remove: %+v", bad)
		}
	}
	if len(calls) != 0 {
		t.Fatal("invalid remove reached network")
	}
}

func TestPCMediaStoreFlags(t *testing.T) {
	c := &Client{}
	if c.MediaStoreConfig() != (MediaStoreConfig{}) {
		t.Fatal("incorrect PC defaults")
	}
	for _, name := range []string{"settings", "setttings"} {
		c.ingestServerInfoConfig(map[string]any{name: map[string]any{"features": map[string]any{"media_settings": map[string]any{"media_cloud": 1, "load_media_from_cloud_message": map[string]any{"my_cloud": true}}}}})
		expect := MediaStoreConfig{GroupMediaCloud: true, MyCloudFromMessages: true}
		if c.MediaStoreConfig() != expect {
			t.Fatalf("%s config=%+v", name, c.MediaStoreConfig())
		}
		raw, err := json.Marshal(c.session)
		if err != nil {
			t.Fatal(err)
		}
		var snapshot SessionSnapshot
		if err = json.Unmarshal(raw, &snapshot); err != nil || snapshot.MediaStore != expect {
			t.Fatalf("saved config=%+v err=%v", snapshot.MediaStore, err)
		}
		c.ingestServerInfoConfig(map[string]any{name: map[string]any{"features": map[string]any{"media_settings": map[string]any{"media_cloud": 0, "load_media_from_cloud_message": map[string]any{"my_cloud": "0"}}}}})
		if c.MediaStoreConfig() != (MediaStoreConfig{}) {
			t.Fatal("server disable ignored")
		}
	}
}
