# Kế hoạch Kiến trúc & Triển khai `github.com/kami2k1/zalo-api` (Full Zalo PC Protocol — Idiomatic Go)

## 1. Triết lý Thiết kế (Thuần Go — Không Cosplay OOP/Python)

1. **Không dùng `Context` OOP wrapper, không kế thừa class, không gom `ThreadType` kiểu Python:**
   - Dữ liệu là **plain Go struct** (`event.Message`, `event.GroupMessage`, `zalo.SendTextReq`, `zalo.GroupInviteReq`...).
   - Đăng ký sự kiện qua **`client.Handle.On(fn)`** (type-switch thuần Go không dùng `reflect`) hoặc các hàm tường minh `client.Handle.OnMessage(fn)`, `client.Handle.OnGroupMessage(fn)`, `client.Handle.OnReaction(fn)`... Có bao nhiêu hàm đăng ký thì khi sự kiện tới sẽ gọi bấy nhiêu hàm; mỗi lần đăng ký trả về `unsubscribe func()` để gỡ bất cứ lúc nào.
   - Gọi chức năng tách thẳng theo đúng **22 phân hệ (Service Domains)** thật của Zalo PC (`client.Auth`, `client.Message`, `client.Group`, `client.File`, `client.Friend`, `client.Profile`, `client.Conv`, `client.Board`, `client.Poll`, `client.Label`, `client.Alias`, `client.QuickMsg`, `client.AutoReply`, `client.Catalog`, `client.Sticker`, `client.Cloud`, `client.Transfer`, `client.Translate`, `client.Setting`, `client.Call`, `client.E2EE`, `client.Raw`).
2. **Hạn chế tối đa comment trong thân hàm (`func`):**
   - **Không đặt inline comment giải thích trong thân `func`.**
   - Viết hàm nhỏ, đặt tên hàm/biến rõ nghĩa để code tự mô tả.
   - Hướng dẫn sử dụng và tra cứu tham số đặt tập trung ở `docs/`.
3. **Bao phủ 100% tính năng gốc của Zalo PC (`26.10.20` — ~280+ REST API & 40+ WebSocket Cmd):**
   - Ánh xạ trực tiếp toàn bộ bảng lệnh gốc (module `675T` và bảng socket `cmd 1..3003` trong `study/renderer/compact-app-pc.pretty.js`).
   - Cung cấp thêm `client.Raw` để gọi trực tiếp bất kỳ `(domainType, commandID, path)` hoặc gửi frame WebSocket tuỳ ý nếu Zalo bổ sung lệnh mới.
4. **Thuần Go (`CGO_ENABLED=0`) & Chính xác ID 64-bit:**
   - Kiểu `model.ID` giải mã an toàn chuỗi/số 19 chữ số của Zalo (`uint64`/`int64`) mà không mất độ chính xác như `Number` của JS.

---

## 2. Cơ chế `client.Handle` (Đăng ký & Điều phối Hàm Sự kiện)

Người dùng chỉ cần truyền hàm có chữ ký `func(ctx context.Context, ev <KiểuSựKiện>)`:

```go
unsub := client.Handle.On(func(ctx context.Context, m event.Message) {
	if m.IsSelf {
		return
	}
	_, _ = client.Message.SendText(ctx, zalo.SendTextReq{
		ToUID: m.UIDFrom,
		Text:  "Đã nhận: " + m.Content,
	})
})
defer unsub()
```

### Toàn bộ Sự kiện Realtime Zalo PC Hỗ trợ trong `event/`

