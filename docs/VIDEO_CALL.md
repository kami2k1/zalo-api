# Gọi Video/Thoại Pure Go (`client.Call.DialMediaCall`)

Bot gọi Zalo 1-1, phát video H.264 + âm thanh Opus từ file media. 100% Go (`CGO_ENABLED=0`), chạy Linux/macOS/Windows, không cần `ZaloCall.exe`. Code: [`call_media.go`](../call_media.go).

## 1. Yêu cầu

- `ffmpeg` trong `PATH`, có `libopus`, `libx264`, `libsoxr` (dùng để giải mã, resample, mã hóa).
- Phiên đăng nhập hợp lệ (`session.json`) và client đang `Listen` để nhận tín hiệu cuộc gọi.
- Người nhận phải là bạn bè hoặc có thể nhận cuộc gọi từ bot.

## 2. Ví dụ

```go
client, _ := zalo.NewClient(zalo.Config{SessionFile: "session.json", AutoAckQueue: true})
defer client.Close()

ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
defer cancel()
go client.Listen(ctx)
time.Sleep(2500 * time.Millisecond)

sess, err := client.Call.DialMediaCall(ctx, zalo.MediaCallConfig{
	CalleeID:  model.ID("5095464833195895176"),
	IsVideo:   true,
	MediaPath: "video.mp4",
	LoopMedia: true,
	OnRinging: func(callID int) { fmt.Println("đổ chuông", callID) },
	OnAnswered: func(callID int) { fmt.Println("đã nghe máy", callID) },
	OnEnded: func(callID int, reason string) { fmt.Println("kết thúc", reason) },
})
if err != nil {
	log.Fatal(err)
}
defer sess.Close()

select {
case <-sess.Done():
case <-ctx.Done():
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

## 5. Thông số media (đã kiểm chứng bằng cuộc gọi thật)

| Mục | Giá trị |
|---|---|
| Codec audio thương lượng | `opus/16000/1`, PT 112, frame 20ms |
| RTP timestamp audio | +320 mỗi gói |
| Encode Opus | 16kHz mono, 48 kbps, VBR, `-application audio`, limiter `alimiter=limit=0.9`, resample `soxr` |
| Gói audio RTP | Header `0x90`, extension `BEDE` TWCC (ID 5) với counter u16 |
| Video | H.264, PT 97, phân mảnh |
| Relay | Gói bọc type `0x03` + token (little-endian) |

## 6. Bài học và giới hạn

- **Icon mic gạch đỏ `[Min 🔇]`**: biến mất khi gửi `GetInfo` với `"isOnMic": 0`. Cờ này mang nghĩa ngược với tên gọi.
- **Chất lượng audio là trần của Zalo**: codec duy nhất được chấp nhận là `opus/16000/1`. Thử `opus/48000/2` thì callee không vào được cuộc gọi. Mono 16kHz chỉ giữ dải tần tới 8kHz, nên nhạc nghe kém hơn file gốc.
- **Không dùng `volume=2.0`**: khuếch đại làm méo tiếng. Dùng `alimiter` để chống vỡ.
- **Bitrate**: 20 kbps nghe rè, 48 kbps rõ hơn và mất gói thấp (~0.6% trên đường test).
- **Không có tiếng dù gửi đúng?** Kiểm tra thiết bị phát của máy nhận (nhiều loa/tai nghe, thiết bị mặc định của Zalo). Đã gặp trường hợp này khi test, không phải lỗi code.
- **Kết nối ngẫu nhiên hỏng**: có lần `audRx=0`, callee hiện "Kết nối không ổn định". Gọi lại thường ổn. Kiểm tra `STATS`: `audRx` và `rtcpRx` phải tăng liên tục.
- **Đóng cửa sổ Zalo Call cũ** trước khi gọi lại, nếu không callee dễ báo từ chối (`rejected_status_1`).

## 7. Chẩn đoán

Dùng `OnLog` hoặc `sess.Stats()`. Chỉ số khỏe: `audTx` ≈ `audRx` (~50 gói/s mỗi chiều), `rtcpRx` tăng đều, `vidTxFrames` tăng ~24 khung/s.

Log cuộc gọi phía Zalo desktop: `%APPDATA%\ZaloData\cal\voip.log`.
