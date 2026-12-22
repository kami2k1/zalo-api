# Hướng dẫn nâng cấp zalo-api

## Phiên đăng nhập và vòng đời client

- `Auth.LoginQR` kiểm tra lại phiên lưu sẵn và trả lỗi khi làm mới thất bại. Lỗi kết nối, hủy context và giới hạn tần suất được trả về cho ứng dụng. Các lỗi API khác từ `getLoginInfo` khiến client dừng lắng nghe và đánh dấu phiên chưa xác thực. Dùng `LoginQROptions{Force: true, PrintTerminal: true}` khi cần quét lại.
- `Logout` và `LogoutV1` chỉ xóa trạng thái tài khoản sau khi máy chủ trả thành công. Tệp phiên được thay bằng bản không chứa UID, cookie và khóa giải mã, vẫn giữ cấu hình thiết bị. Nếu ghi tệp bị lỗi sau khi đăng xuất, hàm trả lỗi để ứng dụng biết bản lưu cũ có thể còn trên đĩa.
- `Close` yêu cầu dừng mà không chờ các handler đang chạy. Khi cần chờ, gọi `client.Handle.Wait()` bên ngoài callback sau `Close`.
- `OnRawFrame` nhận cả khung đã phát sự kiện chuyên biệt. Nếu đã dùng `OnMessage`, đừng xử lý lại cùng tin qua `OnRawFrame`. Khung thô có thể chứa nội dung riêng tư.

## Lệnh và bot mẫu

`zalo-login` mặc định chỉ đăng nhập và kết nối. `-smoke` bật kiểm tra đọc cùng keepalive. `-test-self` gửi tin cho chính tài khoản và thử thu hồi. `-peer UID` có thể gửi tin, tệp và thực hiện cuộc gọi thật tới UID chỉ định. `simple-bot` yêu cầu bật riêng `-auto-friend`, `-auto-answer` và `-allow-calls`.

## Cuộc gọi

Nếu từng dùng tên cũ để bù cho đường dẫn bị gán sai, hãy chuyển sang hàm đúng mục đích trước khi nâng cấp.

| Thao tác | Hàm nên dùng |
|---|---|
| Báo chuông, trả lời, xác nhận | `SendRingRing`, `Answer`, `AnswerAck` |
| Hủy trước khi nhấc máy, kết thúc sau khi nhấc máy | `SendCancel`, `SendFinish` |
| Giữ và tiếp tục cuộc gọi | `HoldReq`, `HoldResp`, `UnholdReq`, `UnholdResp` |
| Lấy server nhóm, bắt đầu đổ chuông | `GroupCallRequest`, `GroupCallStart` |
| Mời người, trả lời, báo chuông | `GroupCallInvite`, `GroupCallReply`, `GroupCallRingRing` |
| Hủy, kết thúc, ghi nhận hoàn tất | `GroupCallCancel`, `GroupCallEnd`, `GroupCallFinish` |
| Ping, đọc trạng thái, phát trạng thái | `GroupCallPing`, `GroupCallInfo`, `GroupCallBroadcast` |

