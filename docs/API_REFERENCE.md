# Tài liệu tham chiếu API — `github.com/kami2k1/zalo-api`

Toàn bộ phương thức trên `*zalo.Client` được chia thành **22 Service** rõ ràng theo từng miền chức năng của Zalo PC (`26.10.20`, `type=24`, `zpw_ver=694`, `zpw_type=30`), kèm theo bộ điều phối sự kiện thời gian thực `client.Handle`.

---

## Tổng quan 22 Service trên `*zalo.Client`

| Service | Trường trên `Client` | Mô tả |
|---|---|---|
| **Auth** | `client.Auth` | Đăng nhập QR, khôi phục phiên, mật khẩu, 2FA, OTP, quản lý thiết bị, đăng xuất |
| **Message** | `client.Message` | Nhắn tin 1:1, trích dẫn, thẻ link, sticker, GIF, danh thiếp, thu hồi, cảm xúc, đã xem |
| **File** | `client.File` | Upload & gửi ảnh HD/gốc/ZCloud, file lớn chia chunk, video, voice, kho media |
| **Group** | `client.Group` | Nhắn tin nhóm, `@mention`, tạo nhóm, mời/đuổi, phân quyền phó nhóm, duyệt thành viên, link nhóm, cộng đồng |
| **Friend** | `client.Friend` | Tìm kiếm SĐT/username, gửi/chấp nhận/từ chối kết bạn, chặn, gợi ý, bạn bè LAN |
| **Profile** | `client.Profile` | Hồ sơ cá nhân, đổi avatar, trạng thái online, danh bạ bạn bè, tắt thông báo (mute), OA, tài khoản Biz |
| **Conv** | `client.Conv` | Ghim hội thoại, đánh dấu chưa đọc, ẩn trò chuyện bằng mã PIN, tin nhắn tự xóa, lưu trữ |
| **Board** | `client.Board` | Bảng tin nhóm, ghim thông báo, ghi chú, nhắc hẹn (Reminder), giao việc (Todo), bảng tin bạn bè |
| **Poll** | `client.Poll` | Tạo bình chọn nhóm, xem chi tiết, thêm phương án, bỏ phiếu, chia sẻ, khóa bình chọn |
| **Label** | `client.Label` | Nhãn phân loại hội thoại |
| **Alias** | `client.Alias` | Đặt tên gợi nhớ (biệt danh) cho bạn bè |
| **QuickMsg** | `client.QuickMsg` | Quản lý tin nhắn nhanh theo phím tắt (`/keyword`) |
| **AutoReply** | `client.AutoReply` | Quản lý tin nhắn tự động trả lời theo khung giờ (Zalo Biz) |
| **Catalog** | `client.Catalog` | Quản lý danh mục & sản phẩm bán hàng |
| **Transfer** | `client.Transfer` | Gửi thẻ tài khoản ngân hàng & quản lý danh sách tài khoản nhận tiền |
| **Sticker** | `client.Sticker` | Kho sticker, tìm kiếm sticker, gợi ý theo từ khóa, AI sticker, Giphy / Tenor / Guggy GIF |
| **Cloud** | `client.Cloud` | My Cloud, đồng bộ lịch sử tin nhắn PC ↔ Mobile, sao lưu đám mây |
| **Translate** | `client.Translate` | Dịch tin nhắn tự động/thủ công & chuyển giọng nói thành văn bản (Voice-to-Text) |
| **Call** | `client.Call` | Tín hiệu cuộc gọi thoại/video 1:1 và gọi nhóm |
| **E2EE** | `client.E2EE` | Quản lý khóa mã hóa đầu cuối (PreKey, SenderKey, ChainInfo) và gửi tin E2EE |
| **Setting** | `client.Setting` | Cài đặt tài khoản, lịch sử tìm kiếm gần đây, gửi phản hồi/đánh giá |
| **Raw** | `client.Raw` | Gọi trực tiếp bất kỳ endpoint HTTP được mã hóa phiên hoặc gửi frame WebSocket tùy chỉnh |

---

## 1. `client.Handle` (`*zalo.Dispatcher`)

