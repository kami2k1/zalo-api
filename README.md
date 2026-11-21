# zalo-api (`github.com/kami2k1/zalo-api`)

Thư viện **Pure Go (`CGO_ENABLED=0`)** dành cho Zalo PC (`26.10.20`, `type=24`, `zpw_ver=694`, `zpw_type=30`), hỗ trợ đăng nhập QR trên CLI/Web, khôi phục phiên `session.json`, nhận sự kiện thời gian thực qua WebSocket nhị phân với cơ chế đăng ký hàm kiểu Go (`client.Handle.On(...)`), và đầy đủ **22 nhóm dịch vụ** của Zalo PC.

## Tính năng nổi bật

- **Pure Go (`CGO_ENABLED=0`)**: Không phụ thuộc CGO, SQLite hay Electron. Build trực tiếp ra 1 file binary duy nhất cho Windows, Linux, macOS.
- **Đăng ký sự kiện chuẩn Go (`client.Handle.On(...)`)**: Truyền trực tiếp `func(ctx context.Context, ev event.Message)` hoặc dùng các hàm tiện ích `OnMessage`, `OnGroupMessage`, `OnReaction`, `OnError`... Không dùng kế thừa class kiểu Python OOP.
- **Đăng nhập QR & Quản lý phiên tự động**:
  - In mã QR Unicode ra terminal (`PrintTerminal: true`), lưu ảnh PNG (`SavePNGPath`), hoặc mở cổng web cục bộ kèm tự động làm mới khi QR hết hạn (`cmd/zalo-login`).
  - Tự động lưu và khôi phục `zpw_sek`, `zpw_enk`, `IMEI`, danh sách domain (`zpw_service_map_v3`) vào `session.json`.
- **Bao phủ toàn bộ 22 Service của Zalo PC**:
  `Auth`, `Message`, `File`, `Group`, `Friend`, `Profile`, `Conv`, `Board`, `Poll`, `Label`, `Alias`, `QuickMsg`, `AutoReply`, `Catalog`, `Transfer`, `Sticker`, `Cloud`, `Translate`, `Call`, `E2EE`, `Setting`, `Raw`.

## Cài đặt

```bash
go get github.com/kami2k1/zalo-api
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
		SessionFile:    "session.json",
		AutoAckQueue:   true,
		HandlerWorkers: 16,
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

## Công cụ CLI đi kèm

- **Đăng nhập QR qua giao diện Web cục bộ**:
  ```bash
  go run ./cmd/zalo-login
  ```
- **Chạy Bot mẫu**:
  ```bash
  go run ./cmd/examples/simple-bot
  ```

## Tài liệu chi tiết

- [Hướng dẫn viết Bot (`docs/BOT_GUIDE.md`)](./docs/BOT_GUIDE.md)
- [Tài liệu tham chiếu toàn bộ 22 Service & Event (`docs/API_REFERENCE.md`)](./docs/API_REFERENCE.md)
- [Kiến trúc & Thiết kế (`PLAN.md`)](./PLAN.md)
- [Gọi Video/Thoại Pure Go (docs/VIDEO_CALL.md)](./docs/VIDEO_CALL.md)
