# Đóng góp cho Zalo API

Đây là dự án cộng đồng độc lập, không chính thức. Hãy đọc [cách báo lỗi bảo mật](SECURITY.md) nếu vấn đề có thể làm lộ dữ liệu.

## Chọn đúng repo

- [zalo-api](https://github.com/kami2k1/zalo-api) xử lý kết nối, sự kiện, các dịch vụ và kiểu dữ liệu. Bắt đầu từ `client/client_events.go`, `event/`, `model/` hoặc `client/service_*.go`.
- [zalo-go](https://github.com/kami2k1/zalo-go) xử lý giao diện SDL, kho cục bộ, đồng bộ và cuộc gọi. Bắt đầu từ `internal/desktop/sync.go`, `internal/desktop/offline_reload.go`, `internal/inbox/` hoặc `internal/desktop/calls.go`.

## Giữ tương thích import

Đặt triển khai và kiểm thử trong `client/`. Sau khi sửa API, chạy `go generate .` ở gốc module để tạo lại `zalo.go` rồi chạy `go run ./internal/cmd/apidoc` để cập nhật tài liệu. Đưa cả hai kết quả vào PR nếu có thay đổi. Lệnh `go run ./internal/cmd/facade -check` chỉ kiểm tra, không ghi đè tệp. Các ví dụ và [bài kiểm thử tương thích](client/facade_test.go) dùng đường dẫn import gốc.

## Chuẩn bị và kiểm thử

Fork [repo này](https://github.com/kami2k1/zalo-api/fork), thay `TEN_GITHUB` rồi chạy với Go 1.27.1 hoặc mới hơn.

```sh
git clone https://github.com/TEN_GITHUB/zalo-api.git
cd zalo-api
git remote add upstream https://github.com/kami2k1/zalo-api.git
git switch -c fix/offline-reload
go mod verify
go run ./internal/cmd/facade -check
go vet ./...
go test -count=1 ./...
go -C signal test -count=1 ./...
```

Thư mục `signal` là module riêng, phụ thuộc `go.mau.fi/libsignal` theo GPL-3.0. Đọc [giới hạn tương thích](signal/README.md) trước khi làm việc với module đó. Khi sửa API, chạy `go run ./internal/cmd/apidoc` và kiểm tra thay đổi trong `docs/API_REFERENCE.md`.

Muốn sửa đồng thời hai dự án, clone cả hai cạnh nhau rồi chạy lệnh sau **từ thư mục cha**, nơi chưa có `go.work`.

```sh
go work init ./zalo-api ./zalo-go
go -C zalo-go list -m github.com/kami2k1/zalo-api
go -C zalo-go build ./...
go -C zalo-go test ./internal/inbox ./internal/search ./internal/photo ./internal/ocr
```

Kiểm thử giao diện trong `internal/desktop` cần SDL2. Trên Windows, chạy `.\build.ps1` trong thư mục `zalo-go`.

Giữ `go.work` và `go.work.sum` trên máy. Khi gửi PR, thử lại với `GOWORK=off` để phát hiện phụ thuộc chỉ có trên máy. Nếu thay đổi cần bản core mới, hãy gửi PR core trước và ghi rõ phiên bản cần cập nhật trong PR ứng dụng. Xem [Go workspaces](https://go.dev/doc/tutorial/workspaces).

## Tái hiện, sửa, gửi PR

1. Tìm issue tương tự. Ghi rõ bản Go, hệ điều hành, commit, bước tái hiện, kết quả mong đợi và kết quả quan sát. Nếu cần đối chiếu bản PC, xem [cách trích xuất và định dạng JS cục bộ](docs/PC-REFERENCE.md).
2. Viết test với máy chủ giả hoặc dữ liệu mẫu. Tránh gửi tin, gọi điện, đăng nhập hay ghi dữ liệu thật trong test tự động. Định dạng các tệp Go đã sửa bằng `gofmt`.
3. Chạy kiểm thử, `git diff --check` và xem `git diff --cached` trước khi commit. Không thêm dữ liệu tài khoản, mã trích xuất, bản cài hay tài nguyên bên thứ ba.
4. Push nhánh lên fork và mở pull request vào `kami2k1/zalo-api:main`. Nêu nguyên nhân, cách sửa, kết quả test và phần chưa xác minh. Mỗi PR nên xử lý một vấn đề.

Chỉ gửi mã bạn có quyền đóng góp theo [MIT](LICENSE). Tên gọi và tài nguyên của bên thứ ba vẫn thuộc chủ sở hữu tương ứng.
