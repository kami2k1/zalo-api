# Hướng dẫn xây dựng Bot Zalo PC với `github.com/kami2k1/zalo-api`

Tài liệu này hướng dẫn từng bước xây dựng bot CLI hoặc dịch vụ tự động hóa Zalo PC bằng Go: đăng nhập QR, lưu phiên `session.json`, đăng ký hàm xử lý sự kiện qua `client.Handle.On(...)`, gửi tin nhắn, tương tác nhóm, tải tệp/ảnh, tạo bình chọn và xử lý lỗi.

---

## 1. Khởi tạo Client & Đăng nhập

Khi đặt `SessionFile: "session.json"`, `zalo.NewClient` đọc tệp này nếu có để khôi phục cookie `zpw_sek`, khóa giải mã `zpw_enk`, `IMEI` và bản đồ domain dịch vụ. Nếu để trống `SessionFile`, client không tự đọc hoặc ghi tệp phiên.

```go
client, err := zalo.NewClient(zalo.Config{
	SessionFile:     "session.json",
	DeviceName:      "ZaloBot-CLI",
	Language:        "vi",
	AutoAckQueue:    true,
	SkipOldMessages: true,
	HandlerWorkers:  16,
})
if err != nil {
	log.Fatal(err)
}
defer client.Close()
```

### Quy trình ưu tiên khôi phục phiên trước khi quét QR

```go
if err := client.Auth.LoginQR(ctx, zalo.LoginQROptions{
	PrintTerminal: true,
	SavePNGPath:   "login-qr.png",
	OnState: func(st zalo.QRState) {
		log.Printf("Trạng thái QR: %s", st)
	},
}); err != nil {
	log.Fatal(err)
}
```

Nếu làm mới phiên thất bại, `LoginQR` trả lỗi. Kiểm tra lỗi mạng và thử lại trước khi yêu cầu QR mới bằng `Force: true`. Sau khi đăng xuất thành công, client dừng kết nối và lưu lại thông tin thiết bị mà không lưu cookie, khóa phiên hay UID.

> **Lưu ý bảo mật**: File `session.json` chứa `zpw_sek` và `zpw_enk` tương đương quyền truy cập tài khoản. Không đẩy `session.json` lên Git công khai.

---

## 2. Cơ chế đăng ký sự kiện `client.Handle.On(...)`

Bạn có thể đăng ký **bất kỳ số lượng hàm xử lý nào** cho từng loại sự kiện. Mỗi hàm trả về một `func()` để hủy đăng ký (unsubscribe) khi cần.

### Các chữ ký hàm được `client.Handle.On(...)` hỗ trợ

```go
// 1. Tin nhắn cá nhân (1:1)
unsub := client.Handle.On(func(ctx context.Context, m event.Message) {
	if m.IsSelf {
		return
	}
	log.Printf("[DM] %s: %s", m.UIDFrom, m.Content)
})
defer unsub()

// 2. Tin nhắn nhóm
client.Handle.On(func(ctx context.Context, m event.GroupMessage) {
	if m.IsSelf {
		return
	}
	log.Printf("[Group %s] %s: %s", m.GroupID, m.UIDFrom, m.Content)
})

// 3. Cảm xúc (Reaction)
client.Handle.On(func(ctx context.Context, r event.Reaction) {
	log.Printf("[React] %s thả %s vào msg=%s", r.SenderID, r.Icon, r.MsgID)
})

// 4. Thu hồi tin nhắn (Undo)
client.Handle.On(func(ctx context.Context, u event.Undo) {
	log.Printf("[Undo] %s thu hồi msg=%s", u.UIDFrom, u.GlobalMsgID)
})

// 5. Đang gõ phím (Typing)
client.Handle.On(func(ctx context.Context, t event.Typing) {
	log.Printf("[Typing] uid=%s group=%s", t.UID, t.GroupID)
})

// 6. Sự kiện quản trị nhóm (thêm/xóa thành viên, đổi tên, ghim...)
client.Handle.On(func(ctx context.Context, g event.GroupControl) {
	log.Printf("[GroupCtrl] group=%s act=%s", g.GroupID, g.SubType)
})

// 7. Sự kiện kết bạn / hủy kết bạn / chặn
client.Handle.On(func(ctx context.Context, f event.FriendControl) {
	log.Printf("[FriendCtrl] uid=%s act=%s", f.UID, f.Action)
})

// 8. Sự kiện kết nối / mất kết nối / lỗi
client.Handle.On(func(ctx context.Context, c event.Connected) {
	log.Printf("Đã kết nối WebSocket: %s (reconnected=%v)", c.Endpoint, c.Reconnected)
})
client.Handle.On(func(ctx context.Context, d event.Disconnected) {
	log.Printf("Mất kết nối WS code=%d retry=%v err=%v", d.Code, d.WillRetry, d.Err)
})
client.Handle.On(func(ctx context.Context, err error) {
	log.Printf("[Lỗi] %v", err)
})
```

Sau khi đăng ký các hàm xử lý, gọi `Listen` để nhận sự kiện. Hàm này chạy đến khi context bị hủy, client đóng hoặc kết nối gặp lỗi không thể tự khôi phục. Ví dụ trên dùng `SkipOldMessages: true` giống bot mẫu để tránh trả lời lệnh cũ khi kết nối.

```go
if err := client.Listen(ctx); err != nil && !errors.Is(err, context.Canceled) {
	log.Print(err)
}
```

---

## 3. Gửi tin nhắn cá nhân (`client.Message`)

### 3.1. Gửi văn bản, định dạng đậm/nghiêng, tin nhắn tự hủy (TTL)