| Kiểu Struct trong `event` | Nguồn WebSocket `cmd` | Nội dung sự kiện |
|---|---|---|
| `event.Connected` | `CMD_AUTHEN (1)` | Xác thực socket hoàn tất, sẵn sàng nhận push |
| `event.Disconnected` | WS Close (`1000..3003`) | Đứt mạng, server restart (`1012`), bị đá phiên (`3003`) |
| `event.Message` | `501`, `551` (E2EE), `516..519`, `570` | Tin nhắn cá nhân 1-1 (text, quote, sticker, ảnh, file, voice, contact, link...) |
| `event.GroupMessage` | `521`, `552` (E2EE), `516..519`, `570` | Tin nhắn nhóm (kèm `GroupID`, `Mentions`, `Quote`, `Attachments`...) |
| `event.Undo` | `501` / `521` / `551` / `552` (undo action) | Sự kiện thu hồi tin nhắn 1-1 hoặc nhóm |
| `event.Reaction` | `612` (`CTRL_PUSH_REACT`), `613` (`CLEAR_REACT`), `502`/`522` | Thả cảm xúc hoặc gỡ cảm xúc tin nhắn |
| `event.Typing` | `502` / `522` / `601` (`act: typing`) | Đối phương hoặc thành viên nhóm đang gõ phím / ghi âm |
| `event.Delivered` | `502`, `522`, `553`, `554` | Tin nhắn đã chuyển tới thiết bị người nhận |
| `event.Seen` | `502`, `522`, `553`, `554` | Người nhận / thành viên nhóm đã xem tin nhắn |
| `event.ClearUnread` | `504`, `524` | Đồng bộ xoá trạng thái chưa đọc từ thiết bị khác |
| `event.GroupControl` | `601` / `602` / `521` (sys/ctrl) | Tạo nhóm, đổi tên/ảnh, thêm/kick/rời nhóm, bổ nhiệm phó nhóm, khoá chat, duyệt thành viên, ghim bảng tin |
| `event.PollUpdate` | `601` / `602` (poll ctrl) | Tạo bình chọn mới, có người vote, khoá bình chọn |
| `event.BoardUpdate` | `601` / `602` (board/reminder/todo) | Tạo/sửa/xoá ghi chú, nhắc hẹn (reminder), giao việc (todo) |
| `event.FriendControl` | `601` / `602` (friend ctrl) | Lời mời kết bạn mới, đồng ý kết bạn, huỷ kết bạn, chặn/bỏ chặn |
| `event.CallSignal` | `604` (`CTRL_PULL_VOIP`) / `601` | Tín hiệu cuộc gọi đến, đổ chuông, nhấc máy, từ chối, kết thúc (1-1 & nhóm) |
| `event.CloudUpdate` | `620`, `621`, `623` | Cập nhật ZCloud / My Cloud / trạng thái migrate |
| `event.SyncState` | `590`, `591`, `592`, `630..634` | Yêu cầu đồng bộ tin nhắn đa thiết bị / backup |
| `event.E2EESignal` | `540..564`, `580..582`, `550` | Đổi khoá E2EE, bật/tắt E2EE cuộc trò chuyện, thiết bị phụ không hỗ trợ |
| `event.RawFrame` | Mọi `cmd` | Toàn bộ gói khung nhị phân sau giải mã để debug hoặc mở rộng riêng |

---

## 3. Bản đồ Toàn bộ 22 Phân hệ API Gốc của Zalo PC (`~280+` Endpoints)

Tất cả được tách thành các service rõ ràng gắn trên `*zalo.Client`:

1. **`client.Auth`** (`auth_service.go` — 28 endpoints `/api/login/*`, `/api/register/*`, `/api/update/*`):
   - `LoginQR` (hỗ trợ vẽ QR trên terminal, xuất PNG, callback trạng thái), `LoginSession`, `LoginPassword`, `LoginEnterprise`, `GetServerInfo`, `GetLoginInfo`, `GetCaptcha`, `Logout`, `ListActiveDevices` (`actlistv2`), `HasNewMsg`, `ConfirmSyncMsg`, `CheckHasPassword`, `UpdatePassword`, `Update2FA`, `CompleteRemoveData`, cùng bộ hàm đăng ký/xác thực mã kích hoạt (`VerifyPhone`, `GetActiveCodeSMS`/`Voice`/`Zalo`, `ValidateActiveCode`, `SignUpWithPassword`).
2. **`client.Message`** (`message_service.go` — 25 endpoints 1-1 `/api/message/*`, `/api/react/*`):
   - `SendText`, `Quote`, `SendLink`, `ParseLink`, `RenewLink`, `ScanURL`, `SendSticker`, `SendGIF`, `SendContact`, `Forward`, `MultiForward`, `Undo`, `MultiUndo`, `Delete`, `DeleteConversation`, `Typing`, `MarkDelivered`, `MarkDeliveredV2`, `MarkSeen`, `MarkSeenV2`, `GetStatus`, `FetchImportant`, `React`, `ReactDelivered`, `ReactSeen`, `GetLastSeenReact`, `KeepAlive`.
