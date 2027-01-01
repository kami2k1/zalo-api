package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSyncDownloadReportsBytesBeforeEOF(t *testing.T) {
	for _, known := range []bool{true, false} {
		t.Run(fmt.Sprint("known-length-", known), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
			defer cancel()
			read := make(chan struct{}, 1)
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if known {
					w.Header().Set("Content-Length", "8")
				}
				fmt.Fprint(w, "part")
				w.(http.Flusher).Flush()
				select {
				case <-read:
					fmt.Fprint(w, "done")
				case <-ctx.Done():
					t.Error("download buffered the entire file before notifying the caller")
				}
			}))
			defer srv.Close()
			c := newServiceTestClient(t, srv.URL)
			defer c.Close()
			var last int64
			got, err := c.Cloud.DownloadAuthenticatedProgress(ctx, srv.URL, 8, func(received, total int64) {
				if received <= last || received > 8 || known && total != 8 || !known && total != 0 {
					t.Errorf("progress %d/%d after %d", received, total, last)
				}
				last = received
				if received == 4 {
					read <- struct{}{}
				}
			})
			if err != nil || string(got) != "partdone" || last != 8 {
				t.Fatalf("read %d bytes, last progress %d, err %v", len(got), last, err)
			}
		})
	}
}

func TestLastMessagesChecksNestedResponseBeforeReportingSuccess(t *testing.T) {
	const messages = `{"groupMsgs":[{"msgId":"9007199254740993","idTo":"51"}]}`
	for _, tc := range []struct {
		body string
		code int
	}{
		{messages, 0},
		{`{"data":` + messages + `,"error_code":0}`, 0},
		{`{"data":"{\"error_code\":-72,\"data\":{}}"}`, -72},
		{`{"error_code":211,"data":` + messages + `}`, 211},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/api/preloadconvers/get-last-msgs" {
				t.Error("unexpected route")
			}
			fmt.Fprintf(w, `{"error_code":0,"data":%s}`, tc.body)
		}))
		c := newServiceTestClient(t, srv.URL)
		raw, err := c.Conv.GetLastMsgs(t.Context(), map[string]string{"51_1": "9007199254740992"})
		c.Close()
		srv.Close()
		if tc.code == 0 {
			if err != nil || string(raw) != messages {
				t.Fatalf("messages altered: %s (%v)", raw, err)
			}
		} else {
			var api *APIError
			if !errors.As(err, &api) || api.ErrorCode != tc.code || api.ServiceCode != 10053 || len(raw) != 0 {
				t.Fatalf("nested failure %d became success: %s (%v)", tc.code, raw, err)
			}
		}
	}
}

func TestSyncSocketChecksInnerStatusWithoutRewritingSuccess(t *testing.T) {
	for _, cmd := range []uint16{590, 591, 592} {
		for _, failure := range []string{`{"code":211,"message":"busy"}`, `{"data":{"error_code":211}}`, `"{\"err\":211}"`} {
			key, result, ok := parseSocketReply(cmd, []byte(`{"error_code":0,"data":{"reqId":"123","data":`+failure+`}}`))
			var api *APIError
			if !ok || key.id != "123" || !errors.As(result.err, &api) || api.ServiceCode != int(cmd) || api.ErrorCode != 211 {
				t.Fatalf("cmd %d nested error was lost: %v", cmd, result.err)
			}
		}
		_, result, ok := parseSocketReply(cmd, []byte(`{"reqId":"123","data":{"code":0,"syncId":"active"}}`))
		if !ok || result.err != nil || !strings.Contains(string(result.data), `"syncId":"active"`) {
			t.Fatalf("cmd %d changed reply: %s (%v)", cmd, result.data, result.err)
		}
	}
}

func TestSyncReplyRejectsErrorsBesideRequestIDAndQuotedCodes(t *testing.T) {
	for _, cmd := range []uint16{590, 591, 592} {
		for _, raw := range []string{
			`{"reqId":"123","code":211,"data":{}}`,
			`{"error_code":"211","data":{"reqId":"123","data":{}}}`,
			`{"reqId":"123","data":{"errorCode":"211"}}`,
			`{"reqId":"123","data":{"data":{"err":"211"}}}`,
		} {
			key, result, ok := parseSocketReply(cmd, []byte(raw))
			var api *APIError
			if !ok || key.id != "123" || !errors.As(result.err, &api) || api.ErrorCode != 211 || api.ServiceCode != int(cmd) {
				t.Fatalf("cmd=%d wire=%s err=%v", cmd, raw, result.err)
			}
		}
		_, result, ok := parseSocketReply(cmd, []byte(`{"reqId":"123","data":{"code":"invalid"}}`))
		if !ok || result.err == nil {
			t.Fatal("malformed status silently succeeded")
		}
		_, result, ok = parseSocketReply(cmd, []byte(`{"reqId":"123","error_code":"0","data":{"code":"0","syncId":"s"}}`))
		if !ok || result.err != nil || !strings.Contains(string(result.data), "syncId") {
			t.Fatal("valid quoted zero rejected")
		}
	}
}
