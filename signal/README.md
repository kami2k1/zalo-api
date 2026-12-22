# Module Signal tùy chọn

Module Go độc lập này sử dụng `go.mau.fi/libsignal v0.2.3` cho phiên 1–1 và Sender Key nhóm. Tệp LICENSE của phụ thuộc ghi GNU GPL phiên bản 3. Module gốc không nhập thư viện này và không thay đổi phụ thuộc khi chỉ dùng `zalo-api`.

**Giới hạn đã xác nhận** — Bản mã do module tạo không tương thích với bản PC đã đối chiếu, ở cả hội thoại 1–1 và nhóm. Không đăng ký khóa thử nghiệm với tài khoản thật.

| Bước dẫn xuất khóa | JS của PC | libsignal v0.2.3 |
|---|---|---|
| Khởi tạo phiên | `ZaloText` | `WhisperText` |
| Cập nhật khóa gốc | `ZaloRatchet` | `WhisperRatchet` |
| Khóa tin nhắn | `ZaloMessageKeys` | `WhisperMessageKeys` |
| Khóa nhóm | `ZaloGroup` | `WhisperGroup` |

Test `TestPCKDFDomainSeparation` so sánh HKDF-SHA256 với mẫu độc lập từ Node. Cùng đầu vào giả và salt, cả bốn cặp nhãn đều cho kết quả khác nhau. Test này tách riêng ảnh hưởng của nhãn. Việc đổi nhãn đơn thuần chưa chứng minh toàn bộ giao thức tương thích.

## Thử cục bộ

Chạy từ thư mục gốc dự án.

```bash
go -C signal test -count=1 ./...
```

Các bài kiểm tra tạo hai thiết bị trong bộ nhớ, thiết lập phiên từ prekey, gửi trả lời qua lại, thử nhận trùng, đổi danh tính, sai chữ ký và phân phối khóa nhóm. Không cần tài khoản Zalo.

```go
ctx := context.Background()
aliceID := signal.Address{UID: "100", DeviceID: 1}
bobID := signal.Address{UID: "200", DeviceID: 2}
alice, err := signal.NewEphemeral(aliceID)
if err != nil { return err }
bob, err := signal.NewEphemeral(bobID)
if err != nil { return err }
bundle, err := bob.GenerateBundle(ctx, 1, 1, 10)
if err != nil { return err }
if err := alice.Establish(ctx, bobID, bundle); err != nil { return err }
packet, err := alice.Encrypt(ctx, bobID, []byte("Xin chào"))
if err != nil { return err }
plain, err := bob.Decrypt(ctx, aliceID, packet)
if err != nil { return err }
fmt.Println(string(plain))
```

## Tích hợp

- Dùng `New` với một kho `store.SignalProtocol` riêng cho từng tài khoản và thiết bị. Kho phải lưu khóa danh tính, prekey đã ký, prekey dùng một lần, danh tính tin cậy, phiên và khóa nhóm. Dùng serializer từ `serialize.NewProtoBufSerializer()`. Hãy lưu bền vững trước khi đăng ký khóa thật. `NewEphemeral` chỉ dành cho thử nghiệm, mất toàn bộ khóa khi thoát.
- Dùng dịch vụ giả khi thử `KeyService`. Hàm `Publish` có thể đăng ký khóa với dịch vụ được truyền vào. Chỉ chạy ví dụ cục bộ ở trên để kiểm tra trao đổi giữa hai thiết bị Go.
- `Encrypt` trả Base64 của một byte loại tin và dữ liệu Signal đã tuần tự hóa. `Decrypt` nhận chuỗi đó. Mỗi thiết bị cần một phiên riêng. Chọn ID prekey dùng một lần từ 1 trở lên và không dùng lại ID đã cấp. Bộ giải mã xem ID 0 là không có prekey.
- Với kho tùy chỉnh, `LoadSession` và `LoadSenderKey` cần trả bản làm việc riêng. Chỉ ghi thay đổi khi thư viện gọi hàm lưu tương ứng. Cách này giữ nguyên bản đã lưu nếu giải mã thất bại.
- `ShareGroupKey` và `AcceptGroupKey` là giao thức nhóm nội bộ của module. Chúng dùng Sender Key của `libsignal` và không nên gửi thẳng tới Zalo PC.
- `BuildPCGroupInit` chỉ bọc bản mã do ứng dụng cung cấp cho lệnh 561. Hàm kiểm tra tiền tố loại và phiên bản, không kiểm tra nội dung bản mã. `ValidPCDistribution` kiểm tra cấu trúc protobuf. `EncodePCGroupMessage` và `DecodePCGroupMessage` xử lý khung Base64 loại 4. Các hàm này không xác thực chữ ký và không chuyển bản mã Go sang bản mã PC.

## Giới hạn kiểm chứng

Việc kiểm thử chỉ xác nhận trao đổi nội bộ và các lớp định dạng giả lập. Module chưa tự động đóng gói mọi loại tin nhắn, đồng bộ danh sách thiết bị, xoay khóa khi thành viên thay đổi hoặc giải mã trực tiếp các sự kiện của `client.Listen`. Chưa có kiểm thử liên thông với thiết bị Zalo thật. Không dùng kết quả cục bộ để khẳng định một tin đã được mã hóa đầu cuối trên hệ thống Zalo.