3. **`client.Group`** (`group_service.go` — 56 endpoints `/api/group/*`):
   - **Nhắn tin nhóm:** `SendText`, `Quote`, `Mention`, `SendLink`, `SendSticker`, `SendGIF`, `SendContact`, `Forward`, `MultiForward`, `Undo`, `MultiUndo`, `DeleteMsg`, `DeleteConversation`, `Typing`, `MarkDelivered`, `MarkDeliveredV2`, `MarkSeen`, `MarkSeenV2`, `React`, `ReactDelivered`, `ReactSeen`, `GetStatus`, `GetHistory`.
   - **Quản trị & Thành viên:** `Create`, `CreateV2`, `ListV3`, `ListV4`, `ListE2EE`, `GetInfo`, `GetMultiInfo`, `GetMultiInfoV2`, `GetUserContexts`, `UpdateInfo`, `UpdateAvatar`, `UpdateSetting`, `Invite`, `InviteV2`, `MultiInvite`, `Kick`, `MultiKick`, `Leave`, `Disperse`, `ChangeOwner`, `AddAdmins`, `RemoveAdmins`, `ListBlockedMembers`, `AddBlockedMembers`, `RemoveBlockedMembers`, `ListPendingMembers`, `ReviewPendingMembers`, `Analyse`.
   - **Link nhóm, Hộp thư mời & Cộng đồng:** `GetLinkDetail`, `ResetLink`, `DisableLink`, `GetInfoByLink`, `JoinByLink`, `ListInviteBox`, `DeleteInviteBox`, `JoinInviteBox`, `GetInviteBoxInfo`, `UpgradeCommunity`, `GetCommunityQuota`, `GetCommunityMemberQuota`, `RemoveTopic`.
4. **`client.File`** (`file_service.go` — 32 endpoints upload/media `/api/*/upload/*`, `/api/mediastore/*`, `/api/media/oneone/*`):
   - **Ảnh:** `UploadPhoto`, `UploadPhotoZCloud`, `UploadPhotoOriginal`, `SendPhotoOriginal`, `SendPhoto`, `SendPhotoURL`, `UploadThumb` (cho cả 1-1 và nhóm).
   - **File & Thư mục (Async Chunk & Multipart):** `UploadAsyncChunk`, `SendAsyncFile`, `SendFile`, `ShareFile`, `GetMediaUploadURL` (WS `800`).
   - **Video & Voice:** `UploadVideo`, `UploadVideoThumb`, `SendVideo`, `UploadVoice`, `SendVoice`.
   - **Kho lưu trữ Media & Cloud của tôi:** `ListMediaStore`, `PreviewMediaStore`, `RemoveMediaStore`, `ListOneOneMedia`, `PreviewOneOneMedia`, `RemoveOneOneMedia`.
5. **`client.Friend`** (`friend_service.go` — 29 endpoints `/api/friend/*`, `/api/lan/*`):
   - `GetProfile`, `MultiGetProfiles`, `MultiGetContexts`, `SearchByUsername` (tìm theo SĐT / username), `SendRequest`, `Accept`, `Reject`, `UndoRequest`, `GetRequestStatus`, `ListSentRequests`, `Remove`, `UpdateCloseFriend`, `GetRelatedGroups`, `ListRecommendsV2`, `RemoveRecommend`, `RemoveRecommendV2`, `ReadRequests`, `ReadContactTab`, `GetLastReadContactTab`, `Block`, `Unblock`, `ListBlockedV2`, `BlockFeed`, `MultiGetQR`, cùng nhóm LAN (`GetLANStatus`, `ListLANFriends`, `SubmitLAN`, `LeaveLAN`, `SameMACs`).
6. **`client.Profile`** (`profile_service.go` — 36 endpoints `/api/social/*`, `/api/profile/*`, `/api/gid/*`, `/api/report/*`):
   - `GetMe`, `Update`, `UploadAvatar`, `GetAvatar`, `GetAvatarURL`, `ListAvatars`, `DeleteAvatars`, `ReuseAvatar`, `SetStatus`, `SetMode`, `UpdateLanguage`, `Ping`, `Deactive`, `GetLastOnline`, `GetOnlineFriends`, `GetFriends`, `VerifyFriend`, `GetCloseFriends`, `GetProfilesV2`, `GetMiniProfiles`, `GetGroupMembers`, `GetPhonebook`, `GetPhonebookV2`, `SetMute`, `GetMute`, `GetRank`, `ChangeFgToBg`, `GetVerificationStatus`, `PushEkycOA`, `BlockOA`, `UnblockOA`, `ConvertOAID`, `GetBizAccount`, `RegisterBizTrial`, `OffBizRemind`, `GetEnterpriseProfiles`, `EncryptGID`, `DecryptGID`, `ReportAbuse`, `GetEmojiStatusFriends`, `GetEmojiStatusConfig`.