```go
func (d *Dispatcher) On(handler any) (unsubscribe func())
func (d *Dispatcher) OnMessage(fn func(context.Context, event.Message)) func()
func (d *Dispatcher) OnGroupMessage(fn func(context.Context, event.GroupMessage)) func()
func (d *Dispatcher) OnReaction(fn func(context.Context, event.Reaction)) func()
func (d *Dispatcher) OnUndo(fn func(context.Context, event.Undo)) func()
func (d *Dispatcher) OnTyping(fn func(context.Context, event.Typing)) func()
func (d *Dispatcher) OnSeen(fn func(context.Context, event.Seen)) func()
func (d *Dispatcher) OnDelivered(fn func(context.Context, event.Delivered)) func()
func (d *Dispatcher) OnGroupControl(fn func(context.Context, event.GroupControl)) func()
func (d *Dispatcher) OnFriendControl(fn func(context.Context, event.FriendControl)) func()
func (d *Dispatcher) OnBoardUpdate(fn func(context.Context, event.BoardUpdate)) func()
func (d *Dispatcher) OnPollUpdate(fn func(context.Context, event.PollUpdate)) func()
func (d *Dispatcher) OnCallSignal(fn func(context.Context, event.CallSignal)) func()
func (d *Dispatcher) OnCloudUpdate(fn func(context.Context, event.CloudUpdate)) func()
func (d *Dispatcher) OnE2EESignal(fn func(context.Context, event.E2EESignal)) func()
func (d *Dispatcher) OnConnected(fn func(context.Context, event.Connected)) func()
func (d *Dispatcher) OnDisconnected(fn func(context.Context, event.Disconnected)) func()
func (d *Dispatcher) OnRawFrame(fn func(context.Context, event.RawFrame)) func()
func (d *Dispatcher) OnError(fn func(context.Context, error)) func()
```

---

## 2. `client.Auth` (`*zalo.AuthService` — 23 phương thức)

- `LoginQR(ctx context.Context, opts LoginQROptions) error`
- `LoginSession(ctx context.Context, snapshot SessionSnapshot) error`
- `GetServerInfo(ctx context.Context) (json.RawMessage, error)`
- `GetLoginInfo(ctx context.Context) (json.RawMessage, error)`
- `GetCaptcha(ctx context.Context, retry int) (string, error)`
- `LoginPassword(ctx context.Context, req PasswordLoginReq) error`
- `LoginEnterprise(ctx context.Context, req EnterpriseLoginReq) (json.RawMessage, error)`
- `Logout(ctx context.Context) error`
- `LogoutV1(ctx context.Context) error`
- `ListActiveDevices(ctx context.Context) ([]model.ActiveDevice, error)`
- `RequestLoginPopupV2(ctx context.Context) (json.RawMessage, error)`
- `HasNewMsg(ctx context.Context, lastMsgID string) (json.RawMessage, error)`
- `ConfirmSyncMsg(ctx context.Context, payload map[string]any) (json.RawMessage, error)`
- `CheckHasPassword(ctx context.Context) (bool, error)`
- `UpdatePassword(ctx context.Context, oldPass string, newPass string) (json.RawMessage, error)`
- `Update2FA(ctx context.Context, payload map[string]any) (json.RawMessage, error)`
- `CompleteRemoveData(ctx context.Context, payload map[string]any) (json.RawMessage, error)`
- `VerifyPhone(ctx context.Context, phone string, captcha string) (json.RawMessage, error)`
- `GetActiveCodeSMS(ctx context.Context, phone string, token string) (json.RawMessage, error)`
- `GetActiveCodeVoice(ctx context.Context, phone string, token string) (json.RawMessage, error)`
- `GetActiveCodeZalo(ctx context.Context, phone string, token string) (json.RawMessage, error)`
- `ValidateActiveCode(ctx context.Context, phone string, code string, token string) (json.RawMessage, error)`
- `SignUpWithPassword(ctx context.Context, req SignUpPasswordReq) (json.RawMessage, error)`

---

## 3. `client.Message` (`*zalo.MessageService` — 27 phương thức)