Các hàm cũ `SendSignal`, `SendChange`, `SendReply`, `SendUpdateChange` và `GroupCallHostCmd` lần lượt chuyển tới `SendRingRing`, `AnswerAck`, `Answer`, `LogEndCall` và `GroupCallBroadcast`. Các tên khác trong [danh sách hàm cũ](./API_REFERENCE.md#hàm-cũ) trả `zalo.ErrUnsupportedOperation` trước khi gửi yêu cầu. Kiểm tra bằng `errors.Is`.

## E2EE

`GetKey` và `MGetKey` dùng WebSocket 541. `SubmitKey` dùng 540, `SubmitPreKeys` dùng 542 và `GetKeyID` dùng 564. Chờ sự kiện `OnConnected` trước khi gọi. Việc đăng ký khóa công khai là thao tác thay đổi trạng thái thiết bị. Thư viện không tự đăng ký khóa khi đăng nhập.

Các hàm REST có tên theo loại dữ liệu, ví dụ `SendPhoto`, `GroupSendFile`, `MarkSeen` và `GroupUndo`. Ứng dụng phải chuẩn bị payload E2EE cho từng thiết bị. Không truyền nội dung rõ vào các hàm này với kỳ vọng thư viện tự mã hóa đầu cuối. [Module Signal](../signal/README.md) hỗ trợ xử lý khóa và bản mã ở mức thiết bị. **Bản mã Signal cục bộ không tương thích với bản PC đã đối chiếu** vì nhãn HKDF khác nhau ở cả chat riêng và nhóm. Không gửi bản mã thử nghiệm hoặc đăng ký khóa tạm với tài khoản thật. Xem [bảng đối chiếu](../signal/README.md).

## Thay đổi sau khi đối chiếu với JavaScript PC

- Dùng `errors.As` với `*zalo.APIError` để đọc mã lỗi bên trong phản hồi HTTP đã giải mã. `Friend.ListSentRequests` trả mã 112 khi bị giới hạn tần suất. Kết quả rỗng không còn thay thế lỗi này.
- `GetKey` nhận `uid` hoặc danh sách `uids`. Khi bỏ qua `deviceId`, giá trị gửi đi là `-1`. `GetKeyID` mặc định hỏi thiết bị PC. Khi chưa đăng ký, kết quả chứa `keyId` và `submitTs` đều bằng `null`.
- `Group.GetMultiInfo` dùng danh sách ID lấy từ khóa của map. Dùng `GetMultiInfoV2` khi cần gửi cả phiên bản. `Profile.ListAvatars` bắt đầu ở trang 0.
- `Message.SendGIF` và `Group.SendGIF` gửi GIF qua URL ở trường `HDURL`. Đường dẫn này dùng loại 0. Các trường `Type` và `SmallURL` được giữ để mã cũ vẫn biên dịch.
- `Setting.SendFeedback` nhận `description` dạng chuỗi. Phản hồi gửi trong biểu mẫu và đánh giá gửi qua query, không dùng lớp mã hóa `params` của phiên. Tránh đưa thông tin riêng tư vào bình luận.
- `Cloud.RequestTransferSyncV2` cần `reqId` và `data`. `Cloud.SyncMediaAction` cần `syncList`. Hai trường dữ liệu lồng nhau có thể là đối tượng, danh sách hoặc chuỗi JSON đã chuẩn bị. `nretry` của `MultiGet` và `GetCrossDB` đi trong HTTP header.
- `Friend.SameMACs` dùng danh sách đầu vào cho `lan` và mặc định `nearby` là danh sách rỗng. Dùng `SameMACsNearby` để cung cấp riêng cả hai danh sách.

## Upload và các API mới

- `File.GetMediaUploadURL` dùng WebSocket 800 và chờ đúng `reqId` tối đa 2 giây.
- Khi máy chủ chỉ trả mã tệp, giữ kết nối `Listen` để chờ sự kiện hoàn tất. Nếu chưa có URL và không thể tiếp tục chờ, kiểm tra `errors.Is(err, zalo.ErrUploadPending)`. Context hết hạn hoặc bị hủy trả lỗi tương ứng. Không phát lại phần tệp đã được xác nhận chỉ để lấy URL.
- `File.SendPhoto` trả lỗi của bước tải ảnh lên và không tự gửi lại bằng đường dẫn khác. Nếu muốn gửi ảnh trực tiếp bằng một yêu cầu multipart, chọn `File.SendPhotoDirect` ngay từ đầu.
- `Label.Assign` nhận nhãn hiện tại và hai danh sách ID cần thêm, cần bỏ. `Label.Reorder` sử dụng trường `Offset` của từng nhãn. `Label.Update` giữ hành vi ghi cả danh sách theo phiên bản.
- Xem chữ ký của `GetBlockSharing`, `UpdateBlockSharing`, `GetEmojiStatusConfig`, `GetEmojiStatusFriends` và `GetBannerInfo` trong [tài liệu API](./API_REFERENCE.md).
