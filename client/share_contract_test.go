package client

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestShareContactAndLinkContracts(t *testing.T) {
	for _, group := range []bool{false, true} {
		for _, mode := range []string{"personal", "official", "link"} {
			scope := "message"
			if group {
				scope = "group"
			}
			t.Run(scope+"/"+mode, func(t *testing.T) {
				wantPath := "/api/" + scope + "/contact"
				if mode == "link" {
					wantPath = "/api/message/link"
					if group {
						wantPath = "/api/group/sendlink"
					}
				}
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					v, err := encryptedPayloadFromRequest(r)
					if err != nil || r.URL.Path != wantPath || r.Method != http.MethodPost {
						t.Errorf("unexpected %s %s: %v", r.Method, r.URL.Path, err)
						return
					}
					if group && v["grid"] != "51" || !group && v["toId"] != "52" || v["ttl"] != float64(5000) {
						t.Errorf("incorrect destination or TTL: %+v", v)
					}
					if mode == "link" {
						if v["type"] != float64(5) || v["href"] != "https://example.org/item" {
							t.Errorf("lost link metadata: %+v", v)
						}
					} else {
						if v["contactId"] != "53" || v["qrCodeUrl"] != "https://example.org/qr" {
							t.Errorf("wrong card payload: %+v", v)
						}
						if mode == "official" {
							_, hasPhone := v["phone"]
							_, hasVCard := v["vCard"]
							if hasPhone || hasVCard || v["oaShortLink"] != "oa-card" || group && v["visibility"] != float64(2) {
								t.Errorf("incorrect official account fields: %+v", v)
							}
						} else if v["vCard"] != "53" || v["phone"] != "fixture" || v["oaShortLink"] != nil {
							t.Errorf("incorrect personal fields: %+v", v)
						}
					}
					_, _ = w.Write([]byte(`{"error_code":0,"data":{"msgId":"88"}}`))
				}))
				defer server.Close()
				client := newServiceTestClient(t, server.URL)
				defer client.Close()
				oa := mode == "official"
				short := ""
				if oa {
					short = "oa-card"
				}
				var err error
				switch {
				case mode == "link" && group:
					_, err = client.Group.SendLink(t.Context(), GroupLinkReq{GroupID: "g51", Type: 5, URL: "https://example.org/item", TTL: 5000})
				case mode == "link":
					_, err = client.Message.SendLink(t.Context(), SendLinkReq{ToUID: "52", Type: 5, URL: "https://example.org/item", TTL: 5000})
				case group:
					_, err = client.Group.SendContact(t.Context(), GroupContactReq{GroupID: "g51", ContactUID: "53", Phone: "fixture", IsOA: oa, OAShortLink: short, QRCodeURL: "https://example.org/qr", Visibility: 2, TTL: 5000})
				default:
					_, err = client.Message.SendContact(t.Context(), SendContactReq{ToUID: "52", ContactUID: "53", Phone: "fixture", IsOA: oa, OAShortLink: short, QRCodeURL: "https://example.org/qr", TTL: 5000})
				}
				if err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}