- `SendText(ctx context.Context, req SendTextReq) (*model.SendResult, error)`
- `Quote(ctx context.Context, req SendQuoteReq) (*model.SendResult, error)`
- `SendLink(ctx context.Context, req SendLinkReq) (*model.SendResult, error)`
- `ParseLink(ctx context.Context, rawURL string) (*model.LinkCard, error)`
- `RenewLink(ctx context.Context, rawURL string) (*model.LinkCard, error)`
- `ScanURL(ctx context.Context, rawURL string) (*model.URLSafety, error)`
- `SendSticker(ctx context.Context, req SendStickerReq) (*model.SendResult, error)`
- `SendGIF(ctx context.Context, req SendGIFReq) (*model.SendResult, error)`
- `SendContact(ctx context.Context, req SendContactReq) (*model.SendResult, error)`
- `Forward(ctx context.Context, req ForwardReq) (json.RawMessage, error)`
- `MultiForward(ctx context.Context, req MultiForwardReq) (json.RawMessage, error)`
- `Undo(ctx context.Context, req UndoReq) (json.RawMessage, error)`
- `MultiUndo(ctx context.Context, req MultiUndoReq) (json.RawMessage, error)`
- `Delete(ctx context.Context, req DeleteMsgReq) (json.RawMessage, error)`
- `DeleteConversation(ctx context.Context, toUID model.ID, lastMsgID string, onlyMe int) (json.RawMessage, error)`
- `MarkDelivered(ctx context.Context, req ReceiptReq) (json.RawMessage, error)`
- `MarkDeliveredV2(ctx context.Context, req ReceiptReq) (json.RawMessage, error)`
- `MarkSeen(ctx context.Context, req ReceiptReq) (json.RawMessage, error)`
- `MarkSeenV2(ctx context.Context, req ReceiptReq) (json.RawMessage, error)`
- `Typing(ctx context.Context, toUID model.ID) error`
- `GetStatus(ctx context.Context, toUID model.ID, msgID model.ID, cliMsgID string) (*model.MsgStatus, error)`
- `FetchImportant(ctx context.Context, page int, count int) (json.RawMessage, error)`
- `React(ctx context.Context, req ReactReq) (json.RawMessage, error)`
- `ReactDelivered(ctx context.Context, req ReactReceiptReq) (json.RawMessage, error)`
- `ReactSeen(ctx context.Context, req ReactReceiptReq) (json.RawMessage, error)`
- `GetLastSeenReact(ctx context.Context, req LastSeenReactReq) (json.RawMessage, error)`
- `KeepAlive(ctx context.Context) error`

---

## 4. `client.File` (`*zalo.FileService` — 21 phương thức)

- `UploadPhoto(ctx context.Context, req UploadChunkReq) (*model.UploadedPhoto, error)`
- `UploadPhotoZCloud(ctx context.Context, req UploadChunkReq) (*model.UploadedPhoto, error)`
- `UploadPhotoOriginal(ctx context.Context, req UploadChunkReq) (*model.UploadedPhoto, error)`
- `SendPhotoOriginal(ctx context.Context, req SendPhotoReq) (*model.SendResult, error)`
- `SendPhoto(ctx context.Context, req SendPhotoReq) (*model.SendResult, error)`
- `SendPhotoURL(ctx context.Context, req SendPhotoURLReq) (*model.SendResult, error)`
- `UploadThumb(ctx context.Context, fileName string, content []byte, clientID string) (json.RawMessage, error)`
- `UploadAsyncChunk(ctx context.Context, req UploadChunkReq) (json.RawMessage, error)`
- `SendAsyncFile(ctx context.Context, req SendFileReq) (*model.SendResult, error)`
- `SendFile(ctx context.Context, req SendFileReq) (*model.SendResult, error)`
- `ShareFile(ctx context.Context, req SendFileReq) (*model.SendResult, error)`
- `UploadVideo(ctx context.Context, req UploadChunkReq) (json.RawMessage, error)`
- `UploadVideoThumb(ctx context.Context, targetID model.ID, isGroup bool, fileName string, content []byte, clientID string) (json.RawMessage, error)`
- `UploadVoice(ctx context.Context, req UploadChunkReq) (json.RawMessage, error)`
- `SendVoice(ctx context.Context, req SendVoiceReq) (*model.SendResult, error)`
- `ListMediaStore(ctx context.Context, req MediaStoreListReq) (json.RawMessage, error)`
- `PreviewMediaStore(ctx context.Context, req MediaStoreListReq) (json.RawMessage, error)`
- `RemoveMediaStore(ctx context.Context, req MediaStoreRemoveReq) (json.RawMessage, error)`
- `ListOneOneMedia(ctx context.Context, req MediaStoreListReq) (json.RawMessage, error)`
- `PreviewOneOneMedia(ctx context.Context, req MediaStoreListReq) (json.RawMessage, error)`
- `RemoveOneOneMedia(ctx context.Context, req MediaStoreRemoveReq) (json.RawMessage, error)`

---

## 5. `client.Group` (`*zalo.GroupService` — 62 phương thức)