```go
res, err := client.Message.SendText(ctx, zalo.SendTextReq{
	ToUID:   model.ID("1234567890123456789"),
	Text:    "Thông báo quan trọng!",
	Urgency: model.UrgencyImportant,
	TTL:     60000,
})
```

### 3.2. Trả lời tin nhắn kèm trích dẫn (Quote)

```go
client.Handle.OnMessage(func(ctx context.Context, m event.Message) {
	if !m.IsSelf && m.Content == "!reply" {
		_, _ = client.Message.Quote(ctx, zalo.SendQuoteReq{
			ToUID: m.UIDFrom,
			Text:  "Đây là phản hồi trích dẫn!",
			Quote: m.QuoteRef(),
		})
	}
})
```

### 3.3. Gửi thẻ liên kết (Link Card), Sticker, Danh thiếp, Thả cảm xúc, Thu hồi

```go
// Phân tích metadata link và gửi thẻ link
card, err := client.Message.ParseLink(ctx, "https://golang.org")
if err == nil {
	_, _ = client.Message.SendLink(ctx, zalo.SendLinkReq{
		ToUID:       targetUID,
		URL:         card.URL,
		Title:       card.Title,
		Description: card.Description,
		Thumbnail:   card.ThumbURL,
	})
}

// Gửi Sticker
_, _ = client.Message.SendSticker(ctx, zalo.SendStickerReq{
	ToUID:     targetUID,
	StickerID: 23338,
	CateID:    10425,
	Type:      7,
})

// Thả tim
_, _ = client.Message.React(ctx, zalo.ReactReq{
	ToUID:    targetUID,
	MsgID:    msgID,
	CliMsgID: cliMsgID,
	Icon:     model.ReactHeart,
})

// Thu hồi tin nhắn vừa gửi
_, _ = client.Message.Undo(ctx, zalo.UndoReq{
	ToUID:    targetUID,
	MsgID:    res.MsgID,
	CliMsgID: res.ClientID,
})
```

---

## 4. Tương tác & Quản trị Nhóm (`client.Group`)

### 4.1. Gửi tin nhắn nhóm & Tag (`@mention` / `@All`)

```go
// Gửi tin nhắn văn bản vào nhóm
_, _ = client.Group.SendText(ctx, zalo.GroupTextReq{
	GroupID: model.ID("g1234567890"),
	Text:    "Xin chào cả nhóm!",
})

// Tag thành viên hoặc @All (model.MentionAllID = "-1")
_, _ = client.Group.Mention(ctx, zalo.GroupMentionReq{
	GroupID: model.ID("g1234567890"),
	Text:    "@All Họp nhóm lúc 15:00 nhé!",
	Mentions: []model.Mention{
		{UID: model.MentionAllID, Offset: 0, Length: 4, Type: 1},
	},
})
```

### 4.2. Quản lý thành viên, quyền phó nhóm, duyệt thành viên và link nhóm

```go
// Lấy thông tin chi tiết nhóm
info, err := client.Group.GetInfo(ctx, model.ID("g1234567890"))

// Mời thành viên vào nhóm
_ = client.Group.Invite(ctx, zalo.GroupInviteReq{
	GroupID: model.ID("g1234567890"),
	UIDs:    []model.ID{"1111111111111111111"},
})

// Đuổi thành viên khỏi nhóm
_ = client.Group.Kick(ctx, model.ID("g1234567890"), []model.ID{"1111111111111111111"})

// Bổ nhiệm / Gỡ phó nhóm
_ = client.Group.AddAdmins(ctx, model.ID("g1234567890"), []model.ID{"1111111111111111111"})
_ = client.Group.RemoveAdmins(ctx, model.ID("g1234567890"), []model.ID{"1111111111111111111"})

// Duyệt yêu cầu tham gia nhóm
_ = client.Group.ReviewPendingMembers(ctx, model.ID("g1234567890"), []model.ID{"1111111111111111111"}, true)

// Lấy thông tin link mời nhóm
link, err := client.Group.GetLinkDetail(ctx, model.ID("g1234567890"))
```

---

## 5. Tải lên & Gửi Ảnh / File / Voice (`client.File`)

```go
imgBytes, _ := os.ReadFile("photo.png")
uploaded, err := client.File.UploadPhoto(ctx, zalo.UploadChunkReq{
	TargetID: targetUID,
	IsGroup:  false,
	FileName: "photo.png",
	Content:  imgBytes,
})
if err == nil {
	_, _ = client.File.SendPhoto(ctx, zalo.SendPhotoReq{
		TargetID:  targetUID,
		IsGroup:   false,
		PhotoID:   uploaded.PhotoID,
		ClientID:  uploaded.ClientID.String(),
		NormalURL: uploaded.NormalURL,
		HDURL:     uploaded.HDURL,
		ThumbURL:  uploaded.ThumbURL,
		Width:     uploaded.Width,
		Height:    uploaded.Height,
		Caption:   "Ảnh gửi từ bot Go",
	})
}
```

---

Nếu nhận `zalo.ErrUploadPending`, máy chủ chưa cung cấp URL. Giữ kết quả chứa `fileId` và kiểm tra kết nối WebSocket. Khi có listener, client chờ sự kiện hoàn tất tối đa 10 giây, trừ khi context hết hạn trước. Không tải lại cùng phần tệp chỉ vì URL chưa sẵn sàng.

## 6. Tạo Bình chọn (`client.Poll`) & Bảng tin nhóm (`client.Board`)

```go
poll, err := client.Poll.Create(ctx, zalo.CreatePollReq{
	GroupID:           model.ID("g1234567890"),
	Question:          "Trưa nay ăn gì?",
	Options:           []string{"Phở bò", "Bún chả", "Cơm tấm"},
	AllowMultiChoices: true,
})
```
