### Đã chuyển sang giả lập TLS + HTTP/2 giống Chrome 108 (BoringSSL của Electron 22.3.9)
- HTTP (`internal/httpclient/client.go`): dùng `github.com/bogdanfinn/tls-client` (`profiles.Chrome_108`) + `github.com/bogdanfinn/fhttp` (giả lập ClientHello/JA3/JA4, HTTP/2 SETTINGS/WINDOW_UPDATE và thứ tự header).
- WebSocket (`internal/ws/conn.go` qua `Client.HTTPClient()`): dùng `tlsHC.GetTLSDialer()` (uTLS `Chrome_108`, ép ALPN `http/1.1`).
- Nếu truyền `Config.HTTPClient != nil` (ví dụ `httptest.Server` trong unit test), client vẫn giữ nhánh `net/http` chuẩn.

ĐỪNG TIN AI BẠN À 
TẤT CẢ CHỈ LÀ GIẢ LẬP 