- **Nhắn tin & tương tác nhóm**: `SendText`, `Quote`, `Mention`, `SendLink`, `SendSticker`, `SendGIF`, `SendContact`, `Forward`, `MultiForward`, `Undo`, `MultiUndo`, `DeleteMsg`, `DeleteConversation`, `MarkDelivered`, `MarkDeliveredV2`, `MarkSeen`, `MarkSeenV2`, `Typing`, `React`, `ReactDelivered`, `ReactSeen`, `GetStatus`, `GetHistory`.
- **Danh sách & thông tin nhóm**: `ListV3`, `ListV4`, `ListE2EE`, `GetInfo`, `GetMultiInfo`, `GetMultiInfoV2`, `GetUserContexts`.
- **Quản trị nhóm & thành viên**: `Create`, `UpdateInfo`, `UpdateSetting`, `UpdateAvatar`, `Invite`, `MultiInvite`, `Kick`, `MultiKick`, `Leave`, `Disperse`, `ChangeOwner`, `AddAdmins`, `RemoveAdmins`, `ListBlockedMembers`, `AddBlockedMembers`, `RemoveBlockedMembers`, `ListPendingMembers`, `ReviewPendingMembers`, `Analyse`.
- **Link nhóm, Hộp lời mời & Cộng đồng**: `GetLinkDetail`, `ResetLink`, `DisableLink`, `GetInfoByLink`, `JoinByLink`, `ListInviteBox`, `DeleteInviteBox`, `JoinInviteBox`, `GetInviteBoxInfo`, `UpgradeCommunity`, `GetCommunityQuota`, `GetCommunityMemberQuota`, `RemoveTopic`.

---

## 6. `client.Friend` (`*zalo.FriendService` — 29 phương thức)

- `GetProfile`, `MultiGetProfiles`, `MultiGetContexts`, `SearchByUsername`, `SendRequest`, `Accept`, `Reject`, `UndoRequest`, `GetRequestStatus`, `ListSentRequests`, `Remove`, `UpdateCloseFriend`, `GetRelatedGroups`, `ListRecommendsV2`, `RemoveRecommend`, `RemoveRecommendV2`, `ReadRequests`, `ReadContactTab`, `GetLastReadContactTab`, `Block`, `Unblock`, `ListBlockedV2`, `BlockFeed`, `MultiGetQR`, `GetLANStatus`, `ListLANFriends`, `SubmitLAN`, `LeaveLAN`, `SameMACs`.

---

## 7. `client.Profile` (`*zalo.ProfileService` — 42 phương thức)

- `GetMe`, `Update`, `UploadAvatar`, `GetAvatar`, `GetAvatarURL`, `ListAvatars`, `DeleteAvatars`, `ReuseAvatar`, `SetStatus`, `SetMode`, `GetExtra`, `UpdateLanguage`, `Ping`, `Deactive`, `GetLastOnline`, `GetOnlineFriends`, `GetFriends`, `VerifyFriend`, `GetCloseFriends`, `GetProfilesV2`, `GetMiniProfiles`, `GetGroupMembers`, `GetPhonebook`, `GetPhonebookV2`, `SetMute`, `GetMute`, `GetRank`, `ChangeFgToBg`, `GetVerificationStatus`, `PushEkycOA`, `BlockOA`, `UnblockOA`, `ConvertOAID`, `GetBizAccount`, `RegisterBizTrial`, `RegisterBizTrialV2`, `OffBizRemind`, `GetEnterpriseProfiles`, `EncryptGID`, `DecryptGID`, `ReportAbuse`, `ReportAbuseV2`.

---

## 8. `client.Conv` (`*zalo.ConvService` — 18 phương thức)

- `GetLastMsgs`, `GetLastSeen`, `GetUnreadMarks`, `AddUnreadMark`, `RemoveUnreadMark`, `ListPinned`, `UpdatePinned`, `UpdatePinnedV2`, `ListSuggested`, `ListHidden`, `AddRemoveHidden`, `UpdateHiddenPIN`, `ResetHidden`, `GetAutoDelete`, `UpdateAutoDelete`, `ListArchived`, `UpdateArchived`, `GetGroupOfflineCM`.

---

## 9. `client.Board` (`*zalo.BoardService` — 34 phương thức) & `client.Poll` (`*zalo.PollService` — 6 phương thức)

- **Board**: `List`, `ListPins`, `UpdatePinOrder`, `Pin`, `PinV2`, `Unpin`, `UnpinV2`, `MultiUnpin`, `CreateTopic`, `CreateTopicV2`, `UpdateTopic`, `UpdateTopicV2`, `RemoveTopic`, `CreateOneOne`, `UpdateOneOne`, `RemoveOneOne`, `ListOneOne`, `ListReminders`, `GetReminder`, `UpdateEventResponse`, `ListEventResponses`, `CreateTodo`, `UpdateTodo`, `DeleteTodo`, `ListTodos`, `GetTodo`, `UpdateTodoStatus`, `DingTodo`, `AckDingTodo`, `VerifyTodo`, `CreateFriendBoard`, `ListFriendBoard`, `ReorderFriendBoard`, `MultiUnpinFriendBoard`.
- **Poll**: `Create`, `GetDetail`, `AddOption`, `Vote`, `Share`, `End`.