7. **`client.Conv`** (`conv_service.go` — 20 endpoints `/api/conv/*`, `/api/pinconvers/*`, `/api/hiddenconvers/*`, `/api/archivedchat/*`, `/api/preloadconvers/*`):
   - `GetLastMsgs`, `GetLastSeen`, `GetUnreadMarks`, `AddUnreadMark`, `RemoveUnreadMark`, `ListPinned`, `UpdatePinned`, `UpdatePinnedV2`, `ListSuggested`, `ListHidden`, `AddRemoveHidden`, `UpdateHiddenPIN`, `ResetHidden`, `GetAutoDelete`, `UpdateAutoDelete`, `GetBlockSharing`, `UpdateBlockSharing`, `ListArchived`, `UpdateArchived`, `GetGroupOfflineCM`.
8. **`client.Board`** (`board_service.go` — 35 endpoints Ghi chú, Ghim, Nhắc hẹn Reminder, Giao việc Todo `/api/board/*`, `/api/friendboard/*`):
   - **Bảng tin nhóm & 1-1:** `List`, `ListPins`, `UpdatePinOrder`, `Pin`, `PinV2`, `Unpin`, `UnpinV2`, `MultiUnpin`, `CreateTopic`, `CreateTopicV2`, `UpdateTopic`, `UpdateTopicV2`, `RemoveTopic`, `CreateOneOne`, `UpdateOneOne`, `RemoveOneOne`, `ListOneOne`.
   - **Nhắc hẹn (Reminder):** `ListReminders`, `GetReminder`, `UpdateEventResponse`, `ListEventResponses`.
   - **Giao việc (Todo) & FriendBoard:** `CreateTodo`, `UpdateTodo`, `DeleteTodo`, `ListTodos`, `GetTodo`, `UpdateTodoStatus`, `DingTodo`, `AckDingTodo`, `VerifyTodo`, `CreateFriendBoard`, `ListFriendBoard`, `ReorderFriendBoard`, `MultiUnpinFriendBoard`.
9. **`client.Poll`** (`poll_service.go` — 6 endpoints `/api/poll/*`):
   - `Create`, `GetDetail`, `AddOption`, `Vote`, `Share`, `End`.
10. **`client.Label`** (`label_service.go` — 6 endpoints `/api/convlabel/*`):
    - `Get`, `Assign`, `Create`, `Update`, `Delete`, `Reorder`.
11. **`client.Alias`** (`alias_service.go` — 4 endpoints `/api/alias/*`):
    - `List`, `ListV2`, `Update`, `Remove`.
12. **`client.QuickMsg`** (`quickmsg_service.go` — 4 endpoints `/api/quickmessage/*`):
    - `List`, `Create`, `Update`, `Delete`.
13. **`client.AutoReply`** (`autoreply_service.go` — 4 endpoints `/api/autoreply/*`):
    - `List`, `Create`, `Update`, `Delete`.
14. **`client.Catalog`** (`catalog_service.go` — 12 endpoints `/api/prodcatalog/*`, `/api/product/*`):
    - `ListCatalogs`, `CreateCatalog`, `UpdateCatalog`, `DeleteCatalog`, `RegisterCatalog`, `ListProducts`, `ViewProduct`, `CreateProduct`, `UpdateProduct`, `DeleteProduct`, `MultiDeleteProducts`, `UploadProductPhoto`.
15. **`client.Sticker`** (`sticker_service.go` — 24 endpoints `/api/message/sticker/*`, `giphy/*`, `guggy/*`, `effect/*`):
    - `ListCategories`, `ListCategoriesV2`, `GetCategoryDetail`, `GetDetail`, `GetCategoryStickerDetail`, `Search`, `ListRecommended`, `SuggestKeywords`, `SuggestStickers`, `GetSuggestion`, `ListAIStickers`, `ListPersonalized`, `UpdatePersonalized`, `ListEffects`, `GetEffect`, `TenorMapping`, `GuggyDefault`, `GuggySearch`, `GiphyCategories`, `GiphyGIFs`, `GiphyTrending`, `GiphySearch`, `GiphyDicts`, `GiphyGIFsByDict`.
