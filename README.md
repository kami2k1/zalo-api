# Zalo API

Thư viện Go cho người phát triển ứng dụng và bot. Dự án desktop dùng thư viện này nằm tại [zalo-go](https://github.com/kami2k1/zalo-go).

> [!WARNING]
> **Đây là dự án cộng đồng không chính thức, độc lập với Zalo và VNG.** Zalo và VNG không phát hành, tài trợ hay bảo chứng cho dự án này. Giao thức có thể thay đổi, dẫn đến lỗi đăng nhập, thiếu tin hoặc gián đoạn dịch vụ. Hãy bắt đầu bằng dữ liệu mẫu và chỉ thử trực tuyến với tài khoản được phép sử dụng. Không gửi mã QR đăng nhập, cookie, khóa phiên hay nội dung trò chuyện cho người khác.

[Đóng góp](CONTRIBUTING.md) · [Tra hàm core, JS và giao diện](map.md) · [Đối chiếu JavaScript của Zalo PC](docs/PC-REFERENCE.md) · [Báo lỗi bảo mật](SECURITY.md) · [MIT](LICENSE)

Thư viện **Pure Go (`CGO_ENABLED=0`)** hỗ trợ đăng nhập QR trên CLI/Web, khôi phục phiên `session.json`, nhận sự kiện thời gian thực qua WebSocket nhị phân với cơ chế đăng ký hàm kiểu Go (`client.Handle.On(...)`), và **22 nhóm dịch vụ**. Xem [phạm vi hỗ trợ và thay đổi API](./docs/MIGRATION.md).

Zalo Go đặt `Config.DesktopVersion = 700` theo Zalo PC 26.12.20. Khi tạo máy khách hoặc nạp phiên, thư viện dùng mã nền tảng Windows 24, Linux 25 hoặc macOS 23. Nếu để trường này bằng 0, thư viện giữ cách khôi phục phiên cũ và mặc định dùng phiên bản 694, loại 24 cho phiên mới. Phiên bản có thể ảnh hưởng đến các tùy chọn do máy chủ trả về.

## Tính năng nổi bật

- **Pure Go (`CGO_ENABLED=0`)**: Không phụ thuộc CGO, SQLite hay Electron. Build cho Windows, Linux và macOS. Tính năng phát media trong cuộc gọi sử dụng FFmpeg bên ngoài.
- **Đăng ký sự kiện chuẩn Go (`client.Handle.On(...)`)**: Truyền trực tiếp `func(ctx context.Context, ev event.Message)` hoặc dùng các hàm tiện ích `OnMessage`, `OnGroupMessage`, `OnReaction`, `OnError`... Không dùng kế thừa class kiểu Python OOP.
- **Sự kiện offline và trạng thái biên nhận**: `event.Message.Offline` và `event.GroupMessage.Offline` phân biệt tin kéo bù từ hàng đợi offline. `DecodeMessageReceipt` chuẩn hóa trạng thái đã nhận/đã xem mà không làm mất các ID lớn hơn giới hạn số nguyên JavaScript.
- **Đồng bộ điện thoại và gửi đồng thời**: `SyncState` có decoder cho `syncmsg_info`, `upload_batch` và `transfer_status`. `PhoneSyncConfig`, `ReceiptConfig` và `BroadcastConfig` phản ánh các cờ máy chủ đã nhận, để ứng dụng chọn V1/V2 và giới hạn gửi theo tài khoản.
- **Đăng nhập QR & Quản lý phiên tự động**:
  - In mã QR Unicode ra terminal (`PrintTerminal: true`), lưu ảnh PNG (`SavePNGPath`), hoặc mở cổng web cục bộ kèm tự động làm mới khi QR hết hạn (`cmd/zalo-login`).
  - Tự động lưu và khôi phục `zpw_sek`, `zpw_enk`, `IMEI`, danh sách domain (`zpw_service_map_v3`) vào `session.json`.
- **22 nhóm API**
  `Auth`, `Message`, `File`, `Group`, `Friend`, `Profile`, `Conv`, `Board`, `Poll`, `Label`, `Alias`, `QuickMsg`, `AutoReply`, `Catalog`, `Transfer`, `Sticker`, `Cloud`, `Translate`, `Call`, `E2EE`, `Setting`, `Raw`.

## Cấu trúc mã nguồn

- [client/](client/) chứa triển khai các dịch vụ, phiên đăng nhập, cuộc gọi và bài kiểm thử tương ứng. Xem [client.go](client/client.go) để tìm điểm khởi tạo.
- [event/](event/) và [model/](model/) chứa kiểu sự kiện và dữ liệu. Các ví dụ dùng thư viện nằm trong [cmd/examples/](cmd/examples/).
- [zalo.go](zalo.go) giữ đường dẫn import `github.com/kami2k1/zalo-api` với tên package `zalo`. Mã đang dùng `zalo.NewClient` không cần đổi import. File này được tạo bằng `go generate .`. Hãy sửa mã trong `client/` rồi chạy lại lệnh đó.

Kiểu dữ liệu ở gốc là bí danh của kiểu trong `client`. Vì vậy `reflect.Type.PkgPath()` của các kiểu đã chuyển sẽ có hậu tố `/client`. Dùng `errors.Is` và `errors.As` để kiểm tra lỗi. Không gán lại các biến lỗi công khai vì việc gán ở package này không cập nhật biến ở package kia.

## Cài đặt

```bash
go get github.com/kami2k1/zalo-api@latest
```

## Khởi chạy nhanh (Simple Bot)

```go
package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"strings"

	zalo "github.com/kami2k1/zalo-api"
	"github.com/kami2k1/zalo-api/event"
	"github.com/kami2k1/zalo-api/model"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	client, err := zalo.NewClient(zalo.Config{
		SessionFile:     "session.json",
		AutoAckQueue:    true,
		SkipOldMessages: true,
		HandlerWorkers:  16,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	if err := client.Auth.LoginQR(ctx, zalo.LoginQROptions{
		PrintTerminal: true,
		SavePNGPath:   "login-qr.png",
	}); err != nil {
		log.Fatal(err)
	}

	client.Handle.On(func(ctx context.Context, m event.Message) {
		if m.IsSelf {
			return
		}
		if strings.TrimSpace(m.Content) == "!ping" {
			_, _ = client.Message.SendText(ctx, zalo.SendTextReq{
				ToUID: m.UIDFrom,
				Text:  "pong!",
			})
		}
	})

	client.Handle.On(func(ctx context.Context, m event.GroupMessage) {
		if m.IsSelf {
			return
		}
		if strings.TrimSpace(m.Content) == "!react" {
			_, _ = client.Group.React(ctx, zalo.GroupReactReq{
				GroupID:  m.GroupID,
				MsgID:    m.MsgID,
				CliMsgID: m.CliMsgID,
				Icon:     model.ReactHeart,
			})
		}
	})

	if err := client.Listen(ctx); err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal(err)
	}
}
```

## Công cụ CLI

`go run ./cmd/zalo-login` in địa chỉ trang đăng nhập cục bộ để bạn mở trong trình duyệt. Mặc định chương trình đăng nhập và kết nối WebSocket. Dùng `-listen=false` để bỏ qua kết nối WebSocket. Các kiểm tra đã bật bằng `-smoke`, `-test-self` hoặc `-peer` vẫn chạy trước khi thoát.

| Tùy chọn | Tác dụng |
|---|---|
| `-force-qr` | Yêu cầu mã QR mới khi phiên cũ không còn dùng được |
| `-smoke` | Kiểm tra các API đọc và keepalive |
| `-test-self` | Chạy kiểm tra, gửi tin đến chính tài khoản, tương tác rồi thử thu hồi |
| `-peer UID` | Thực hiện thao tác thật với người khác, gồm gửi tin, tệp và cuộc gọi |

`go run ./cmd/zalo-cli -h` liệt kê lệnh dùng trên terminal. Ví dụ sau đọc thông tin tài khoản, liệt kê nhóm và theo dõi mã sự kiện.

```bash
go run ./cmd/zalo-cli me
go run ./cmd/zalo-cli groups
go run ./cmd/zalo-cli listen
```

## Bot mẫu

- `go run ./cmd/examples/simple-bot` trả lời lệnh chat. Tự nhận cuộc gọi cần `-auto-answer`. Tự kết bạn và gửi lời chào cần `-auto-friend`. Bật `-allow-calls` để cho phép lệnh gọi ra.
- `go run ./cmd/examples/full-group-bot -group g123456` chỉ trả lời nhóm đã chọn. Thay ID bằng ID nhóm dùng để thử nghiệm. Bot hỗ trợ `!help`, `!ping`, `!id`, `!info` và `!heart`.

## Kiểm tra cục bộ

```bash
go run ./internal/cmd/facade -check
go build ./...
go vet ./...
go test -count=1 ./...
go -C signal test -count=1 ./...
```

Các bài test sử dụng máy chủ cục bộ và dữ liệu mô phỏng. Module [Signal](./signal/README.md) có `go.mod` riêng. Các phương thức HTTP của `client.E2EE` cần payload đã chuẩn bị. **Bản mã Signal cục bộ không tương thích với bản PC đã đối chiếu** vì nhãn HKDF khác nhau ở cả chat riêng và nhóm. Không gửi bản mã thử nghiệm hoặc đăng ký khóa tạm với tài khoản thật.

## Tài liệu chi tiết

- [Hướng dẫn viết Bot (`docs/BOT_GUIDE.md`)](./docs/BOT_GUIDE.md)
- [Tài liệu tham chiếu toàn bộ 22 Service & Event (`docs/API_REFERENCE.md`)](./docs/API_REFERENCE.md)
- [Cách đối chiếu hành vi của bản PC](docs/PC-REFERENCE.md)
- [Gọi Video/Thoại Pure Go (docs/VIDEO_CALL.md)](./docs/VIDEO_CALL.md)

## Giấy phép

Mã do dự án phát triển sử dụng [MIT](LICENSE). Các thư viện bên thứ ba giữ giấy phép riêng. Module [signal](signal/README.md) dùng phụ thuộc GPL-3.0 và tách biệt với module gốc. Video ví dụ không đi kèm. Hãy dùng tệp bạn có quyền sử dụng.