---

## 10. `client.Label`, `client.Alias`, `client.QuickMsg`, `client.AutoReply` (14 phương thức)

- **Label**: `Get`, `Update`.
- **Alias**: `List`, `ListV2`, `Update`, `Remove`.
- **QuickMsg**: `List`, `Create`, `Update`, `Delete`.
- **AutoReply**: `List`, `Create`, `Update`, `Delete`.

---

## 11. `client.Catalog` (12 phương thức) & `client.Transfer` (6 phương thức)

- **Catalog**: `ListCatalogs`, `CreateCatalog`, `UpdateCatalog`, `DeleteCatalog`, `RegisterCatalog`, `ListProducts`, `ViewProduct`, `CreateProduct`, `UpdateProduct`, `DeleteProduct`, `MultiDeleteProducts`, `UploadProductPhoto`.
- **Transfer**: `SendCard`, `CreateAccount`, `UpdateAccount`, `DeleteAccount`, `GetConfig`, `ListAccounts`.

---

## 12. `client.Sticker` (24 phương thức)

- `ListCategories`, `ListCategoriesV2`, `GetCategoryDetail`, `GetDetail`, `GetCategoryStickerDetail`, `Search`, `ListRecommended`, `SuggestKeywords`, `SuggestStickers`, `GetSuggestion`, `ListAIStickers`, `ListPersonalized`, `UpdatePersonalized`, `ListEffects`, `GetEffect`, `TenorMapping`, `GuggyDefault`, `GuggySearch`, `GiphyCategories`, `GiphyGIFs`, `GiphyTrending`, `GiphySearch`, `GiphyDicts`, `GiphyGIFsByDict`.

---

## 13. `client.Cloud` (14 phương thức), `client.Translate` (6 phương thức), `client.Setting` (7 phương thức)

- **Cloud**: `GetRecentV2`, `GetOldV2`, `RangeGetV2`, `GetPath`, `MultiGet`, `DownloadPC`, `PullMobileMsg`, `CancelPullMobileMsg`, `DeleteMobileSnapshot`, `GetBackupMsgInfo`, `GetCrossDB`, `RequestTransferSyncV2`, `UploadBackupPC2Mobile`, `SyncMediaAction`.
- **Translate**: `GetSetting`, `UpdateSetting`, `Manual`, `Auto`, `Suggest`, `VoiceToText`.
- **Setting**: `GetMe`, `Update`, `Rating`, `SendFeedback`, `ListRecentSearch`, `UpdateRecentSearch`, `GetSeasonalSetting`.

---

## 14. `client.Call` (29 phương thức) & `client.E2EE` (32 phương thức) & `client.Raw` (5 phương thức)

- **Call**: `GetServerInfo`, `SendRequest`, `SendSignal`, `SendCancel`, `SendChange`, `SendReply`, `SendFinish`, `SendOSRequest`, `SendCheck`, `SendCallback`, `SendFeedback`, `SendUpdateChange`, `GetInfo`, `SendNotif`, `SendRingRing`, `SendSubSignal`, `GroupCallRequest`, `GroupCallCancel`, `GroupCallReply`, `GroupCallFinish`, `GroupCallPing`, `GroupCallInfo`, `GroupCallInvite`, `GroupCallFeedback`, `GroupCallGetAll`, `GroupCallHostCmd`, `GroupCallJoinByLink`, `GroupCallInfoByLink`, `GroupCallVerifyByLink`.
- **E2EE**: `SendMessage`, `RequestMessage`, `UpgradeStatus`, `SendMessageV2`, `GetKey`, `SubmitKey`, `MGetKey`, `MGetPreKeyIDs`, `UpdateChainInfo`, `UpdateKeyStore`, `DeleteChatFlow`, `VerifySession`, `AckVerifySession`, `GetMediaRecent`, `UpdateMediaInfo`, `GroupSendMessage`, `GroupSendMessageV2`, `GroupUpdateConfig`, `GroupGetConfig`, `GroupCheckMember`, `GroupGetSenderKey`, `GroupSubmitSenderKey`, `GroupRequestSenderKey`, `GroupUpdateChainInfo`, `GroupDeleteFlow`, `GroupInvite`, `GroupJoinLink`, `GroupJoinInvBox`, `GroupApprovePending`, `GroupGetMediaRecent`, `GroupUpdateMediaInfo`, `SendWSSignal`.
- **Raw**: `Get`, `Post`, `PostMultipart`, `PreAuth`, `SendWS`.