16. **`client.Cloud`** (`cloud_service.go` — 13 endpoints `/api/cm/*`, `/api/message/*mobile*`, `/api/transfer-sync-v2/*`, `/api/backuppc2mb/*`):
    - `GetRecentV2`, `GetOldV2`, `RangeGetV2`, `GetPath`, `MultiGet`, `DownloadPC`, `PullMobileMsg`, `CancelPullMobileMsg`, `DeleteMobileSnapshot`, `GetBackupMsgInfo`, `GetCrossDB`, `RequestTransferSyncV2`, `UploadBackupPC2Mobile`, `SyncMediaAction`.
17. **`client.Transfer`** (`transfer_service.go` — 6 endpoints thẻ chuyển khoản/ngân hàng `/api/transfer/*`):
    - `GetCard`, `Create`, `Update`, `Delete`, `GetConfig`, `List`.
18. **`client.Translate`** (`translate_service.go` — 5 endpoints dịch tin nhắn AI `/api/aifeatures/translate/v1/*`):
    - `GetSetting`, `UpdateSetting`, `Manual`, `Auto`, `Suggest`.
19. **`client.Setting`** (`setting_service.go` — 7 endpoints `/api/setting/*`, `/api/recentsearch/*`, `/api/feedback`, `/api/banner/*`):
    - `GetMe`, `Update`, `Rating`, `SendFeedback`, `ListRecentSearch`, `UpdateRecentSearch`, `GetBannerInfo`.
20. **`client.Call`** (`call_service.go` — 29 endpoints signaling thoại/video `/api/voicecall/*`):
    - 1-1: `GetConfig`, `RequestCall`, `Request`, `RingRing`, `Answer`, `AnswerAck`, `Cancel`, `EndCall`, `HoldReq`, `HoldResp`, `UnholdReq`, `UnholdResp`, `RequestAudioToVideo`, `RequestShareScreen`, `LogEndCall`.
    - Nhóm: `GroupRequestCall`, `GroupRequest`, `GroupAddUser`, `GroupAnswer`, `GroupCancel`, `GroupEndCall`, `GroupRingRing`, `GroupJoin`, `GroupShareScreen`, `GroupState`, `GroupFinish`, `GroupNotify`, `GroupPing`, `GroupBroadcast`.
21. **`client.E2EE`** (`e2ee_service.go` — 31 REST endpoints `/api/e2ee/pc/*` + Signal WS `540..582`):
    - Đầy đủ gửi/nhận/thu hồi/xoá/seen/delivered E2EE cho cả 1-1 (`16000..16201`) và Nhóm (`16100..16204`) + quản lý Signal PreKey Bundle qua WebSocket (`540..582`).
22. **`client.Raw`** (`raw_service.go` — Cổng gọi cấp thấp vạn năng):
    - `Get`, `Post`, `PostMultipart`, `SendWS` — gọi bất kỳ endpoint hoặc gói tin socket nào bằng tham số thô.

---

## 4. Cấu trúc Thư mục Dự kiến (`e:\zalo-port\zalo-api`)

