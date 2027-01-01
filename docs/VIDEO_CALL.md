# Gọi Video/Thoại Pure Go (`client.Call.DialMediaCall`)

Bot gọi Zalo 1-1 và phát video H.264 cùng âm thanh Opus từ tệp media. Mã Go có thể biên dịch với `CGO_ENABLED=0` cho Linux, macOS và Windows. Việc chuyển mã dùng FFmpeg bên ngoài. Xem [`call_media.go`](../client/call_media.go).

## 1. Yêu cầu

- `ffmpeg` trong `PATH`, có `libopus`, `libx264` và các bộ lọc `aresample`, `alimiter`.
- Phiên đăng nhập hợp lệ (`session.json`) và client đang `Listen` để nhận tín hiệu cuộc gọi.
- Người nhận phải là bạn bè hoặc có thể nhận cuộc gọi từ bot.

## 2. Ví dụ

Hàm này thực hiện cuộc gọi thật. Truyền UID của người đã đồng ý nhận cuộc gọi thử và đường dẫn tệp media. Chương trình chờ sự kiện kết nối trước khi gọi.

```go
package example

import (
	"context"
	"fmt"
	"time"

	zalo "github.com/kami2k1/zalo-api"
	"github.com/kami2k1/zalo-api/event"
	"github.com/kami2k1/zalo-api/model"
)

func CallVideo(parent context.Context, uid model.ID, mediaPath string) error {
	if id, err := uid.Uint64(); err != nil || id == 0 || uid.String() != uid.StripGroupPrefix() || mediaPath == "" {
		return fmt.Errorf("cần UID cá nhân và tệp media")
	}
	client, err := zalo.NewClient(zalo.Config{SessionFile: "session.json", SkipOldMessages: true})
	if err != nil {
		return err
	}
	defer client.Close()
	ctx, cancel := context.WithTimeout(parent, 4*time.Minute)
	defer cancel()
	if err := client.Auth.LoginQR(ctx, zalo.LoginQROptions{PrintTerminal: true}); err != nil {
		return err
	}
	ready := make(chan struct{}, 1)
	unsubscribe := client.Handle.OnConnected(func(context.Context, event.Connected) {
		select {
		case ready <- struct{}{}:
		default:
		}
	})
	defer unsubscribe()
	stopped := make(chan error, 1)
	go func() { stopped <- client.Listen(ctx) }()
	select {
	case <-ready:
	case err := <-stopped:
		return fmt.Errorf("WebSocket đã dừng trước khi gọi (%v)", err)
	case <-ctx.Done():
		return ctx.Err()
	}
	sess, err := client.Call.DialMediaCall(ctx, zalo.MediaCallConfig{
		CalleeID: uid, IsVideo: true, MediaPath: mediaPath, LoopMedia: true,
		OnRinging:  func(id int) { fmt.Println("đổ chuông", id) },
		OnAnswered: func(id int) { fmt.Println("đã nghe máy", id) },
		OnEnded:    func(id int, reason string) { fmt.Println("kết thúc", id, reason) },
	})
	if err != nil {
		return err
	}
	defer sess.Close()
	select {
	case <-sess.Done():
		return nil
	case err := <-stopped:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}
```

## 3. `MediaCallConfig`

| Trường | Ý nghĩa |
|---|---|
| `CalleeID` | UID người nhận |
| `IsVideo` | `true` gọi video, `false` gọi thoại |
| `MediaPath` | File có cả hình + tiếng (mp4, mkv...) |
| `VideoPath` / `AudioPath` | Nguồn riêng cho hình / tiếng, dùng thay `MediaPath` |
| `LoopMedia` | Lặp media khi hết file |
| `OnRinging`, `OnAnswered`, `OnEnded` | Callback trạng thái cuộc gọi |
| `OnLog` | Nhận log nội bộ theo `tag` (`ZRTP`, `RTP>A`, `RTP>V`, `STATS`...) |

`MediaCallSession`: `CallID()`, `Ringing()`, `Answered()`, `Done()` (channel), `Stats()` (`MediaCallStats`), `Close()`.

## 4. Luồng cuộc gọi

1. Gọi `/api/voicecall/*` lấy server relay, gửi lệnh `401` (yêu cầu gọi) với `sessId`, codec, danh sách P2P/relay.
2. Thăm dò các relay ZRTP (UDP `:4200`), chọn relay trả lời nhanh, lấy `token` + địa chỉ public.
3. Gửi `416` (ringing). Callee đổ chuông, nhận `ring_ring`.
4. Callee bấm Nghe, nhận `answer`. Bot ping ZRTP, gửi `408` (answerack), gọi `GetInfo` (`/api/voicecall/conf`).
5. Bot đẩy RTP/RTCP qua relay: audio PT `112`, video H.264 PT `97` (phân mảnh), SSRC = UID 32-bit.
6. Kết thúc bằng `Close()` hoặc khi callee cúp (`ENDED`).

## 5. Thông số media theo mã hiện tại

| Mục | Giá trị |
|---|---|
| Codec audio thương lượng | `opus/16000/1`, PT 112, frame 20ms |
| RTP timestamp audio | +320 mỗi gói |
| Encode Opus | 16 kHz mono, 28 kbps, VBR, `-application audio`, bộ lọc `aresample=16000,alimiter=limit=0.95` |
| Gói audio RTP | Header `0x90`, extension `BEDE` TWCC (ID 5) với counter u16 |
| Video | H.264, PT 97, phân mảnh |
| Relay | Gói bọc type `0x03` + token (little-endian) |

## 6. Bài học và giới hạn

- **Icon mic gạch đỏ `[Min 🔇]`**: biến mất khi gửi `GetInfo` với `"isOnMic": 0`. Cờ này mang nghĩa ngược với tên gọi.
- **Chất lượng audio là trần của Zalo**: codec duy nhất được chấp nhận là `opus/16000/1`. Thử `opus/48000/2` thì callee không vào được cuộc gọi. Mono 16kHz chỉ giữ dải tần tới 8kHz, nên nhạc nghe kém hơn file gốc.
- **Không dùng `volume=2.0`**: khuếch đại làm méo tiếng. Dùng `alimiter` để chống vỡ.
- Cấu hình mặc định ở [media_cache.go](../client/media_cache.go). Chất lượng nghe và tỷ lệ mất gói phụ thuộc thiết bị và đường truyền.
- **Không có tiếng dù gửi đúng?** Kiểm tra thiết bị phát của máy nhận (nhiều loa/tai nghe, thiết bị mặc định của Zalo). Đã gặp trường hợp này khi test, không phải lỗi code.
- **Kết nối ngẫu nhiên hỏng**: có lần `audRx=0`, callee hiện "Kết nối không ổn định". Gọi lại thường ổn. Kiểm tra `STATS`: `audRx` và `rtcpRx` phải tăng liên tục.
- **Đóng cửa sổ Zalo Call cũ** trước khi gọi lại, nếu không callee dễ báo từ chối (`rejected_status_1`).

## 7. Chẩn đoán

Dùng `OnLog` hoặc `sess.Stats()`. Chỉ số khỏe: `audTx` ≈ `audRx` (~50 gói/s mỗi chiều), `rtcpRx` tăng đều, `vidTxFrames` tăng ~24 khung/s.

Log cuộc gọi phía Zalo desktop: `%APPDATA%\ZaloData\cal\voip.log`.