```text
zalo-api/
├── go.mod                        # module github.com/kami2k1/zalo-api
├── PLAN.md
├── README.md
├── docs/
│   ├── BOT_GUIDE.md              # Hướng dẫn khởi tạo, đăng ký hàm Handle.On & triển khai bot thực tế
│   └── API_REFERENCE.md          # Danh mục tra cứu toàn bộ 22 Service & 19 Event Struct
├── client.go                     # zalo.Client (chứa Handle + 22 services), NewClient, Listen, Close
├── config.go                     # zalo.Config, LoginQROptions, SessionSnapshot
├── handle.go                     # zalo.Dispatcher (Handle.On, Handle.OnMessage, worker pool, unsubscribe)
├── errors.go                     # zalo.APIError & các hằng lỗi chuẩn
├── event/
│   ├── message.go                # Message, GroupMessage, Undo, Reaction, Typing, Delivered, Seen, ClearUnread
│   ├── control.go                # GroupControl, PollUpdate, BoardUpdate, FriendControl, CallSignal
│   └── system.go                 # Connected, Disconnected, CloudUpdate, SyncState, E2EESignal, RawFrame
├── model/
│   ├── id.go                     # model.ID (64-bit string/number lossless)
│   ├── message.go                # QuoteRef, Mention, StyleSpan, Attachment, SendResult
│   ├── group.go                  # GroupInfo, GroupSetting, PendingMember, InviteLink
│   ├── user.go                   # UserProfile, AccountInfo, FriendReq, OnlineStatus
│   ├── board.go                  # Topic, Reminder, Todo, Poll, Label, Alias, QuickMsg, AutoReply
│   └── catalog.go                # Catalog, Product, TransferCard
├── service_auth.go               # client.Auth
├── service_message.go            # client.Message
├── service_group.go              # client.Group
├── service_file.go               # client.File
├── service_friend.go             # client.Friend
├── service_profile.go            # client.Profile
├── service_conv.go               # client.Conv
├── service_board.go              # client.Board
├── service_poll.go               # client.Poll
├── service_org.go                # client.Label, client.Alias, client.QuickMsg, client.AutoReply
├── service_catalog.go            # client.Catalog, client.Transfer
├── service_sticker.go            # client.Sticker
├── service_cloud.go              # client.Cloud, client.Translate, client.Setting
├── service_call.go               # client.Call
├── service_e2ee.go               # client.E2EE
├── service_raw.go                # client.Raw
├── internal/
│   ├── crypto/                   # paramcipher.go, sessioncipher.go, wscipher.go (16B GCM), pkcs7.go
│   ├── httpclient/               # jar.go, client.go (retry + fallback 19000 + multipart)
│   ├── endpoints/                # registry.go (map toàn bộ commandId + domainType từ 675T)
│   ├── qr/                       # terminal.go (Unicode half-block), png.go
│   ├── ws/                       # frame.go, conn.go, pipeline.go (501/521/533->570/557/558/601..634)
│   └── signal/                   # X3DH + Double Ratchet cho client.E2EE
└── cmd/
    ├── zalo-cli/main.go          # CLI login QR, nghe event live, gọi thử mọi service
    └── examples/
        ├── simple-bot/main.go
        └── full-group-bot/main.go
```

---

## 5. Lộ trình Triển khai (5 Phases)

- **Phase 1 — Nền tảng Mật mã, HTTP, Endpoint Registry & `client.Auth.LoginQR`:**
  Hoàn thành `model.ID`, `internal/crypto` (`ParamCipher`, `SessionCipher`, `WSCipher` 16-byte GCM), `internal/httpclient`, bảng `internal/endpoints` (đầy đủ `commandId` từ `675T`), `client.Auth` (`LoginQR` vẽ terminal + lưu `session.json`, `LoginPassword`, `Logout`, `ListActiveDevices`...) và `client.Raw`.
- **Phase 2 — WebSocket Engine, Queue ACK & Bộ Điều phối `client.Handle`:**
  Hoàn thành `internal/ws` (`AUTHEN`, `PING`, `HAS_MSG 533 → GET_MSG 570`, `DELETE_QUEUE_ACK 557/558`, offline pull `516..519`, control `601..634`), toàn bộ struct trong `event/` và `client.Handle.On(...)` / `client.Handle.On<Event>(...)` chạy trên goroutine worker pool có kiểm soát.
- **Phase 3 — Nhóm Chức năng Cốt lõi (`Message`, `Group`, `File`, `Friend`, `Profile`, `Conv`):**
  Triển khai đầy đủ 100% phương thức của 6 phân hệ lớn nhất: nhắn tin 1-1, toàn bộ 56 endpoint quản trị & chat nhóm, upload ảnh/video/voice/async-chunk-file, kết bạn/chặn/LAN, hồ sơ cá nhân/OA và quản lý hội thoại (ghim, ẩn, tự xoá, lưu trữ).
- **Phase 4 — Nhóm Tiện ích & Kinh doanh (`Board`, `Poll`, `Label`, `Alias`, `QuickMsg`, `AutoReply`, `Catalog`, `Sticker`, `Transfer`, `Translate`, `Cloud`, `Setting`, `Call`):**
  Triển khai trọn vẹn 15 phân hệ còn lại của Zalo PC (ghi chú, nhắc hẹn, giao việc Todo, bình chọn, thẻ phân loại, tên gợi nhớ, tin nhắn nhanh, trả lời tự động, danh mục sản phẩm, sticker/Giphy/AI, thẻ chuyển khoản, dịch AI, ZCloud, signaling cuộc gọi).
- **Phase 5 — `client.E2EE` (`libsignal`), CLI Hoàn chỉnh & Kiểm thử Tích hợp:**
  Hoàn thiện 31 endpoint E2EE + WS Signal `540..582`, bộ công cụ `cmd/zalo-cli` và các bot mẫu trong `cmd/examples/`.
