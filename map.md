# Từ hàm zalo-api đến JS và giao diện Zalo Go

[Tra từng file JS](https://github.com/kami2k1/zalo-go/blob/main/map.md) · [Tra từ file Go](https://github.com/kami2k1/zalo-go/blob/main/docs/JS-GO.md) · [Các đoạn đã đọc và test](https://github.com/kami2k1/zalo-go/blob/main/docs/JS-EVIDENCE.md) · [Chi tiết phương thức và lệnh](https://github.com/kami2k1/zalo-go/blob/main/docs/API-CONTRACTS.tsv)

Trong 4,373 file JS được lập chỉ mục, 32 file đã đọc hết, 170 file đã đọc một phần và 4,110 file chưa rà. Xem [bản đồ đầy đủ](https://github.com/kami2k1/zalo-go/blob/main/map.md) để phân biệt bản gốc, bản đã định dạng và module đã tách.

Bảng này liệt kê **435 lời gọi** trên **426 đường dẫn API**. Có 429 lời gọi khớp kiểm tra tĩnh, 6 lời gọi cần xác minh thêm. Mức khớp không bảo đảm tham số, phản hồi hoặc giao diện đã đúng.

Dòng JS tính từ 1 trong study/pc-26.12.20/compact-app-pc.pretty.js. Một đường dẫn có thể xuất hiện ở nhiều lệnh hoặc bảng cấu hình. Dùng tên hàm, phương thức HTTP và mã lệnh để phân biệt các vị trí này. Cột zalo-go chỉ liệt kê nơi gọi trực tiếp, hoặc tên hàm trung gian đã xác định. Dấu — là chưa tìm thấy nơi gọi trực tiếp.

Tạo lại từ repo zalo-go bằng `python tools/js_map.py --core ../zalo-api --core-map` khi có đủ bản JS tham chiếu.

## `auth.go`

| Hàm core | HTTP và đường dẫn | Mã lệnh | Dòng JS | zalo-go | Đối chiếu |
|---|---|---|---|---|---|
| [Auth.LoginQR](auth.go#L179) | `GET /api/login/reqqr` | 11133 | 136889,650225 | [login.go:201](https://github.com/kami2k1/zalo-go/blob/main/login.go#L201) | Khớp |
| [Auth.GetServerInfo](auth.go#L284) | `GET /api/login/getServerInfo` | 11323 | 136893,650352 | [phone_sync_mode.go:95](https://github.com/kami2k1/zalo-go/blob/main/phone_sync_mode.go#L95), [session.go:520](https://github.com/kami2k1/zalo-go/blob/main/session.go#L520) | Khớp |
| [Auth.getLoginInfo](auth.go#L609) | `GET /api/login/getLoginInfo` | 11134 | 136898,650399 | Qua `Auth.GetLoginInfo,Auth.LoginQR,Auth.RefreshSession` | Khớp |
| [Auth.GetCaptcha](auth.go#L771) | `GET /api/login/getCaptcha` | 11325 | 136890,650255 | [session.go:602](https://github.com/kami2k1/zalo-go/blob/main/session.go#L602) | Khớp |
| [Auth.LoginPassword](auth.go#L821) | `POST /api/login/loginByPasswv2` | 11176 | 136891,650278 | [session.go:613](https://github.com/kami2k1/zalo-go/blob/main/session.go#L613) | Khớp |
| [Auth.LoginEnterprise](auth.go#L850) | `POST /api/enterprise/loginEmailPassword` | 11177 | 650334 | [session.go:624](https://github.com/kami2k1/zalo-go/blob/main/session.go#L624) | Khớp |
| [Auth.Logout](auth.go#L907) | `POST /api/v2/login/logOut` | 12743 | 650441 | [session.go:311](https://github.com/kami2k1/zalo-go/blob/main/session.go#L311) | Khớp |
| [Auth.LogoutV1](auth.go#L932) | `GET /api/login/logOut` | 11135 | 136899,650426 | [session.go:314](https://github.com/kami2k1/zalo-go/blob/main/session.go#L314) | Khớp |
| [Auth.ListActiveDevices](auth.go#L945) | `GET /api/devices/linked` | 15302 | 654788 | [session.go:544](https://github.com/kami2k1/zalo-go/blob/main/session.go#L544) | Khớp |
| [Auth.RequestLoginPopupV2](auth.go#L1076) | `GET /api/login/actlistv2` | 11346 | 136920,652862 | [session.go:635](https://github.com/kami2k1/zalo-go/blob/main/session.go#L635) | Khớp |
| [Auth.HasNewMsg](auth.go#L1087) | `GET /api/login/hasNewMsg` | 12382 | 136924,654194 | [session.go:536](https://github.com/kami2k1/zalo-go/blob/main/session.go#L536) | Khớp |
| [Auth.ConfirmSyncMsg](auth.go#L1101) | `POST /api/syncmsg/confirm` | 12111 | 136922 | [phone_transfer.go:1250](https://github.com/kami2k1/zalo-go/blob/main/phone_transfer.go#L1250) | Chưa rõ HTTP |
| [Auth.CheckHasPassword](auth.go#L1114) | `GET /api/update/checkHasPassword` | 12019 | 136925,654361 | [session.go:573](https://github.com/kami2k1/zalo-go/blob/main/session.go#L573) | Khớp |
| [Auth.UpdatePassword](auth.go#L1147) | `GET /api/update/password` | 11335 | 136915,652800 | [session.go:584](https://github.com/kami2k1/zalo-go/blob/main/session.go#L584) | Khớp |
| [Auth.Update2FA](auth.go#L1162) | `GET /api/update/setting/2FA` | 12066 | 136896,650387 | [session.go:594](https://github.com/kami2k1/zalo-go/blob/main/session.go#L594) | Khớp |
| [Auth.CompleteRemoveData](auth.go#L1180) | `GET /api/login/completeRemoveData` | 11179 | 136926,654594 | [session.go:324](https://github.com/kami2k1/zalo-go/blob/main/session.go#L324) | Khớp |
| [Auth.VerifyPhone](auth.go#L1213) | `GET /api/register/verifyPhone` | 11330 | 136907,652681 | [session.go:646](https://github.com/kami2k1/zalo-go/blob/main/session.go#L646) | Khớp |
| [Auth.GetActiveCodeSMS](auth.go#L1243) | `GET /api/register/getActiveCodeBySms` | 11331 | 136909,652714 | [session.go:671](https://github.com/kami2k1/zalo-go/blob/main/session.go#L671) | Khớp |
| [Auth.GetActiveCodeVoice](auth.go#L1272) | `GET /api/register/getActiveCodeByVoice` | 11332 | 136910,652732 | [session.go:673](https://github.com/kami2k1/zalo-go/blob/main/session.go#L673) | Khớp |
| [Auth.GetActiveCodeZalo](auth.go#L1297) | `GET /api/login/getActiveCodeByZalo` | 11337 | 136911,652748 | [session.go:675](https://github.com/kami2k1/zalo-go/blob/main/session.go#L675) | Khớp |
| [Auth.ValidateActiveCode](auth.go#L1328) | `GET /api/register/validateActiveCode` | 11333 | 136912,652764 | [session.go:689](https://github.com/kami2k1/zalo-go/blob/main/session.go#L689) | Khớp |
| [Auth.SignUpWithPassword](auth.go#L1359) | `GET /api/register/signUpWithPwd` | 12018 | 136917,652832 | [session.go:700](https://github.com/kami2k1/zalo-go/blob/main/session.go#L700) | Khớp |

## `chat_tab.go`

| Hàm core | HTTP và đường dẫn | Mã lệnh | Dòng JS | zalo-go | Đối chiếu |
|---|---|---|---|---|---|
| [Conv.MarkTabsSeen](chat_tab.go#L149) | `POST /api/subtab/seen` | 16214 | 303593 | [chat_tabs.go:186](https://github.com/kami2k1/zalo-go/blob/main/chat_tabs.go#L186) | Khớp |

## `conversation_delete.go`

| Hàm core | HTTP và đường dẫn | Mã lệnh | Dòng JS | zalo-go | Đối chiếu |
|---|---|---|---|---|---|
| [Message.DeleteConversationAt](conversation_delete.go#L36) | `POST /api/message/deleteconver` | 11778 | 136502,653837 | [conversation_delete.go:22](https://github.com/kami2k1/zalo-go/blob/main/conversation_delete.go#L22) | Khớp |
| [Group.DeleteConversationAt](conversation_delete.go#L42) | `POST /api/group/deleteconver` | 11835 | 136697,653865 | [conversation_delete.go:25](https://github.com/kami2k1/zalo-go/blob/main/conversation_delete.go#L25) | Khớp |

## `group_receipts.go`

| Hàm core | HTTP và đường dẫn | Mã lệnh | Dòng JS | zalo-go | Đối chiếu |
|---|---|---|---|---|---|
| [Group.GetMemberStatus](group_receipts.go#L33) | `POST /api/group/getStatusMsg` | 12017 | 136703,654298 | [message_info_status.go:136](https://github.com/kami2k1/zalo-go/blob/main/message_info_status.go#L136) | Khớp |

## `service_board.go`

| Hàm core | HTTP và đường dẫn | Mã lệnh | Dòng JS | zalo-go | Đối chiếu |
|---|---|---|---|---|---|
| [Board.ListPage](service_board.go#L60) | `GET /api/board/list` | 12140 | 136716,653074 | [shared_board.go:1927](https://github.com/kami2k1/zalo-go/blob/main/shared_board.go#L1927), [shared_board.go:3004](https://github.com/kami2k1/zalo-go/blob/main/shared_board.go#L3004) | Khớp |
| [Board.ListPins](service_board.go#L79) | `GET /api/board/pin/list` | 12001 | 136717,653089 | [shared_board.go:2124](https://github.com/kami2k1/zalo-go/blob/main/shared_board.go#L2124), [shared_board.go:2341](https://github.com/kami2k1/zalo-go/blob/main/shared_board.go#L2341), [shared_board.go:2587](https://github.com/kami2k1/zalo-go/blob/main/shared_board.go#L2587), [shared_board.go:2628](https://github.com/kami2k1/zalo-go/blob/main/shared_board.go#L2628), [shared_board.go:2648](https://github.com/kami2k1/zalo-go/blob/main/shared_board.go#L2648), [sync.go:1606](https://github.com/kami2k1/zalo-go/blob/main/sync.go#L1606) | Khớp |
| [Board.UpdatePinOrder](service_board.go#L98) | `POST /api/board/pin/update` | 12002 | 136718,653101 | [chooser.go:350](https://github.com/kami2k1/zalo-go/blob/main/chooser.go#L350), [shared_board.go:2707](https://github.com/kami2k1/zalo-go/blob/main/shared_board.go#L2707) | Khớp |
| [Board.Pin](service_board.go#L117) | `GET /api/board/pin` | 12144 | 136725,653244 | — | Khớp |
| [Board.PinV2](service_board.go#L131) | `GET /api/board/pinv2` | 12004 | 136724,653234 | [shared_board.go:2129](https://github.com/kami2k1/zalo-go/blob/main/shared_board.go#L2129) | Khớp |
| [Board.Unpin](service_board.go#L149) | `GET /api/board/unpin` | 12145 | 136727,653272 | — | Khớp |
| [Board.UnpinV2](service_board.go#L163) | `GET /api/board/unpinv2` | 12005 | 136726,653262 | [shared_board.go:2638](https://github.com/kami2k1/zalo-go/blob/main/shared_board.go#L2638), [shared_board.go:2711](https://github.com/kami2k1/zalo-go/blob/main/shared_board.go#L2711) | Khớp |
| [Board.MultiUnpin](service_board.go#L177) | `GET /api/board/multi_unpin` | 12010 | 136728,653287 | [chooser.go:394](https://github.com/kami2k1/zalo-go/blob/main/chooser.go#L394), [shared_board.go:2719](https://github.com/kami2k1/zalo-go/blob/main/shared_board.go#L2719) | Khớp |
| [Board.CreateTopic](service_board.go#L191) | `POST /api/board/topic/create` | 12141 | 136720,653126,653178 | — | Khớp |
| [Board.CreateTopicV2](service_board.go#L205) | `POST /api/board/topic/createv2` | 12007 | 136719,653124,653176 | [shared_board.go:2373](https://github.com/kami2k1/zalo-go/blob/main/shared_board.go#L2373) | Khớp |
| [Board.UpdateTopic](service_board.go#L219) | `POST /api/board/topic/update` | 12142 | 136722,653151,653208 | — | Khớp |
| [Board.UpdateTopicV2](service_board.go#L233) | `POST /api/board/topic/updatev2` | 12008 | 136721,653149,653206 | [shared_board.go:2371](https://github.com/kami2k1/zalo-go/blob/main/shared_board.go#L2371) | Khớp |
| [Board.RemoveTopic](service_board.go#L252) | `POST /api/board/topic/remove` | 12143 | 136723,653218 | [shared_board.go:2156](https://github.com/kami2k1/zalo-go/blob/main/shared_board.go#L2156) | Khớp |
| [Board.CreateOneOne](service_board.go#L266) | `POST /api/board/oneone/create` | 12429 | 136730,653622 | [shared_board.go:2318](https://github.com/kami2k1/zalo-go/blob/main/shared_board.go#L2318) | Khớp |
| [Board.UpdateOneOne](service_board.go#L280) | `POST /api/board/oneone/update` | 12430 | 136731,653627 | [shared_board.go:2316](https://github.com/kami2k1/zalo-go/blob/main/shared_board.go#L2316) | Khớp |
| [Board.RemoveOneOne](service_board.go#L294) | `POST /api/board/oneone/remove` | 12431 | 136732,653632 | [shared_board.go:2153](https://github.com/kami2k1/zalo-go/blob/main/shared_board.go#L2153) | Khớp |
| [Board.ListOneOne](service_board.go#L328) | `GET /api/board/oneone/list` | 12432 | 136733,653641 | [shared_board.go:1910](https://github.com/kami2k1/zalo-go/blob/main/shared_board.go#L1910), [shared_board.go:2034](https://github.com/kami2k1/zalo-go/blob/main/shared_board.go#L2034), [shared_board.go:2989](https://github.com/kami2k1/zalo-go/blob/main/shared_board.go#L2989) | Khớp |
| [Board.ListReminders](service_board.go#L342) | `GET /api/board/listReminder` | 12425 | 136734,653654 | [shared_board.go:1916](https://github.com/kami2k1/zalo-go/blob/main/shared_board.go#L1916), [shared_board.go:2995](https://github.com/kami2k1/zalo-go/blob/main/shared_board.go#L2995) | Khớp |
| [Board.GetReminder](service_board.go#L360) | `GET /api/board/topic/getReminder` | 12088 | 136737,654261 | [shared_board.go:2028](https://github.com/kami2k1/zalo-go/blob/main/shared_board.go#L2028) | Khớp |
| [Board.UpdateEventResponse](service_board.go#L380) | `POST /api/board/topic/updateEventResponse` | 12087 | 136735,654202 | [message_cards_rich.go:4049](https://github.com/kami2k1/zalo-go/blob/main/message_cards_rich.go#L4049), [right_panel.go:4588](https://github.com/kami2k1/zalo-go/blob/main/right_panel.go#L4588), [shared_board.go:2108](https://github.com/kami2k1/zalo-go/blob/main/shared_board.go#L2108) | Khớp |
| [Board.ListEventResponses](service_board.go#L397) | `GET /api/board/topic/listResponseEvent` | 12086 | 136736,654251 | [shared_board.go:2434](https://github.com/kami2k1/zalo-go/blob/main/shared_board.go#L2434) | Khớp |
| [Board.CreateTodo](service_board.go#L411) | `POST /api/board/personal/todo/create` | 12413 | 136981,653992 | [account_tasks.go:1545](https://github.com/kami2k1/zalo-go/blob/main/account_tasks.go#L1545) | Khớp |
| [Board.UpdateTodo](service_board.go#L425) | `POST /api/board/personal/todo/update` | 12414 | 136982,653997 | [account_tasks.go:1581](https://github.com/kami2k1/zalo-go/blob/main/account_tasks.go#L1581) | Khớp |
| [Board.DeleteTodo](service_board.go#L439) | `GET /api/board/personal/delete` | 12415 | 136983,654004 | [account_tasks.go:1115](https://github.com/kami2k1/zalo-go/blob/main/account_tasks.go#L1115), [todo_workspace.go:912](https://github.com/kami2k1/zalo-go/blob/main/todo_workspace.go#L912) | Khớp |
| [Board.ListTodos](service_board.go#L453) | `GET /api/board/personal/list` | 12416 | 136984,654014 | [account_tasks.go:872](https://github.com/kami2k1/zalo-go/blob/main/account_tasks.go#L872), [todo_workspace.go:704](https://github.com/kami2k1/zalo-go/blob/main/todo_workspace.go#L704) | Khớp |
| [Board.GetTodo](service_board.go#L467) | `GET /api/board/personal/get` | 12417 | 136986,654034 | [account_tasks.go:943](https://github.com/kami2k1/zalo-go/blob/main/account_tasks.go#L943) | Khớp |
| [Board.UpdateTodoStatus](service_board.go#L481) | `GET /api/board/personal/todo/status` | 12418 | 136985,654024 | [account_tasks.go:1152](https://github.com/kami2k1/zalo-go/blob/main/account_tasks.go#L1152), [todo_workspace.go:790](https://github.com/kami2k1/zalo-go/blob/main/todo_workspace.go#L790) | Khớp |
| [Board.DingTodo](service_board.go#L495) | `GET /api/board/personal/todo/ding` | 12426 | 136987,654044 | [account_tasks.go:1085](https://github.com/kami2k1/zalo-go/blob/main/account_tasks.go#L1085), [todo_workspace.go:840](https://github.com/kami2k1/zalo-go/blob/main/todo_workspace.go#L840) | Khớp |
| [Board.AckDingTodo](service_board.go#L509) | `GET /api/board/personal/todo/dingack` | 12427 | 136988,654054 | [account_tasks.go:1051](https://github.com/kami2k1/zalo-go/blob/main/account_tasks.go#L1051), [todo_workspace.go:876](https://github.com/kami2k1/zalo-go/blob/main/todo_workspace.go#L876) | Khớp |
| [Board.VerifyTodo](service_board.go#L523) | `GET /api/board/personal/todo/verify` | 12603 | 136989,654064 | [account_tasks.go:640](https://github.com/kami2k1/zalo-go/blob/main/account_tasks.go#L640) | Khớp |
| [Board.CreateFriendBoard](service_board.go#L578) | `GET /api/friendboard/create` | 12067 | 137002 | Qua `Board.PinDirectMessage` | Khớp |
| [Board.ListFriendBoard](service_board.go#L597) | `GET /api/friendboard/list` | 12065 | 137003 | [shared_board.go:2585](https://github.com/kami2k1/zalo-go/blob/main/shared_board.go#L2585), [sync.go:1604](https://github.com/kami2k1/zalo-go/blob/main/sync.go#L1604) | Khớp |
| [Board.ReorderFriendBoard](service_board.go#L615) | `GET /api/friendboard/reorder` | 12068 | 137004 | [chooser.go:345](https://github.com/kami2k1/zalo-go/blob/main/chooser.go#L345), [shared_board.go:2700](https://github.com/kami2k1/zalo-go/blob/main/shared_board.go#L2700) | Khớp |
| [Board.MultiUnpinFriendBoard](service_board.go#L633) | `GET /api/friendboard/multi_unpin` | 12069 | 137005 | [chooser.go:385](https://github.com/kami2k1/zalo-go/blob/main/chooser.go#L385), [shared_board.go:2703](https://github.com/kami2k1/zalo-go/blob/main/shared_board.go#L2703) | Khớp |
| [Poll.Create](service_board.go#L668) | `POST /api/poll/create` | 12080 | 136741,652950 | [polls.go:752](https://github.com/kami2k1/zalo-go/blob/main/polls.go#L752) | Khớp |
| [Poll.GetDetail](service_board.go#L683) | `GET /api/poll/detail` | 12081 | 136742,652957 | [polls.go:791](https://github.com/kami2k1/zalo-go/blob/main/polls.go#L791) | Khớp |
| [Poll.AddOptions](service_board.go#L724) | `GET /api/poll/option/add` | 12083 | 136743,652967 | [polls.go:1036](https://github.com/kami2k1/zalo-go/blob/main/polls.go#L1036) | Khớp |
| [Poll.Vote](service_board.go#L742) | `GET /api/poll/vote` | 12084 | 136744,652977 | [polls.go:1038](https://github.com/kami2k1/zalo-go/blob/main/polls.go#L1038) | Khớp |
| [Poll.Share](service_board.go#L757) | `POST /api/poll/share` | 12085 | 136745,652985 | [polls.go:1083](https://github.com/kami2k1/zalo-go/blob/main/polls.go#L1083) | Khớp |
| [Poll.End](service_board.go#L772) | `POST /api/poll/end` | 12089 | 136746,652990 | [polls.go:1113](https://github.com/kami2k1/zalo-go/blob/main/polls.go#L1113) | Khớp |

## `service_call.go`

| Hàm core | HTTP và đường dẫn | Mã lệnh | Dòng JS | zalo-go | Đối chiếu |
|---|---|---|---|---|---|
| [Call.GetServerInfo](service_call.go#L368) | `GET /api/voicecall/requestcall` | 11300 | 136855,652383 | Qua `Call.DialMediaCall` | Khớp |
| [Call.SendRequest](service_call.go#L372) | `GET /api/voicecall/request` | 11301 | 136856,652392 | Qua `Call.DialMediaCall` | Khớp |
| [Call.SendRingRing](service_call.go#L376) | `GET /api/voicecall/ringring` | 11302 | 136857,652410 | Qua `Call.AcceptMediaCall,Call.NotifyIncomingRinging` | Khớp |
| [Call.Answer](service_call.go#L386) | `GET /api/voicecall/answer` | 11303 | 136858,652418 | Qua `Call.AcceptMediaCall` | Khớp |
| [Call.AnswerAck](service_call.go#L390) | `GET /api/voicecall/answerack` | 11304 | 136859,652427 | Qua `Call.AcceptMediaCall,Call.DialMediaCall` | Khớp |
| [Call.SendCancel](service_call.go#L394) | `GET /api/voicecall/cancel` | 11305 | 136860,652435 | Qua `Call.AcceptMediaCall,Call.CancelCall,Call.DialMediaCall` | Khớp |
| [Call.SendFinish](service_call.go#L398) | `GET /api/voicecall/endcall` | 11306 | 136861,652443 | Qua `Call.AcceptMediaCall,Call.DialMediaCall,Call.EndCall` | Khớp |
| [Call.HoldReq](service_call.go#L402) | `GET /api/voicecall/holdreq` | 11307 | 136862,652451 | [calls.go:261](https://github.com/kami2k1/zalo-go/blob/main/calls.go#L261) | Khớp |
| [Call.HoldResp](service_call.go#L406) | `GET /api/voicecall/holdresp` | 11308 | 136863,652459 | [calls.go:264](https://github.com/kami2k1/zalo-go/blob/main/calls.go#L264) | Khớp |
| [Call.UnholdReq](service_call.go#L410) | `GET /api/voicecall/unholdreq` | 11309 | 136864,652467 | [calls.go:267](https://github.com/kami2k1/zalo-go/blob/main/calls.go#L267) | Khớp |
| [Call.UnholdResp](service_call.go#L414) | `GET /api/voicecall/unholdresp` | 11310 | 136865,652475 | [calls.go:270](https://github.com/kami2k1/zalo-go/blob/main/calls.go#L270) | Khớp |
| [Call.LogEndCall](service_call.go#L418) | `GET /api/voicecall/logendcall` | 11311 | 136866,652483 | [calls.go:279](https://github.com/kami2k1/zalo-go/blob/main/calls.go#L279) | Khớp |
| [Call.GetInfo](service_call.go#L422) | `GET /api/voicecall/conf` | 12006 | 136879,652589 | [calls.go:258](https://github.com/kami2k1/zalo-go/blob/main/calls.go#L258) | Khớp |
| [Call.GroupCallJoin](service_call.go#L426) | `GET /api/voicecall/group/join` | 12043 | 136882,652615 | [calls.go:288](https://github.com/kami2k1/zalo-go/blob/main/calls.go#L288) | Khớp |
| [Call.GroupCallShareScreen](service_call.go#L430) | `GET /api/voicecall/group/sharescreen` | 12044 | 136883,652623 | [calls.go:315](https://github.com/kami2k1/zalo-go/blob/main/calls.go#L315) | Khớp |
| [Call.RequestAudioToVideo](service_call.go#L434) | `GET /api/voicecall/requestaudio2video` | 12056 | 136880 | [calls.go:273](https://github.com/kami2k1/zalo-go/blob/main/calls.go#L273) | Chưa rõ HTTP |
| [Call.GroupCallRequest](service_call.go#L438) | `GET /api/voicecall/group/requestcall` | 12433 | 136867,652491 | Qua `Call.DialMediaCall` | Khớp |
| [Call.GroupCallStart](service_call.go#L442) | `GET /api/voicecall/group/request` | 12434 | 136868,652500 | Qua `Call.DialMediaCall` | Khớp |
| [Call.GroupCallInvite](service_call.go#L446) | `GET /api/voicecall/group/adduser` | 12435 | 136869,652509 | [calls.go:291](https://github.com/kami2k1/zalo-go/blob/main/calls.go#L291) | Khớp |
| [Call.GroupCallReply](service_call.go#L450) | `GET /api/voicecall/group/answer` | 12436 | 136870,652517 | [calls.go:285](https://github.com/kami2k1/zalo-go/blob/main/calls.go#L285) | Khớp |
| [Call.GroupCallCancel](service_call.go#L454) | `GET /api/voicecall/group/cancel` | 12437 | 136871,652525 | [calls.go:294](https://github.com/kami2k1/zalo-go/blob/main/calls.go#L294) | Khớp |
| [Call.GroupCallEnd](service_call.go#L458) | `GET /api/voicecall/group/endcall` | 12438 | 136872,652533 | [calls.go:297](https://github.com/kami2k1/zalo-go/blob/main/calls.go#L297) | Khớp |
| [Call.GroupCallRingRing](service_call.go#L462) | `GET /api/voicecall/group/ringring` | 12439 | 136873,652541 | [calls.go:282](https://github.com/kami2k1/zalo-go/blob/main/calls.go#L282) | Khớp |
| [Call.RequestShareScreen](service_call.go#L466) | `GET /api/voicecall/requestsharescreen` | 12064 | 136881,652597 | [calls.go:276](https://github.com/kami2k1/zalo-go/blob/main/calls.go#L276) | Khớp |
| [Call.GroupCallPing](service_call.go#L470) | `GET /api/voicecall/group/ping` | 12097 | 136877,652573 | [calls.go:312](https://github.com/kami2k1/zalo-go/blob/main/calls.go#L312) | Khớp |
| [Call.GroupCallBroadcast](service_call.go#L474) | `GET /api/voicecall/group/broadcast` | 12098 | 136878,652581 | [calls.go:303](https://github.com/kami2k1/zalo-go/blob/main/calls.go#L303) | Khớp |
| [Call.GroupCallInfo](service_call.go#L478) | `GET /api/voicecall/group/state` | 12445 | 136874,652549 | [calls.go:306](https://github.com/kami2k1/zalo-go/blob/main/calls.go#L306) | Khớp |
| [Call.GroupCallFinish](service_call.go#L482) | `GET /api/voicecall/group/finish` | 12446 | 136875,652557 | [calls.go:300](https://github.com/kami2k1/zalo-go/blob/main/calls.go#L300) | Khớp |
| [Call.GroupCallNotify](service_call.go#L486) | `GET /api/voicecall/group/notify` | 12447 | 136876,652565 | [calls.go:309](https://github.com/kami2k1/zalo-go/blob/main/calls.go#L309) | Khớp |

## `service_catalog.go`

| Hàm core | HTTP và đường dẫn | Mã lệnh | Dòng JS | zalo-go | Đối chiếu |
|---|---|---|---|---|---|
| [Catalog.ListCatalogs](service_catalog.go#L65) | `POST /api/prodcatalog/catalog/list` | 12038 | 136962,654589 | [catalog.go:1527](https://github.com/kami2k1/zalo-go/blob/main/catalog.go#L1527), [catalog.go:334](https://github.com/kami2k1/zalo-go/blob/main/catalog.go#L334) | Khớp |
| [Catalog.CreateCatalog](service_catalog.go#L80) | `POST /api/prodcatalog/catalog/create` | 12073 | 136958,654557 | [catalog.go:2552](https://github.com/kami2k1/zalo-go/blob/main/catalog.go#L2552), [catalog.go:419](https://github.com/kami2k1/zalo-go/blob/main/catalog.go#L419) | Khớp |
| [Catalog.UpdateCatalog](service_catalog.go#L95) | `POST /api/prodcatalog/catalog/update` | 12078 | 136959,654565 | [catalog.go:2554](https://github.com/kami2k1/zalo-go/blob/main/catalog.go#L2554), [catalog.go:422](https://github.com/kami2k1/zalo-go/blob/main/catalog.go#L422) | Khớp |
| [Catalog.DeleteCatalog](service_catalog.go#L109) | `POST /api/prodcatalog/catalog/delete` | 12079 | 136960,654573 | [catalog.go:2231](https://github.com/kami2k1/zalo-go/blob/main/catalog.go#L2231), [catalog.go:474](https://github.com/kami2k1/zalo-go/blob/main/catalog.go#L474) | Khớp |
| [Catalog.RegisterCatalog](service_catalog.go#L123) | `POST /api/prodcatalog/catalog/register` | 12031 | 136961,654581 | [catalog.go:2210](https://github.com/kami2k1/zalo-go/blob/main/catalog.go#L2210), [catalog.go:314](https://github.com/kami2k1/zalo-go/blob/main/catalog.go#L314) | Khớp |
| [Catalog.ListProducts](service_catalog.go#L152) | `POST /api/prodcatalog/product/list` | 12039 | 136956,654541 | [catalog.go:1565](https://github.com/kami2k1/zalo-go/blob/main/catalog.go#L1565), [catalog.go:3048](https://github.com/kami2k1/zalo-go/blob/main/catalog.go#L3048), [catalog.go:489](https://github.com/kami2k1/zalo-go/blob/main/catalog.go#L489) | Khớp |
| [Catalog.ViewProduct](service_catalog.go#L168) | `POST /api/prodcatalog/product/view` | 12057 | 136957,654549 | [catalog.go:677](https://github.com/kami2k1/zalo-go/blob/main/catalog.go#L677), [catalog.go:755](https://github.com/kami2k1/zalo-go/blob/main/catalog.go#L755) | Khớp |
| [Catalog.CreateProduct](service_catalog.go#L203) | `POST /api/prodcatalog/product/create` | 12040 | 136952,654509 | [catalog.go:997](https://github.com/kami2k1/zalo-go/blob/main/catalog.go#L997) | Khớp |
| [Catalog.UpdateProduct](service_catalog.go#L239) | `POST /api/prodcatalog/product/update` | 12041 | 136953,654517 | [catalog.go:1000](https://github.com/kami2k1/zalo-go/blob/main/catalog.go#L1000) | Khớp |
| [Catalog.DeleteProduct](service_catalog.go#L254) | `POST /api/prodcatalog/product/delete` | 12042 | 136954,654525 | [catalog.go:2253](https://github.com/kami2k1/zalo-go/blob/main/catalog.go#L2253), [catalog.go:663](https://github.com/kami2k1/zalo-go/blob/main/catalog.go#L663) | Khớp |
| [Catalog.MultiDeleteProducts](service_catalog.go#L269) | `POST /api/prodcatalog/product/mdelete` | 12127 | 136955,654533 | [catalog.go:2285](https://github.com/kami2k1/zalo-go/blob/main/catalog.go#L2285), [catalog.go:597](https://github.com/kami2k1/zalo-go/blob/main/catalog.go#L597) | Khớp |
| [Catalog.UploadProductPhoto](service_catalog.go#L291) | `POST /api/product/upload/photo` | 12036 | 136606,215267 | [catalog.go:1282](https://github.com/kami2k1/zalo-go/blob/main/catalog.go#L1282), [quick_msg_template_photo.go:61](https://github.com/kami2k1/zalo-go/blob/main/quick_msg_template_photo.go#L61) | Khớp |
| [Transfer.SendCard](service_catalog.go#L310) | `POST /api/transfer/card` | 15220 | 137018,654760 | [account_tools.go:3107](https://github.com/kami2k1/zalo-go/blob/main/account_tools.go#L3107) | Khớp |
| [Transfer.CreateAccount](service_catalog.go#L324) | `POST /api/transfer/create` | 15306 | 137019,654823 | [account_tools.go:2937](https://github.com/kami2k1/zalo-go/blob/main/account_tools.go#L2937) | Khớp |
| [Transfer.UpdateAccount](service_catalog.go#L338) | `POST /api/transfer/update` | 15307 | 137020,654834 | [account_tools.go:3009](https://github.com/kami2k1/zalo-go/blob/main/account_tools.go#L3009) | Khớp |
| [Transfer.DeleteAccount](service_catalog.go#L352) | `POST /api/transfer/delete` | 15308 | 137021,654843 | [account_tools.go:3074](https://github.com/kami2k1/zalo-go/blob/main/account_tools.go#L3074) | Khớp |
| [Transfer.GetConfig](service_catalog.go#L366) | `GET /api/transfer/conf` | 15309 | 137022,654813 | [account_tools.go:2830](https://github.com/kami2k1/zalo-go/blob/main/account_tools.go#L2830) | Khớp |
| [Transfer.ListAccounts](service_catalog.go#L380) | `GET /api/transfer/list` | 15298 | 137023,654805 | [account_tools.go:2837](https://github.com/kami2k1/zalo-go/blob/main/account_tools.go#L2837) | Khớp |

## `service_cloud.go`

| Hàm core | HTTP và đường dẫn | Mã lệnh | Dòng JS | zalo-go | Đối chiếu |
|---|---|---|---|---|---|
| [Cloud.GetRecentV2](service_cloud.go#L378) | `GET /api/cm/getrecentv2` | 12506 | 136943,653680 | Qua `Cloud.FetchRecentV2` | Khớp |
| [Cloud.GetOldV2](service_cloud.go#L392) | `GET /api/cm/getoldv2` | 12507 | 136942,653680 | Qua `Cloud.FetchOldV2` | Khớp |
| [Cloud.RangeGetV2](service_cloud.go#L406) | `GET /api/cm/rgetv2` | 12508 | 136944,653703 | [chooser.go:203](https://github.com/kami2k1/zalo-go/blob/main/chooser.go#L203), [shared_board.go:2532](https://github.com/kami2k1/zalo-go/blob/main/shared_board.go#L2532) | Khớp |
| [Cloud.GetPath](service_cloud.go#L468) | `GET /api/cm/getpath` | 12504 | 136945,653710,654175 | [phone_transfer.go:1371](https://github.com/kami2k1/zalo-go/blob/main/phone_transfer.go#L1371) | Khớp |
| [Cloud.MultiGet](service_cloud.go#L483) | `GET /api/cm/mget` | 12503 | 136946,654185 | [phone_transfer.go:1378](https://github.com/kami2k1/zalo-go/blob/main/phone_transfer.go#L1378) | Khớp |
| [Cloud.DownloadPC](service_cloud.go#L497) | `POST /api/cm/pc/dl` | 12509 | 136947 | [phone_transfer.go:1350](https://github.com/kami2k1/zalo-go/blob/main/phone_transfer.go#L1350) | Chưa rõ HTTP |
| [Cloud.PullMobileMsg](service_cloud.go#L511) | `GET /api/message/pull_mobile_msg` | 12000 | 136599,653739 | [phone_transfer.go:1268](https://github.com/kami2k1/zalo-go/blob/main/phone_transfer.go#L1268) | Khớp |
| [Cloud.CancelPullMobileMsg](service_cloud.go#L525) | `GET /api/message/cancel_pull_mobile_msg` | 12700 | 136600,653750 | [phone_transfer.go:1286](https://github.com/kami2k1/zalo-go/blob/main/phone_transfer.go#L1286) | Khớp |
| [Cloud.DeleteMobileSnapshot](service_cloud.go#L539) | `GET /api/message/delete_snapshot_mobile_msg` | 12003 | 136601,653771 | [phone_transfer.go:1301](https://github.com/kami2k1/zalo-go/blob/main/phone_transfer.go#L1301) | Khớp |
| [Cloud.GetBackupMsgInfoRetry](service_cloud.go#L562) | `GET /api/message/get_backupmsginfo` | 12096 | 136602,653775 | Qua `Cloud.GetBackupMsgInfo` | Khớp |
| [Cloud.GetCrossDB](service_cloud.go#L581) | `GET /api/message/get_crossdb` | 12412 | 136598,653722 | [phone_transfer.go:1308](https://github.com/kami2k1/zalo-go/blob/main/phone_transfer.go#L1308) | Khớp |
| [Cloud.RequestTransferSyncV2](service_cloud.go#L672) | `GET /api/transfer-sync-v2/request-sync` | 12888 | 136615,653761 | — | Khớp |
| [Cloud.UploadBackupPC2Mobile](service_cloud.go#L700) | `POST /api/backuppc2mb/upload` | 13538 | 137027,654847 | [phone_transfer.go:1357](https://github.com/kami2k1/zalo-go/blob/main/phone_transfer.go#L1357) | Khớp |
| [Cloud.SyncMediaAction](service_cloud.go#L955) | `POST /api/sync_action/media` | 16213 | 137008,650575 | [phone_transfer.go:1364](https://github.com/kami2k1/zalo-go/blob/main/phone_transfer.go#L1364) | Khớp |
| [Translate.GetSetting](service_cloud.go#L969) | `GET /api/aifeatures/translate/v1/setting` | 13395 | 530913,530914 | — | Khớp |
| [Translate.UpdateSetting](service_cloud.go#L987) | `POST /api/aifeatures/translate/v1/setting` | 13396 | 530913,530914 | — | Khớp |
| [Translate.Manual](service_cloud.go#L1007) | `POST /api/aifeatures/translate/v1/manual` | 13397 | 530915 | [account_tools.go:325](https://github.com/kami2k1/zalo-go/blob/main/account_tools.go#L325) | Khớp |
| [Translate.Auto](service_cloud.go#L1021) | `POST /api/aifeatures/translate/v1/auto` | 13398 | 530916 | — | Khớp |
| [Translate.Suggest](service_cloud.go#L1035) | `POST /api/aifeatures/translate/v1/suggest` | 13399 | 530917 | — | Khớp |
| [Translate.VoiceToText](service_cloud.go#L1049) | `POST /api/aifeatures/voice2text` | 13394 | 754370,754371 | — | Khớp |
| [Setting.GetMe](service_cloud.go#L1063) | `GET /api/setting/me` | 12113 | 136894,650372 | [desktop.go:2651](https://github.com/kami2k1/zalo-go/blob/main/desktop.go#L2651) | Khớp |
| [Setting.Update](service_cloud.go#L1078) | `GET /api/setting/update` | 12033 | 136895,650379 | [desktop.go:2698](https://github.com/kami2k1/zalo-go/blob/main/desktop.go#L2698) | Khớp |
| [Setting.Rating](service_cloud.go#L1099) | `GET /api/setting/rating` | 12110 | 136921,653039 | [desktop.go:2817](https://github.com/kami2k1/zalo-go/blob/main/desktop.go#L2817) | Khớp |
| [Setting.SendFeedback](service_cloud.go#L1119) | `POST /api/feedback` | 11172 | 136900,651344 | [desktop.go:2844](https://github.com/kami2k1/zalo-go/blob/main/desktop.go#L2844) | Khớp |
| [Setting.ListRecentSearchAt](service_cloud.go#L1142) | `GET /api/recentsearch/list` | 12125 | 136976,654337 | [all_search_sync.go:38](https://github.com/kami2k1/zalo-go/blob/main/all_search_sync.go#L38) | Khớp |
| [Setting.UpdateRecentSearch](service_cloud.go#L1162) | `POST /api/recentsearch/update` | 12126 | 136976,654345 | [all_search.go:206](https://github.com/kami2k1/zalo-go/blob/main/all_search.go#L206), [all_search.go:649](https://github.com/kami2k1/zalo-go/blob/main/all_search.go#L649), [all_search_sync.go:157](https://github.com/kami2k1/zalo-go/blob/main/all_search_sync.go#L157) | Khớp |
| [Setting.GetSeasonalSetting](service_cloud.go#L1176) | `GET /api/login/setting` | 11329 | 136902,652257 | [desktop.go:2760](https://github.com/kami2k1/zalo-go/blob/main/desktop.go#L2760) | Khớp |
| [Setting.GetBannerInfo](service_cloud.go#L1190) | `GET /api/banner/v1/info` | 16181 | 396546,396547 | [desktop.go:2767](https://github.com/kami2k1/zalo-go/blob/main/desktop.go#L2767) | Khớp |

## `service_conv.go`

| Hàm core | HTTP và đường dẫn | Mã lệnh | Dòng JS | zalo-go | Đối chiếu |
|---|---|---|---|---|---|
| [Conv.GetLastMsgs](service_conv.go#L43) | `GET /api/preloadconvers/get-last-msgs` | 10053 | 136522,654271 | [offline_reload.go:195](https://github.com/kami2k1/zalo-go/blob/main/offline_reload.go#L195), [profiles.go:351](https://github.com/kami2k1/zalo-go/blob/main/profiles.go#L351) | Khớp |
| [Conv.GetLastSeen](service_conv.go#L81) | `GET /api/preloadconvers/get-last-seen` | 12009 | 136505,654281 | [unread.go:527](https://github.com/kami2k1/zalo-go/blob/main/unread.go#L527) | Khớp |
| [Conv.GetUnreadMarks](service_conv.go#L116) | `GET /api/conv/getUnreadMark` | 12011 | 136511,651204 | [unread.go:591](https://github.com/kami2k1/zalo-go/blob/main/unread.go#L591) | Khớp |
| [Conv.AddUnreadMark](service_conv.go#L134) | `POST /api/conv/addUnreadMark` | 12013 | 136512,651210 | [sync.go:2775](https://github.com/kami2k1/zalo-go/blob/main/sync.go#L2775), [unread.go:170](https://github.com/kami2k1/zalo-go/blob/main/unread.go#L170) | Khớp |
| [Conv.RemoveUnreadMark](service_conv.go#L152) | `POST /api/conv/removeUnreadMark` | 12014 | 136513,651216 | [sync.go:2777](https://github.com/kami2k1/zalo-go/blob/main/sync.go#L2777), [unread.go:184](https://github.com/kami2k1/zalo-go/blob/main/unread.go#L184) | Khớp |
| [Conv.ListPinned](service_conv.go#L166) | `GET /api/pinconvers/list` | 12120 | 136514,653046 | [conversation_pins.go:100](https://github.com/kami2k1/zalo-go/blob/main/conversation_pins.go#L100) | Khớp |
| [Conv.UpdatePinned](service_conv.go#L187) | `POST /api/pinconvers/update` | 12121 | 136515,653054 | — | Khớp |
| [Conv.UpdatePinnedInTab](service_conv.go#L215) | `POST /api/pinconvers/updatev2` | 12122 | 136516,653059 | [sync.go:2873](https://github.com/kami2k1/zalo-go/blob/main/sync.go#L2873) | Khớp |
| [Conv.ListSuggested](service_conv.go#L233) | `GET /api/suggestconvers/list` | 11233 | 136517,653418 | [unread.go:678](https://github.com/kami2k1/zalo-go/blob/main/unread.go#L678) | Khớp |
| [Conv.ListHidden](service_conv.go#L247) | `GET /api/hiddenconvers/get-all` | 10048 | 136518,654209 | [hidden_chats.go:321](https://github.com/kami2k1/zalo-go/blob/main/hidden_chats.go#L321) | Khớp |
| [Conv.AddRemoveHidden](service_conv.go#L280) | `POST /api/hiddenconvers/add-remove` | 10049 | 136519,654219 | [hidden_chats.go:810](https://github.com/kami2k1/zalo-go/blob/main/hidden_chats.go#L810) | Khớp |
| [Conv.UpdateHiddenPIN](service_conv.go#L303) | `GET /api/hiddenconvers/update-pin` | 10050 | 136520,654234 | [hidden_chats.go:877](https://github.com/kami2k1/zalo-go/blob/main/hidden_chats.go#L877) | Khớp |
| [Conv.ResetHidden](service_conv.go#L314) | `GET /api/hiddenconvers/reset` | 10051 | 136521,654243 | [hidden_chats.go:898](https://github.com/kami2k1/zalo-go/blob/main/hidden_chats.go#L898) | Khớp |
| [Conv.GetAutoDelete](service_conv.go#L325) | `GET /api/conv/autodelete/getConvers` | 12022 | 136523,654367 | [account_tools.go:143](https://github.com/kami2k1/zalo-go/blob/main/account_tools.go#L143) | Khớp |
| [Conv.UpdateAutoDelete](service_conv.go#L355) | `POST /api/conv/autodelete/updateConvers` | 12023 | 136524,654377 | [account_tools.go:120](https://github.com/kami2k1/zalo-go/blob/main/account_tools.go#L120), [actions.go:2817](https://github.com/kami2k1/zalo-go/blob/main/actions.go#L2817) | Khớp |
| [Conv.ListArchived](service_conv.go#L370) | `GET /api/archivedchat/list` | 12076 | 136527,654729 | [archived_chats.go:23](https://github.com/kami2k1/zalo-go/blob/main/archived_chats.go#L23) | Khớp |
| [Conv.UpdateArchived](service_conv.go#L390) | `POST /api/archivedchat/update` | 12077 | 136528,654737 | [archived_chats.go:175](https://github.com/kami2k1/zalo-go/blob/main/archived_chats.go#L175) | Khớp |
| [Conv.GetGroupOfflineCM](service_conv.go#L404) | `GET /api/conv/cm/grOfl` | 12300 | 136529,654764 | [cloud_checkpoint.go:322](https://github.com/kami2k1/zalo-go/blob/main/cloud_checkpoint.go#L322) | Khớp |
| [Conv.GetBlockSharing](service_conv.go#L485) | `GET /api/conv/blocksharing/getConvers` | 12178 | 768989,768991 | [account_tools.go:144](https://github.com/kami2k1/zalo-go/blob/main/account_tools.go#L144), [account_tools.go:286](https://github.com/kami2k1/zalo-go/blob/main/account_tools.go#L286), [community.go:1200](https://github.com/kami2k1/zalo-go/blob/main/community.go#L1200), [right_panel.go:1806](https://github.com/kami2k1/zalo-go/blob/main/right_panel.go#L1806) | Khớp |
| [Conv.UpdateBlockSharing](service_conv.go#L513) | `POST /api/conv/blocksharing/updateConvers` | 12179 | 768990,768992 | [account_tools.go:135](https://github.com/kami2k1/zalo-go/blob/main/account_tools.go#L135), [actions.go:2862](https://github.com/kami2k1/zalo-go/blob/main/actions.go#L2862), [group_admin.go:748](https://github.com/kami2k1/zalo-go/blob/main/group_admin.go#L748) | Khớp |

## `service_e2ee.go`

| Hàm core | HTTP và đường dẫn | Mã lệnh | Dòng JS | zalo-go | Đối chiếu |
|---|---|---|---|---|---|
| [E2EE.SendMessage](service_e2ee.go#L22) | `POST /api/e2ee/pc/message/sms` | 16000 | 136542 | [e2ee_router.go:437](https://github.com/kami2k1/zalo-go/blob/main/e2ee_router.go#L437) | Khớp |
| [E2EE.SendSticker](service_e2ee.go#L26) | `POST /api/e2ee/pc/message/sticker` | 16001 | 136546 | [e2ee_router.go:444](https://github.com/kami2k1/zalo-go/blob/main/e2ee_router.go#L444) | Khớp |
| [E2EE.SendLink](service_e2ee.go#L30) | `POST /api/e2ee/pc/message/link` | 16002 | 136544 | [e2ee_router.go:451](https://github.com/kami2k1/zalo-go/blob/main/e2ee_router.go#L451) | Khớp |
| [E2EE.Quote](service_e2ee.go#L34) | `POST /api/e2ee/pc/message/quote` | 16003 | 136543 | [e2ee_router.go:458](https://github.com/kami2k1/zalo-go/blob/main/e2ee_router.go#L458) | Khớp |
| [E2EE.SendPhoto](service_e2ee.go#L38) | `POST /api/e2ee/pc/message/photo` | 16004 | 136547 | [e2ee_router.go:465](https://github.com/kami2k1/zalo-go/blob/main/e2ee_router.go#L465) | Khớp |
| [E2EE.SendFile](service_e2ee.go#L42) | `POST /api/e2ee/pc/message/file` | 16005 | 136548 | [e2ee_router.go:472](https://github.com/kami2k1/zalo-go/blob/main/e2ee_router.go#L472) | Khớp |
| [E2EE.SendContact](service_e2ee.go#L46) | `POST /api/e2ee/pc/message/contact` | 16006 | 136549 | [e2ee_router.go:479](https://github.com/kami2k1/zalo-go/blob/main/e2ee_router.go#L479) | Khớp |
| [E2EE.Undo](service_e2ee.go#L50) | `POST /api/e2ee/pc/message/undo` | 16007 | 136540,653934 | [e2ee_router.go:486](https://github.com/kami2k1/zalo-go/blob/main/e2ee_router.go#L486) | Khớp |
| [E2EE.MultiUndo](service_e2ee.go#L54) | `POST /api/e2ee/pc/message/multi_undo` | 16008 | 136541,653976 | [e2ee_router.go:493](https://github.com/kami2k1/zalo-go/blob/main/e2ee_router.go#L493) | Khớp |
| [E2EE.Delete](service_e2ee.go#L58) | `POST /api/e2ee/pc/message/delete` | 16009 | 136538,653795 | [e2ee_router.go:500](https://github.com/kami2k1/zalo-go/blob/main/e2ee_router.go#L500) | Khớp |
| [E2EE.DeleteConversation](service_e2ee.go#L62) | `POST /api/e2ee/pc/message/deleteconver` | 16010 | 136539,653851 | [e2ee_router.go:507](https://github.com/kami2k1/zalo-go/blob/main/e2ee_router.go#L507) | Khớp |
| [E2EE.SendGIF](service_e2ee.go#L66) | `POST /api/e2ee/pc/message/gif` | 16011 | 136545 | [e2ee_router.go:514](https://github.com/kami2k1/zalo-go/blob/main/e2ee_router.go#L514) | Khớp |
| [E2EE.Forward](service_e2ee.go#L70) | `POST /api/e2ee/pc/message/forward` | 16012 | 136550 | [e2ee_router.go:521](https://github.com/kami2k1/zalo-go/blob/main/e2ee_router.go#L521) | Khớp |
| [E2EE.MarkDelivered](service_e2ee.go#L74) | `POST /api/e2ee/pc/t/message/delivered` | 16200 | 136536,651107 | [e2ee_router.go:528](https://github.com/kami2k1/zalo-go/blob/main/e2ee_router.go#L528) | Khớp |
| [E2EE.MarkSeen](service_e2ee.go#L78) | `POST /api/e2ee/pc/t/message/seen` | 16201 | 136537,651139 | [e2ee_router.go:535](https://github.com/kami2k1/zalo-go/blob/main/e2ee_router.go#L535) | Khớp |
| [E2EE.GroupSendMessage](service_e2ee.go#L82) | `POST /api/e2ee/pc/group/sms` | 16100 | 136562 | [e2ee_router.go:542](https://github.com/kami2k1/zalo-go/blob/main/e2ee_router.go#L542) | Khớp |
| [E2EE.GroupSendSticker](service_e2ee.go#L86) | `POST /api/e2ee/pc/group/sticker` | 16101 | 136566 | [e2ee_router.go:549](https://github.com/kami2k1/zalo-go/blob/main/e2ee_router.go#L549) | Khớp |
| [E2EE.GroupSendLink](service_e2ee.go#L90) | `POST /api/e2ee/pc/group/link` | 16102 | 136564 | [e2ee_router.go:556](https://github.com/kami2k1/zalo-go/blob/main/e2ee_router.go#L556) | Khớp |
| [E2EE.GroupQuote](service_e2ee.go#L94) | `POST /api/e2ee/pc/group/quote` | 16103 | 136563 | [e2ee_router.go:563](https://github.com/kami2k1/zalo-go/blob/main/e2ee_router.go#L563) | Khớp |
| [E2EE.GroupSendPhoto](service_e2ee.go#L98) | `POST /api/e2ee/pc/group/photo` | 16104 | 136567 | [e2ee_router.go:570](https://github.com/kami2k1/zalo-go/blob/main/e2ee_router.go#L570) | Khớp |
| [E2EE.GroupSendFile](service_e2ee.go#L102) | `POST /api/e2ee/pc/group/file` | 16105 | 136568 | [e2ee_router.go:577](https://github.com/kami2k1/zalo-go/blob/main/e2ee_router.go#L577) | Khớp |
| [E2EE.GroupSendContact](service_e2ee.go#L106) | `POST /api/e2ee/pc/group/contact` | 16106 | 136569 | [e2ee_router.go:584](https://github.com/kami2k1/zalo-go/blob/main/e2ee_router.go#L584) | Khớp |
| [E2EE.GroupUndo](service_e2ee.go#L110) | `POST /api/e2ee/pc/group/undoMsg` | 16107 | 136559,653923 | [e2ee_router.go:591](https://github.com/kami2k1/zalo-go/blob/main/e2ee_router.go#L591) | Khớp |
| [E2EE.GroupMultiUndo](service_e2ee.go#L114) | `POST /api/e2ee/pc/group/multiUndoMsg` | 16108 | 136560,653973 | [e2ee_router.go:598](https://github.com/kami2k1/zalo-go/blob/main/e2ee_router.go#L598) | Khớp |
| [E2EE.GroupDelete](service_e2ee.go#L118) | `POST /api/e2ee/pc/group/deleteMsg` | 16109 | 136557,653823 | [e2ee_router.go:605](https://github.com/kami2k1/zalo-go/blob/main/e2ee_router.go#L605) | Khớp |
| [E2EE.GroupDeleteConversation](service_e2ee.go#L122) | `POST /api/e2ee/pc/group/deleteConv` | 16110 | 136558,653879 | [e2ee_router.go:612](https://github.com/kami2k1/zalo-go/blob/main/e2ee_router.go#L612) | Khớp |
| [E2EE.GroupMention](service_e2ee.go#L126) | `POST /api/e2ee/pc/group/mention` | 16111 | 136561 | [e2ee_router.go:619](https://github.com/kami2k1/zalo-go/blob/main/e2ee_router.go#L619) | Khớp |
| [E2EE.GroupForward](service_e2ee.go#L130) | `POST /api/e2ee/pc/group/forward` | 16112 | 136570 | [e2ee_router.go:626](https://github.com/kami2k1/zalo-go/blob/main/e2ee_router.go#L626) | Khớp |
| [E2EE.GroupSendGIF](service_e2ee.go#L134) | `POST /api/e2ee/pc/group/gif` | 16113 | 136565 | [e2ee_router.go:633](https://github.com/kami2k1/zalo-go/blob/main/e2ee_router.go#L633) | Khớp |
| [E2EE.GroupMarkDelivered](service_e2ee.go#L138) | `POST /api/e2ee/pc/t/group/delivered` | 16203 | 136555,651112 | [e2ee_router.go:640](https://github.com/kami2k1/zalo-go/blob/main/e2ee_router.go#L640) | Khớp |
| [E2EE.GroupMarkSeen](service_e2ee.go#L142) | `POST /api/e2ee/pc/t/group/seen` | 16204 | 136556,651187 | [e2ee_router.go:647](https://github.com/kami2k1/zalo-go/blob/main/e2ee_router.go#L647) | Khớp |

## `service_file.go`

| Hàm core | HTTP và đường dẫn | Mã lệnh | Dòng JS | zalo-go | Đối chiếu |
|---|---|---|---|---|---|
| [File.UploadPhoto](service_file.go#L164) | `POST /api/group/upload/photo` | 12652 | 136621,215254 | Qua `File.SendPhoto` | Khớp |
| [File.UploadPhoto](service_file.go#L164) | `POST /api/message/upload/photo` | 12651 | 136621,215256 | Qua `File.SendPhoto` | Khớp |
| [File.UploadPhotoZCloud](service_file.go#L168) | `POST /api/group/zcloud-upload/photo` | 12672 | 136626,215245 | — | Khớp |
| [File.UploadPhotoZCloud](service_file.go#L168) | `POST /api/message/zcloud-upload/photo` | 12671 | 136626,215247 | — | Khớp |
| [File.UploadPhotoOriginal](service_file.go#L172) | `POST /api/group/photo_original/upload` | 11820 | 136604,215261 | [attachment.go:475](https://github.com/kami2k1/zalo-go/blob/main/attachment.go#L475) | Khớp |
| [File.UploadPhotoOriginal](service_file.go#L172) | `POST /api/message/photo_original/upload` | 11772 | 136605,215263 | [attachment.go:475](https://github.com/kami2k1/zalo-go/blob/main/attachment.go#L475) | Khớp |
| [File.SendPhotoOriginal](service_file.go#L312) | `POST /api/message/photo_original/send` | 11773 | 136597,653557 | [attachment.go:359](https://github.com/kami2k1/zalo-go/blob/main/attachment.go#L359), [attachment.go:494](https://github.com/kami2k1/zalo-go/blob/main/attachment.go#L494) | Khớp |
| [File.SendPhotoOriginal](service_file.go#L315) | `POST /api/group/photo_original/send` | 11826 | 136596,653556 | [attachment.go:359](https://github.com/kami2k1/zalo-go/blob/main/attachment.go#L359), [attachment.go:494](https://github.com/kami2k1/zalo-go/blob/main/attachment.go#L494) | Khớp |
| [File.SendPhotoDirect](service_file.go#L393) | `POST /api/message/photo` | 11152 | 136579,652129 | [attachment.go:314](https://github.com/kami2k1/zalo-go/blob/main/attachment.go#L314), [attachment.go:500](https://github.com/kami2k1/zalo-go/blob/main/attachment.go#L500), [paste.go:256](https://github.com/kami2k1/zalo-go/blob/main/paste.go#L256), [quick_msg_photo.go:60](https://github.com/kami2k1/zalo-go/blob/main/quick_msg_photo.go#L60) | Khớp |
| [File.SendPhotoDirect](service_file.go#L396) | `POST /api/group/sendpt` | 11164 | 136578,652124 | [attachment.go:314](https://github.com/kami2k1/zalo-go/blob/main/attachment.go#L314), [attachment.go:500](https://github.com/kami2k1/zalo-go/blob/main/attachment.go#L500), [paste.go:256](https://github.com/kami2k1/zalo-go/blob/main/paste.go#L256), [quick_msg_photo.go:60](https://github.com/kami2k1/zalo-go/blob/main/quick_msg_photo.go#L60) | Khớp |
| [File.SendPhotoURL](service_file.go#L456) | `POST /api/message/photo_url` | 11775 | 136581,652240 | [attachment.go:336](https://github.com/kami2k1/zalo-go/blob/main/attachment.go#L336) | Khớp |
| [File.SendPhotoURL](service_file.go#L459) | `POST /api/group/photo_url` | 11830 | 136580,652236 | [attachment.go:336](https://github.com/kami2k1/zalo-go/blob/main/attachment.go#L336) | Khớp |
| [File.UploadThumb](service_file.go#L485) | `POST /api/message/upthumb` | 11293 | 136574,650843 | — | Khớp |
| [File.UploadAsyncChunk](service_file.go#L500) | `POST /api/group/asyncfile/upload` | 13000 | 136607,215278 | [attachment.go:507](https://github.com/kami2k1/zalo-go/blob/main/attachment.go#L507) | Khớp |
| [File.UploadAsyncChunk](service_file.go#L500) | `POST /api/message/asyncfile/upload` | 11776 | 136608,215279 | [attachment.go:507](https://github.com/kami2k1/zalo-go/blob/main/attachment.go#L507) | Khớp |
| [File.SendAsyncFile](service_file.go#L565) | `POST /api/group/asyncfile/msg` | 13001 | 136594,653464 | [attachment.go:522](https://github.com/kami2k1/zalo-go/blob/main/attachment.go#L522) | Khớp |
| [File.SendAsyncFile](service_file.go#L565) | `POST /api/message/asyncfile/msg` | 11777 | 136595,653465 | [attachment.go:522](https://github.com/kami2k1/zalo-go/blob/main/attachment.go#L522) | Khớp |
| [File.SendFile](service_file.go#L578) | `POST /api/message/sharefile_full` | 11146 | 136588,652174 | [attachment.go:535](https://github.com/kami2k1/zalo-go/blob/main/attachment.go#L535) | Khớp |
| [File.SendFile](service_file.go#L581) | `POST /api/group/sharefile_full` | 11191 | 136589,652180 | [attachment.go:535](https://github.com/kami2k1/zalo-go/blob/main/attachment.go#L535) | Khớp |
| [File.SendFile](service_file.go#L604) | `POST /api/group/sharefile_full` | 11191 | 136589,652180 | [attachment.go:535](https://github.com/kami2k1/zalo-go/blob/main/attachment.go#L535) | Khớp |
| [File.SendFile](service_file.go#L604) | `POST /api/message/sharefile_full` | 11146 | 136588,652174 | [attachment.go:535](https://github.com/kami2k1/zalo-go/blob/main/attachment.go#L535) | Khớp |
| [File.ShareFile](service_file.go#L608) | `POST /api/group/sharefile` | 11190 | 136591 | [attachment.go:394](https://github.com/kami2k1/zalo-go/blob/main/attachment.go#L394) | Chưa rõ HTTP |
| [File.ShareFile](service_file.go#L608) | `POST /api/message/sharefile` | 11145 | 136590 | [attachment.go:394](https://github.com/kami2k1/zalo-go/blob/main/attachment.go#L394) | Chưa rõ HTTP |
| [File.UploadVideo](service_file.go#L668) | `POST /api/group/video/file/upload` | 12061 | 136609,215287 | Qua `File.SendVideo` | Khớp |
| [File.UploadVideo](service_file.go#L668) | `POST /api/message/video/file/upload` | 12058 | 136610,215288 | Qua `File.SendVideo` | Khớp |
| [File.SendVideo](service_file.go#L753) | `POST /api/message/forward` | 11199 | 136576,651994 | [attachment.go:442](https://github.com/kami2k1/zalo-go/blob/main/attachment.go#L442) | Khớp |
| [File.SendVideo](service_file.go#L756) | `POST /api/group/forward` | 11818 | 136575,651990 | [attachment.go:442](https://github.com/kami2k1/zalo-go/blob/main/attachment.go#L442) | Khớp |
| [File.UploadVideoThumb](service_file.go#L783) | `POST /api/group/video/thumb/upload` | 12062 | 136611,215296 | Qua `File.SendVideo` | Khớp |
| [File.UploadVideoThumb](service_file.go#L783) | `POST /api/message/video/thumb/upload` | 12059 | 136612,215297 | Qua `File.SendVideo` | Khớp |
| [File.UploadVoice](service_file.go#L800) | `POST /api/group/voice/upload` | 12063 | 136613,215305 | — | Khớp |
| [File.UploadVoice](service_file.go#L800) | `POST /api/message/voice/upload` | 12060 | 136614,215306 | — | Khớp |
| [File.SendVoice](service_file.go#L875) | `POST /api/message/forward` | 11199 | 136576,651994 | — | Khớp |
| [File.SendVoice](service_file.go#L878) | `POST /api/group/forward` | 11818 | 136575,651990 | — | Khớp |
| [File.ListMediaStore](service_file.go#L933) | `GET /api/mediastore/list` | 11841 | 136763,650656 | Qua `File.ListConversationMedia` | Khớp |
| [File.PreviewMediaStore](service_file.go#L962) | `POST /api/mediastore/preview` | 11843 | 136763,650677 | [library.go:881](https://github.com/kami2k1/zalo-go/blob/main/library.go#L881) | Khớp |
| [File.RemoveMediaStore](service_file.go#L980) | `POST /api/mediastore/remove` | 11842 | 136763,650692 | [library_remove.go:95](https://github.com/kami2k1/zalo-go/blob/main/library_remove.go#L95) | Khớp |
| [File.ListOneOneMedia](service_file.go#L995) | `GET /api/media/oneone/list` | 12220 | 136768,650655 | Qua `File.ListConversationMedia` | Khớp |
| [File.PreviewOneOneMedia](service_file.go#L1010) | `POST /api/media/oneone/preview` | 12221 | 136768,650676 | [library.go:879](https://github.com/kami2k1/zalo-go/blob/main/library.go#L879) | Khớp |
| [File.RemoveOneOneMedia](service_file.go#L1028) | `POST /api/media/oneone/remove` | 12222 | 136768,650691 | [library_remove.go:93](https://github.com/kami2k1/zalo-go/blob/main/library_remove.go#L93) | Khớp |

## `service_friend.go`

| Hàm core | HTTP và đường dẫn | Mã lệnh | Dòng JS | zalo-go | Đối chiếu |
|---|---|---|---|---|---|
| [Friend.GetProfile](service_friend.go#L80) | `GET /api/friend/profile/get` | 11420 | 136643,651389 | [contact_center.go:238](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L238), [links.go:750](https://github.com/kami2k1/zalo-go/blob/main/links.go#L750), [social_service.go:882](https://github.com/kami2k1/zalo-go/blob/main/social_service.go#L882) | Khớp |
| [Friend.MultiGetProfiles](service_friend.go#L109) | `GET /api/friend/profile/multiget` | 11440 | 136645,651405 | [contact_center.go:2259](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L2259) | Khớp |
| [Friend.MultiGetContexts](service_friend.go#L124) | `POST /api/friend/context/multiget` | 11442 | 136629,650570 | [contact_center.go:2319](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L2319) | Khớp |
| [Friend.SearchByUsername](service_friend.go#L142) | `GET /api/friend/search/by-user-name` | 10004 | 136644,651397 | [contact_center.go:236](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L236), [links.go:757](https://github.com/kami2k1/zalo-go/blob/main/links.go#L757), [social_service.go:880](https://github.com/kami2k1/zalo-go/blob/main/social_service.go#L880) | Khớp |
| [Friend.SendRequest](service_friend.go#L180) | `POST /api/friend/sendreq` | 11424 | 136630,651243 | [contact_center.go:40](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L40), [right_panel.go:3606](https://github.com/kami2k1/zalo-go/blob/main/right_panel.go#L3606), [social_service.go:900](https://github.com/kami2k1/zalo-go/blob/main/social_service.go#L900) | Khớp |
| [Friend.Accept](service_friend.go#L201) | `POST /api/friend/accept` | 11427 | 136632,651254 | [community.go:180](https://github.com/kami2k1/zalo-go/blob/main/community.go#L180), [contact_center.go:689](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L689), [social.go:2182](https://github.com/kami2k1/zalo-go/blob/main/social.go#L2182), [timeline.go:3540](https://github.com/kami2k1/zalo-go/blob/main/timeline.go#L3540) | Khớp |
| [Friend.Reject](service_friend.go#L215) | `POST /api/friend/reject` | 11428 | 136633,651259 | [community.go:185](https://github.com/kami2k1/zalo-go/blob/main/community.go#L185), [contact_center.go:713](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L713), [social.go:2220](https://github.com/kami2k1/zalo-go/blob/main/social.go#L2220) | Khớp |
| [Friend.UndoRequest](service_friend.go#L229) | `POST /api/friend/undo` | 11441 | 136634,651263 | [community.go:187](https://github.com/kami2k1/zalo-go/blob/main/community.go#L187), [contact_center.go:730](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L730), [social_service.go:907](https://github.com/kami2k1/zalo-go/blob/main/social_service.go#L907), [timeline.go:3575](https://github.com/kami2k1/zalo-go/blob/main/timeline.go#L3575) | Khớp |
| [Friend.GetRequestStatus](service_friend.go#L240) | `GET /api/friend/reqstatus` | 11430 | 136635,651269 | [contact_center.go:266](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L266) | Khớp |
| [Friend.ListSentRequests](service_friend.go#L254) | `GET /api/friend/requested/list` | 12203 | 136648,651288 | [community.go:243](https://github.com/kami2k1/zalo-go/blob/main/community.go#L243), [contact_center.go:752](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L752) | Khớp |
| [Friend.Remove](service_friend.go#L271) | `POST /api/friend/remove` | 11423 | 136631,651249 | [actions.go:2955](https://github.com/kami2k1/zalo-go/blob/main/actions.go#L2955), [contact_center.go:3882](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L3882), [social_service.go:928](https://github.com/kami2k1/zalo-go/blob/main/social_service.go#L928) | Khớp |
| [Friend.UpdateCloseFriend](service_friend.go#L286) | `POST /api/friend/closefr/update` | 11421 | 136646,651417 | [contact_center.go:1344](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L1344), [social_service.go:935](https://github.com/kami2k1/zalo-go/blob/main/social_service.go#L935) | Khớp |
| [Friend.GetRelatedGroups](service_friend.go#L301) | `POST /api/friend/group/related` | 11439 | 136636,651274 | [contact_center.go:1639](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L1639), [profiles.go:1956](https://github.com/kami2k1/zalo-go/blob/main/profiles.go#L1956), [right_panel.go:1431](https://github.com/kami2k1/zalo-go/blob/main/right_panel.go#L1431), [right_panel.go:1929](https://github.com/kami2k1/zalo-go/blob/main/right_panel.go#L1929), [social_service.go:1072](https://github.com/kami2k1/zalo-go/blob/main/social_service.go#L1072), [social_service.go:964](https://github.com/kami2k1/zalo-go/blob/main/social_service.go#L964) | Khớp |
| [Friend.ListRecommendsV2](service_friend.go#L315) | `GET /api/friend/recommendsv2/list` | 11437 | 136638,651283 | [community.go:240](https://github.com/kami2k1/zalo-go/blob/main/community.go#L240), [contact_center.go:751](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L751) | Khớp |
| [Friend.RemoveRecommend](service_friend.go#L329) | `POST /api/friend/recommends/remove` | 11432 | 136637,651279 | [contact_center.go:742](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L742) | Khớp |
| [Friend.RemoveRecommendV2](service_friend.go#L344) | `POST /api/friend/recommendsv2/remove` | 11438 | 136639,651294 | [community.go:177](https://github.com/kami2k1/zalo-go/blob/main/community.go#L177), [contact_center.go:741](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L741) | Khớp |
| [Friend.ReadRequests](service_friend.go#L355) | `POST /api/friend/recommendsv2/read-requests` | 12232 | 136652,651308 | [contact_center.go:805](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L805) | Khớp |
| [Friend.ReadContactTab](service_friend.go#L366) | `POST /api/friend/read-contact-tab` | 12231 | 136651,651299 | [contact_center.go:806](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L806) | Khớp |
| [Friend.GetLastReadContactTab](service_friend.go#L377) | `GET /api/friend/last-read-contact-tab` | 12230 | 136650,651303 | [contact_center.go:2206](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L2206) | Khớp |
| [Friend.Block](service_friend.go#L391) | `POST /api/friend/block` | 11422 | 136640,651327 | [contact_center.go:1082](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L1082), [social_service.go:914](https://github.com/kami2k1/zalo-go/blob/main/social_service.go#L914) | Khớp |
| [Friend.Unblock](service_friend.go#L402) | `POST /api/friend/unblock` | 11433 | 136641,651331 | [community.go:189](https://github.com/kami2k1/zalo-go/blob/main/community.go#L189), [contact_center.go:1101](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L1101), [settings_modal.go:2710](https://github.com/kami2k1/zalo-go/blob/main/settings_modal.go#L2710), [social_service.go:921](https://github.com/kami2k1/zalo-go/blob/main/social_service.go#L921) | Khớp |
| [Friend.ListBlockedV2](service_friend.go#L424) | `GET /api/friend/blocklistv2` | 11429 | 136642,651373 | [community.go:246](https://github.com/kami2k1/zalo-go/blob/main/community.go#L246), [contact_center.go:1025](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L1025), [settings_modal.go:1363](https://github.com/kami2k1/zalo-go/blob/main/settings_modal.go#L1363) | Khớp |
| [Friend.BlockFeed](service_friend.go#L442) | `POST /api/friend/feed/block` | 12204 | 136649,654755 | [contact_center.go:2239](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L2239) | Khớp |
| [Friend.MultiGetQR](service_friend.go#L453) | `POST /api/friend/mget-qr` | 12128 | 136647,654603 | [contact_center.go:2360](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L2360) | Khớp |
| [Friend.GetLANStatus](service_friend.go#L467) | `GET /api/lan/status` | 12264 | 136967,653407 | — | Khớp |
| [Friend.ListLANFriends](service_friend.go#L481) | `GET /api/lan/friends` | 12260 | 136968,653393 | — | Khớp |
| [Friend.SubmitLAN](service_friend.go#L495) | `POST /api/lan/submit` | 12263 | 136969,653411 | — | Khớp |
| [Friend.LeaveLAN](service_friend.go#L509) | `GET /api/lan/leave` | 12262 | 136970,653402 | — | Khớp |
| [Friend.SameMACsNearby](service_friend.go#L534) | `POST /api/lan/samemacs` | 12261 | 136971,653397 | — | Khớp |

## `service_group.go`

| Hàm core | HTTP và đường dẫn | Mã lệnh | Dòng JS | zalo-go | Đối chiếu |
|---|---|---|---|---|---|
| [Group.SendText](service_group.go#L278) | `POST /api/group/sendmsg` | 11163 | 136679,651701 | [sync.go:2904](https://github.com/kami2k1/zalo-go/blob/main/sync.go#L2904) | Khớp |
| [Group.Quote](service_group.go#L359) | `POST /api/group/quote` | 11197 | 136681,651816 | [sync.go:2900](https://github.com/kami2k1/zalo-go/blob/main/sync.go#L2900) | Khớp |
| [Group.Mention](service_group.go#L411) | `POST /api/group/mention` | 11198 | 136682,651874 | [sync.go:2902](https://github.com/kami2k1/zalo-go/blob/main/sync.go#L2902) | Khớp |
| [Group.SendLink](service_group.go#L458) | `POST /api/group/sendlink` | 11193 | 136680,651848 | [catalog.go:884](https://github.com/kami2k1/zalo-go/blob/main/catalog.go#L884), [links.go:154](https://github.com/kami2k1/zalo-go/blob/main/links.go#L154) | Khớp |
| [Group.SendSticker](service_group.go#L489) | `POST /api/group/sticker` | 11165 | 136684,652062 | [stickers.go:7904](https://github.com/kami2k1/zalo-go/blob/main/stickers.go#L7904) | Khớp |
| [Group.SendGIF](service_group.go#L518) | `POST /api/group/gif` | 11194 | 136585,650962 | [gif_picker.go:2211](https://github.com/kami2k1/zalo-go/blob/main/gif_picker.go#L2211) | Khớp |
| [Group.SendContact](service_group.go#L548) | `POST /api/group/contact` | 11827 | 136683,651891 | [forward_wire.go:69](https://github.com/kami2k1/zalo-go/blob/main/forward_wire.go#L69), [sync.go:2852](https://github.com/kami2k1/zalo-go/blob/main/sync.go#L2852) | Khớp |
| [Group.Forward](service_group.go#L596) | `POST /api/group/forward` | 11818 | 136575,651990 | [forward_wire.go:84](https://github.com/kami2k1/zalo-go/blob/main/forward_wire.go#L84) | Khớp |
| [Group.MultiForward](service_group.go#L642) | `POST /api/group/mforward` | 12442 | 136577,652018 | [forward_wire.go:57](https://github.com/kami2k1/zalo-go/blob/main/forward_wire.go#L57) | Khớp |
| [Group.Undo](service_group.go#L668) | `POST /api/group/undomsg` | 11192 | 136698,653897 | [sync.go:2839](https://github.com/kami2k1/zalo-go/blob/main/sync.go#L2839) | Khớp |
| [Group.MultiUndo](service_group.go#L693) | `POST /api/group/multi_undomsg` | 12116 | 136699,653949 | [sync.go:2812](https://github.com/kami2k1/zalo-go/blob/main/sync.go#L2812) | Khớp |
| [Group.DeleteMsg](service_group.go#L730) | `POST /api/group/deletemsg` | 11834 | 136696,653809 | [actions.go:3667](https://github.com/kami2k1/zalo-go/blob/main/actions.go#L3667), [sync.go:2788](https://github.com/kami2k1/zalo-go/blob/main/sync.go#L2788) | Khớp |
| [Group.MarkDelivered](service_group.go#L800) | `POST /api/group/delivered` | 11166 | 136670,651153 | [outbound_activity.go:778](https://github.com/kami2k1/zalo-go/blob/main/outbound_activity.go#L778) | Khớp |
| [Group.MarkDeliveredV2](service_group.go#L819) | `POST /api/group/deliveredv2` | 12119 | 136671,651160 | [outbound_activity.go:752](https://github.com/kami2k1/zalo-go/blob/main/outbound_activity.go#L752) | Khớp |
| [Group.MarkSeen](service_group.go#L837) | `POST /api/group/seen` | 11167 | 136672,651166 | [outbound_activity.go:776](https://github.com/kami2k1/zalo-go/blob/main/outbound_activity.go#L776) | Khớp |
| [Group.MarkSeenV2](service_group.go#L856) | `POST /api/group/seenv2` | 12124 | 136673,651173 | [outbound_activity.go:750](https://github.com/kami2k1/zalo-go/blob/main/outbound_activity.go#L750) | Khớp |
| [Group.Typing](service_group.go#L874) | `POST /api/group/typing` | 11196 | 136693,652086,652101 | [outbound_activity.go:554](https://github.com/kami2k1/zalo-go/blob/main/outbound_activity.go#L554), [sync.go:2748](https://github.com/kami2k1/zalo-go/blob/main/sync.go#L2748) | Khớp |
| [Group.React](service_group.go#L919) | `POST /api/group/reaction` | 12411 | 136935,651745 | [sync.go:2834](https://github.com/kami2k1/zalo-go/blob/main/sync.go#L2834) | Khớp |
| [Group.ReactDelivered](service_group.go#L941) | `POST /api/group/react_delivered` | 12424 | 136932,651228 | [reaction_activity.go:266](https://github.com/kami2k1/zalo-go/blob/main/reaction_activity.go#L266) | Khớp |
| [Group.ReactSeen](service_group.go#L963) | `POST /api/group/react_seen` | 12449 | 136933,651730 | [reaction_activity.go:228](https://github.com/kami2k1/zalo-go/blob/main/reaction_activity.go#L228) | Khớp |
| [Group.GetHistory](service_group.go#L1028) | `GET /api/group/history` | 11240 | 136694,653438 | [chooser.go:210](https://github.com/kami2k1/zalo-go/blob/main/chooser.go#L210), [shared_board.go:2551](https://github.com/kami2k1/zalo-go/blob/main/shared_board.go#L2551) | Khớp |
| [Group.ListV3](service_group.go#L1049) | `GET /api/group/getlg/v3` | 11161 | 136656,650529 | [directory.go:212](https://github.com/kami2k1/zalo-go/blob/main/directory.go#L212) | Khớp |
| [Group.ListV4](service_group.go#L1063) | `GET /api/group/getlg/v4` | 12027 | 136657,650533 | [directory.go:198](https://github.com/kami2k1/zalo-go/blob/main/directory.go#L198), [transfer_identity.go:194](https://github.com/kami2k1/zalo-go/blob/main/transfer_identity.go#L194), [transfer_v1_identity.go:33](https://github.com/kami2k1/zalo-go/blob/main/transfer_v1_identity.go#L33) | Khớp |
| [Group.ListE2EE](service_group.go#L1077) | `GET /api/group/getlg/e2ee` | 12146 | 136705,650537 | [e2ee_router.go:709](https://github.com/kami2k1/zalo-go/blob/main/e2ee_router.go#L709) | Khớp |
| [Group.GetInfoPage](service_group.go#L1110) | `GET /api/group/getgi/v2` | 11162 | 136659,650561 | [group_leave.go:165](https://github.com/kami2k1/zalo-go/blob/main/group_leave.go#L165) | Khớp |
| [Group.GetMultiInfo](service_group.go#L1152) | `POST /api/group/getmg` | 12604 | 136700,654141 | [contact_center.go:1666](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L1666), [directory.go:295](https://github.com/kami2k1/zalo-go/blob/main/directory.go#L295) | Khớp |
| [Group.GetMultiInfoV2](service_group.go#L1170) | `POST /api/group/getmg-v2` | 12028 | 136658,650541 | [contact_center.go:1662](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L1662), [directory.go:291](https://github.com/kami2k1/zalo-go/blob/main/directory.go#L291), [transfer_identity.go:233](https://github.com/kami2k1/zalo-go/blob/main/transfer_identity.go#L233) | Khớp |
| [Group.GetUserContexts](service_group.go#L1184) | `POST /api/group/userctx/multiget` | 12607 | 136660,650565 | [group_admin.go:2159](https://github.com/kami2k1/zalo-go/blob/main/group_admin.go#L2159) | Khớp |
| [Group.Create](service_group.go#L1216) | `GET /api/group/create/v2` | 12443 | 136669,650735 | [group_admin.go:1321](https://github.com/kami2k1/zalo-go/blob/main/group_admin.go#L1321), [social_service.go:1137](https://github.com/kami2k1/zalo-go/blob/main/social_service.go#L1137) | Khớp |
| [Group.UpdateInfo](service_group.go#L1251) | `POST /api/group/updateinfo` | 11188 | 136674,651427 | [social_service.go:1114](https://github.com/kami2k1/zalo-go/blob/main/social_service.go#L1114) | Khớp |
| [Group.UpdateSetting](service_group.go#L1277) | `GET /api/group/setting/update` | 11816 | 136661,650583 | [group_admin.go:733](https://github.com/kami2k1/zalo-go/blob/main/group_admin.go#L733) | Khớp |
| [Group.UpdateAvatar](service_group.go#L1305) | `POST /api/group/upavatar` | 11195 | 136593,652315 | [account_tools.go:79](https://github.com/kami2k1/zalo-go/blob/main/account_tools.go#L79) | Khớp |
| [Group.InviteWithResult](service_group.go#L1345) | `POST /api/group/invite/v2` | 12444 | 136677,651448 | Qua `Group.Invite` | Khớp |
| [Group.MultiInvite](service_group.go#L1372) | `GET /api/group/invite/multi` | 12605 | 136701,654154 | [group_admin.go:2411](https://github.com/kami2k1/zalo-go/blob/main/group_admin.go#L2411), [social_service.go:1098](https://github.com/kami2k1/zalo-go/blob/main/social_service.go#L1098) | Khớp |
| [Group.KickWithResult](service_group.go#L1401) | `POST /api/group/kickout` | 11187 | 136675,651436 | Qua `Group.Kick` | Khớp |
| [Group.MultiKick](service_group.go#L1424) | `GET /api/group/kickout/multi` | 12606 | 136702,654164 | [group_admin.go:2474](https://github.com/kami2k1/zalo-go/blob/main/group_admin.go#L2474) | Khớp |
| [Group.Leave](service_group.go#L1453) | `POST /api/group/leave` | 11189 | 136667,651459 | [group_admin.go:2260](https://github.com/kami2k1/zalo-go/blob/main/group_admin.go#L2260), [group_leave.go:387](https://github.com/kami2k1/zalo-go/blob/main/group_leave.go#L387) | Khớp |
| [Group.Disperse](service_group.go#L1468) | `POST /api/group/disperse` | 11832 | 136678,651466 | [group_admin.go:2368](https://github.com/kami2k1/zalo-go/blob/main/group_admin.go#L2368) | Khớp |
| [Group.ChangeOwner](service_group.go#L1490) | `POST /api/group/change-owner` | 10063 | 136704,654320 | [group_admin.go:1708](https://github.com/kami2k1/zalo-go/blob/main/group_admin.go#L1708) | Khớp |
| [Group.AddAdminsWithResult](service_group.go#L1516) | `GET /api/group/admins/add` | 11814 | 136662,650589 | Qua `Group.AddAdmins` | Khớp |
| [Group.RemoveAdminsWithResult](service_group.go#L1545) | `GET /api/group/admins/remove` | 11815 | 136663,650595 | Qua `Group.RemoveAdmins` | Khớp |
| [Group.ListBlockedMembers](service_group.go#L1572) | `GET /api/group/blockedmems/list` | 11811 | 136664,650601 | [community.go:460](https://github.com/kami2k1/zalo-go/blob/main/community.go#L460) | Khớp |
| [Group.AddBlockedMembersWithResult](service_group.go#L1600) | `GET /api/group/blockedmems/add` | 11812 | 136665,650613 | Qua `Group.AddBlockedMembers` | Khớp |
| [Group.RemoveBlockedMembersWithResult](service_group.go#L1628) | `GET /api/group/blockedmems/remove` | 11813 | 136666,650607 | Qua `Group.RemoveBlockedMembers` | Khớp |
| [Group.ListPendingMembers](service_group.go#L1648) | `GET /api/group/pending-mems/list` | 10064 | 136691,651530 | [community.go:515](https://github.com/kami2k1/zalo-go/blob/main/community.go#L515), [group_admin.go:760](https://github.com/kami2k1/zalo-go/blob/main/group_admin.go#L760) | Khớp |
| [Group.ReviewPendingMembersWithResult](service_group.go#L1681) | `GET /api/group/pending-mems/review` | 10065 | 136692,651541 | Qua `Group.ReviewPendingMembers` | Khớp |
| [Group.Analyse](service_group.go#L1818) | `GET /api/group/analyse` | 12407 | 136695,653451 | [group_admin.go:2160](https://github.com/kami2k1/zalo-go/blob/main/group_admin.go#L2160) | Khớp |
| [Group.GetLinkDetail](service_group.go#L1836) | `GET /api/group/link/detail` | 11821 | 136686,651475 | [community.go:1198](https://github.com/kami2k1/zalo-go/blob/main/community.go#L1198), [community.go:378](https://github.com/kami2k1/zalo-go/blob/main/community.go#L378), [right_panel.go:1425](https://github.com/kami2k1/zalo-go/blob/main/right_panel.go#L1425), [right_panel.go:1797](https://github.com/kami2k1/zalo-go/blob/main/right_panel.go#L1797) | Khớp |
| [Group.ResetLink](service_group.go#L1854) | `GET /api/group/link/new` | 11822 | 136687,651486 | [group_admin.go:1974](https://github.com/kami2k1/zalo-go/blob/main/group_admin.go#L1974), [group_admin.go:1986](https://github.com/kami2k1/zalo-go/blob/main/group_admin.go#L1986) | Khớp |
| [Group.DisableLink](service_group.go#L1872) | `GET /api/group/link/disable` | 11823 | 136688,651497 | [group_admin.go:1976](https://github.com/kami2k1/zalo-go/blob/main/group_admin.go#L1976) | Khớp |
| [Group.GetInfoByLinkPage](service_group.go#L1949) | `GET /api/group/link/ginfo` | 11824 | 136689,651508 | Qua `Group.GetInfoByLink,Group.GetInfoByLinkAll` | Khớp |
| [Group.JoinByLink](service_group.go#L2020) | `GET /api/group/link/join` | 11825 | 136690,651519 | [group_admin.go:2028](https://github.com/kami2k1/zalo-go/blob/main/group_admin.go#L2028), [links.go:140](https://github.com/kami2k1/zalo-go/blob/main/links.go#L140), [links.go:743](https://github.com/kami2k1/zalo-go/blob/main/links.go#L743) | Khớp |
| [Group.ListInviteBox](service_group.go#L2055) | `GET /api/group/inv-box/list` | 12170 | 136706,651582 | [community.go:249](https://github.com/kami2k1/zalo-go/blob/main/community.go#L249), [contact_center.go:3023](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L3023) | Khớp |
| [Group.DeleteInviteBox](service_group.go#L2078) | `GET /api/group/inv-box/mdel-inv` | 12171 | 136707,651610 | [community.go:194](https://github.com/kami2k1/zalo-go/blob/main/community.go#L194), [contact_center.go:4756](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L4756) | Khớp |
| [Group.JoinInviteBox](service_group.go#L2100) | `GET /api/group/inv-box/join` | 12172 | 136708,651600 | [community.go:192](https://github.com/kami2k1/zalo-go/blob/main/community.go#L192), [contact_center.go:4717](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L4717) | Khớp |
| [Group.GetInviteBoxInfo](service_group.go#L2124) | `GET /api/group/inv-box/inv-info` | 12173 | 136709,651620 | [community.go:198](https://github.com/kami2k1/zalo-go/blob/main/community.go#L198) | Khớp |
| [Group.UpgradeCommunity](service_group.go#L2158) | `GET /api/group/upgrade/community` | 12180 | 136710,651552 | [group_admin.go:2197](https://github.com/kami2k1/zalo-go/blob/main/group_admin.go#L2197) | Khớp |
| [Group.GetCommunityQuota](service_group.go#L2183) | `GET /api/group/quota/community` | 12181 | 136711,651562 | [group_admin.go:2146](https://github.com/kami2k1/zalo-go/blob/main/group_admin.go#L2146) | Khớp |
| [Group.GetCommunityMemberQuota](service_group.go#L2206) | `GET /api/group/quota/members-comm` | 12182 | 136712,651572 | [group_admin.go:1695](https://github.com/kami2k1/zalo-go/blob/main/group_admin.go#L1695), [group_admin.go:2130](https://github.com/kami2k1/zalo-go/blob/main/group_admin.go#L2130), [group_admin.go:2152](https://github.com/kami2k1/zalo-go/blob/main/group_admin.go#L2152) | Khớp |
| [Group.RemoveTopic](service_group.go#L2227) | `POST /api/group/topic/remove` | 11829 | 136685,651471 | — | Khớp |

## `service_message.go`

| Hàm core | HTTP và đường dẫn | Mã lệnh | Dòng JS | zalo-go | Đối chiếu |
|---|---|---|---|---|---|
| [Message.SendText](service_message.go#L276) | `POST /api/message/sms` | 11151 | 136496,651704 | [sync.go:2897](https://github.com/kami2k1/zalo-go/blob/main/sync.go#L2897) | Khớp |
| [Message.Quote](service_message.go#L336) | `POST /api/message/quote` | 11771 | 136500,651785 | [sync.go:2895](https://github.com/kami2k1/zalo-go/blob/main/sync.go#L2895) | Khớp |
| [Message.SendLink](service_message.go#L380) | `POST /api/message/link` | 11286 | 136497,651853 | [catalog.go:873](https://github.com/kami2k1/zalo-go/blob/main/catalog.go#L873), [links.go:147](https://github.com/kami2k1/zalo-go/blob/main/links.go#L147) | Khớp |
| [Message.ParseLink](service_message.go#L486) | `GET /api/message/parselink` | 11285 | 136573,650746 | [links.go:109](https://github.com/kami2k1/zalo-go/blob/main/links.go#L109) | Khớp |
| [Message.RenewMediaLink](service_message.go#L574) | `POST /api/message/renewlink` | 12094 | 136584,651907 | — | Khớp |
| [Message.ScanURL](service_message.go#L598) | `POST /api/message/scanurl` | 12400 | 136603,654072 | [links.go:123](https://github.com/kami2k1/zalo-go/blob/main/links.go#L123) | Khớp |
| [Message.SendSticker](service_message.go#L634) | `POST /api/message/sticker` | 11154 | 136499,652066 | [stickers.go:7896](https://github.com/kami2k1/zalo-go/blob/main/stickers.go#L7896) | Khớp |
| [Message.SendGIF](service_message.go#L681) | `POST /api/message/gif` | 11292 | 136583,650944 | [gif_picker.go:2196](https://github.com/kami2k1/zalo-go/blob/main/gif_picker.go#L2196) | Khớp |
| [Message.SendContact](service_message.go#L708) | `POST /api/message/contact` | 11774 | 136498,651895 | [forward_wire.go:66](https://github.com/kami2k1/zalo-go/blob/main/forward_wire.go#L66), [sync.go:2850](https://github.com/kami2k1/zalo-go/blob/main/sync.go#L2850) | Khớp |
| [Message.Forward](service_message.go#L798) | `POST /api/message/forward` | 11199 | 136576,651994 | [forward_wire.go:81](https://github.com/kami2k1/zalo-go/blob/main/forward_wire.go#L81) | Khớp |
| [Message.MultiForward](service_message.go#L846) | `POST /api/message/mforward` | 12440 | 136582,652021 | [forward_wire.go:55](https://github.com/kami2k1/zalo-go/blob/main/forward_wire.go#L55) | Khớp |
| [Message.Undo](service_message.go#L868) | `POST /api/message/undo` | 11281 | 136503,653908 | [sync.go:2837](https://github.com/kami2k1/zalo-go/blob/main/sync.go#L2837) | Khớp |
| [Message.MultiUndo](service_message.go#L890) | `POST /api/message/multi_undo` | 12115 | 136504,653952 | [sync.go:2810](https://github.com/kami2k1/zalo-go/blob/main/sync.go#L2810) | Khớp |
| [Message.Delete](service_message.go#L927) | `POST /api/message/delete` | 11779 | 136501,653781 | [sync.go:2786](https://github.com/kami2k1/zalo-go/blob/main/sync.go#L2786) | Khớp |
| [Message.MarkDelivered](service_message.go#L1002) | `POST /api/message/delivered` | 11153 | 136488,651097 | [outbound_activity.go:774](https://github.com/kami2k1/zalo-go/blob/main/outbound_activity.go#L774) | Khớp |
| [Message.MarkDeliveredV2](service_message.go#L1021) | `POST /api/message/deliveredv2` | 12117 | 136489,651102 | [outbound_activity.go:748](https://github.com/kami2k1/zalo-go/blob/main/outbound_activity.go#L748) | Khớp |
| [Message.MarkSeen](service_message.go#L1039) | `POST /api/message/seen` | 11150 | 136490,651118 | [outbound_activity.go:772](https://github.com/kami2k1/zalo-go/blob/main/outbound_activity.go#L772) | Khớp |
| [Message.MarkSeenV2](service_message.go#L1078) | `POST /api/message/seenv2` | 12118 | 136491,651125 | [outbound_activity.go:746](https://github.com/kami2k1/zalo-go/blob/main/outbound_activity.go#L746) | Khớp |
| [Message.Typing](service_message.go#L1096) | `POST /api/message/typing` | 11144 | 136494,652089,652103 | [outbound_activity.go:552](https://github.com/kami2k1/zalo-go/blob/main/outbound_activity.go#L552), [sync.go:2746](https://github.com/kami2k1/zalo-go/blob/main/sync.go#L2746) | Khớp |
| [Message.GetStatus](service_message.go#L1114) | `POST /api/message/getStatusMsg` | 12016 | 136506,654306 | [message_info_status.go:104](https://github.com/kami2k1/zalo-go/blob/main/message_info_status.go#L104), [sync.go:2725](https://github.com/kami2k1/zalo-go/blob/main/sync.go#L2725), [sync.go:2753](https://github.com/kami2k1/zalo-go/blob/main/sync.go#L2753) | Khớp |
| [Message.FetchImportant](service_message.go#L1138) | `GET /api/message/fetchImportant` | 12114 | 136493,652049 | — | Khớp |
| [Message.React](service_message.go#L1181) | `POST /api/message/reaction` | 12410 | 136936,651748 | [sync.go:2832](https://github.com/kami2k1/zalo-go/blob/main/sync.go#L2832) | Khớp |
| [Message.ReactDelivered](service_message.go#L1200) | `POST /api/message/react_delivered` | 12423 | 136931,651222 | [reaction_activity.go:268](https://github.com/kami2k1/zalo-go/blob/main/reaction_activity.go#L268) | Khớp |
| [Message.ReactSeen](service_message.go#L1222) | `POST /api/message/react_seen` | 12448 | 136934,651732 | [reaction_activity.go:226](https://github.com/kami2k1/zalo-go/blob/main/reaction_activity.go#L226) | Khớp |
| [Message.GetLastSeenReact](service_message.go#L1272) | `GET /api/react/gLastSn` | 12450 | 136937,654291 | [reaction_activity.go:305](https://github.com/kami2k1/zalo-go/blob/main/reaction_activity.go#L305) | Khớp |

## `service_mobile_ids.go`

| Hàm core | HTTP và đường dẫn | Mã lệnh | Dòng JS | zalo-go | Đối chiếu |
|---|---|---|---|---|---|
| [Profile.ResolveMobileIDs](service_mobile_ids.go#L53) | `POST /api/znoise` | 12390 | 136788,137179,652608,653540 | [transfer_v1_identity.go:26](https://github.com/kami2k1/zalo-go/blob/main/transfer_v1_identity.go#L26) | Khớp |

## `service_org.go`

| Hàm core | HTTP và đường dẫn | Mã lệnh | Dòng JS | zalo-go | Đối chiếu |
|---|---|---|---|---|---|
| [Label.Get](service_org.go#L63) | `GET /api/convlabel/get` | 12161 | 136754,653302 | [labels_sync.go:727](https://github.com/kami2k1/zalo-go/blob/main/labels_sync.go#L727) | Khớp |
| [Label.Update](service_org.go#L86) | `POST /api/convlabel/update` | 12160 | 136729,136753,653295 | [labels_sync.go:1072](https://github.com/kami2k1/zalo-go/blob/main/labels_sync.go#L1072) | Khớp |
| [Label.Create](service_org.go#L127) | `POST /api/convlabel/manage/add` | 12163 | 384499,384503 | [labels_sync.go:850](https://github.com/kami2k1/zalo-go/blob/main/labels_sync.go#L850) | Khớp |
| [Label.Assign](service_org.go#L136) | `POST /api/convlabel/manage/update` | 12164 | 384500,384504 | [labels_sync.go:881](https://github.com/kami2k1/zalo-go/blob/main/labels_sync.go#L881), [labels_sync.go:918](https://github.com/kami2k1/zalo-go/blob/main/labels_sync.go#L918), [labels_sync.go:958](https://github.com/kami2k1/zalo-go/blob/main/labels_sync.go#L958) | Khớp |
| [Label.Delete](service_org.go#L148) | `POST /api/convlabel/manage/delete` | 12165 | 384501,384505 | [labels_sync.go:1038](https://github.com/kami2k1/zalo-go/blob/main/labels_sync.go#L1038) | Khớp |
| [Label.Reorder](service_org.go#L163) | `POST /api/convlabel/manage/reorder` | 12166 | 384502,384506 | [labels_sync.go:1002](https://github.com/kami2k1/zalo-go/blob/main/labels_sync.go#L1002) | Khớp |
| [Alias.List](service_org.go#L177) | `GET /api/alias/list` | 12200 | 136480,653313 | [directory.go:1191](https://github.com/kami2k1/zalo-go/blob/main/directory.go#L1191) | Khớp |
| [Alias.ListV2Page](service_org.go#L203) | `GET /api/alias/list/v2` | 12205 | 136483,653332 | Qua `Alias.ListV2` | Khớp |
| [Alias.Update](service_org.go#L218) | `GET /api/alias/update` | 12201 | 136481,653346 | [actions.go:2908](https://github.com/kami2k1/zalo-go/blob/main/actions.go#L2908), [directory.go:1307](https://github.com/kami2k1/zalo-go/blob/main/directory.go#L1307), [social_service.go:1000](https://github.com/kami2k1/zalo-go/blob/main/social_service.go#L1000) | Khớp |
| [Alias.Remove](service_org.go#L230) | `GET /api/alias/remove` | 12202 | 136482,653357 | [actions.go:2903](https://github.com/kami2k1/zalo-go/blob/main/actions.go#L2903), [directory.go:1330](https://github.com/kami2k1/zalo-go/blob/main/directory.go#L1330), [social_service.go:998](https://github.com/kami2k1/zalo-go/blob/main/social_service.go#L998) | Khớp |
| [QuickMsg.List](service_org.go#L246) | `GET /api/quickmessage/list` | 12025 | 136819,654475 | [account_tools.go:1587](https://github.com/kami2k1/zalo-go/blob/main/account_tools.go#L1587), [account_tools.go:1785](https://github.com/kami2k1/zalo-go/blob/main/account_tools.go#L1785) | Khớp |
| [QuickMsg.Create](service_org.go#L262) | `GET /api/quickmessage/create` | 12029 | 136820,654488 | [account_tools.go:1763](https://github.com/kami2k1/zalo-go/blob/main/account_tools.go#L1763) | Khớp |
| [QuickMsg.Update](service_org.go#L278) | `GET /api/quickmessage/update` | 12026 | 136821,654495 | [account_tools.go:1765](https://github.com/kami2k1/zalo-go/blob/main/account_tools.go#L1765) | Khớp |
| [QuickMsg.Delete](service_org.go#L292) | `GET /api/quickmessage/delete` | 12032 | 136822,654502 | [account_tools.go:1841](https://github.com/kami2k1/zalo-go/blob/main/account_tools.go#L1841) | Khớp |
| [AutoReply.List](service_org.go#L311) | `GET /api/autoreply/list` | 12048 | 136994,654389 | [auto_reply.go:610](https://github.com/kami2k1/zalo-go/blob/main/auto_reply.go#L610), [biz_popovers.go:948](https://github.com/kami2k1/zalo-go/blob/main/biz_popovers.go#L948) | Khớp |
| [AutoReply.Create](service_org.go#L343) | `POST /api/autoreply/create` | 12049 | 136995,654419 | [auto_reply.go:848](https://github.com/kami2k1/zalo-go/blob/main/auto_reply.go#L848), [biz_popovers.go:1931](https://github.com/kami2k1/zalo-go/blob/main/biz_popovers.go#L1931) | Khớp |
| [AutoReply.Update](service_org.go#L376) | `POST /api/autoreply/update` | 12050 | 136996,654451 | [auto_reply.go:653](https://github.com/kami2k1/zalo-go/blob/main/auto_reply.go#L653), [auto_reply.go:851](https://github.com/kami2k1/zalo-go/blob/main/auto_reply.go#L851), [biz_popovers.go:1613](https://github.com/kami2k1/zalo-go/blob/main/biz_popovers.go#L1613), [biz_popovers.go:1933](https://github.com/kami2k1/zalo-go/blob/main/biz_popovers.go#L1933) | Khớp |
| [AutoReply.Delete](service_org.go#L394) | `POST /api/autoreply/delete` | 12051 | 136997,654464 | [auto_reply.go:664](https://github.com/kami2k1/zalo-go/blob/main/auto_reply.go#L664), [biz_popovers.go:1647](https://github.com/kami2k1/zalo-go/blob/main/biz_popovers.go#L1647) | Khớp |

## `service_profile.go`

| Hàm core | HTTP và đường dẫn | Mã lệnh | Dòng JS | zalo-go | Đối chiếu |
|---|---|---|---|---|---|
| [Profile.GetMe](service_profile.go#L66) | `GET /api/social/profile/me-v2` | 11139 | 136802,654626 | [profiles.go:66](https://github.com/kami2k1/zalo-go/blob/main/profiles.go#L66), [sender_profiles.go:782](https://github.com/kami2k1/zalo-go/blob/main/sender_profiles.go#L782), [social_service.go:937](https://github.com/kami2k1/zalo-go/blob/main/social_service.go#L937) | Khớp |
| [Profile.Update](service_profile.go#L126) | `POST /api/social/profile/update` | 12075 | 136803,654632 | [contact_center.go:2155](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L2155), [social_service.go:982](https://github.com/kami2k1/zalo-go/blob/main/social_service.go#L982) | Khớp |
| [Profile.UploadAvatar](service_profile.go#L158) | `POST /api/profile/upavatar` | 11819 | 136592,652300 | [account_tools.go:81](https://github.com/kami2k1/zalo-go/blob/main/account_tools.go#L81), [social_service.go:1058](https://github.com/kami2k1/zalo-go/blob/main/social_service.go#L1058) | Khớp |
| [Profile.GetAvatar](service_profile.go#L176) | `GET /api/social/profile/avatar` | 11860 | 136780,650700 | [sender_profiles.go:285](https://github.com/kami2k1/zalo-go/blob/main/sender_profiles.go#L285) | Khớp |
| [Profile.GetAvatarURL](service_profile.go#L195) | `POST /api/social/profile/avatar-url` | 12153 | 136781,654722 | [sender_profiles.go:274](https://github.com/kami2k1/zalo-go/blob/main/sender_profiles.go#L274) | Khớp |
| [Profile.ListAvatars](service_profile.go#L216) | `GET /api/social/avatar-list` | 12451 | 136809 | [contact_center.go:2166](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L2166), [social_service.go:1008](https://github.com/kami2k1/zalo-go/blob/main/social_service.go#L1008) | Khớp |
| [Profile.DeleteAvatars](service_profile.go#L239) | `GET /api/social/del-avatars` | 12452 | 136810 | [contact_center.go:2187](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L2187), [social_service.go:1039](https://github.com/kami2k1/zalo-go/blob/main/social_service.go#L1039) | Khớp |
| [Profile.ReuseAvatar](service_profile.go#L257) | `GET /api/social/reuse-avatar` | 12453 | 136811 | [contact_center.go:2183](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L2183), [social_service.go:1025](https://github.com/kami2k1/zalo-go/blob/main/social_service.go#L1025) | Khớp |
| [Profile.SetStatus](service_profile.go#L271) | `POST /api/social/profile/status` | 11291 | 136784,651422 | [social_service.go:989](https://github.com/kami2k1/zalo-go/blob/main/social_service.go#L989) | Khớp |
| [Profile.SetMode](service_profile.go#L282) | `GET /api/social/profile/mode` | 11865 | 136795,653377 | [contact_center.go:2076](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L2076) | Khớp |
| [Profile.GetExtraFor](service_profile.go#L304) | `GET /api/social/profile/extra` | 11864 | 136794,653367 | [friend_start.go:104](https://github.com/kami2k1/zalo-go/blob/main/friend_start.go#L104) | Khớp |
| [Profile.UpdateLanguage](service_profile.go#L318) | `GET /api/social/profile/updatelang` | 11289 | 136792,652895 | [desktop.go:2833](https://github.com/kami2k1/zalo-go/blob/main/desktop.go#L2833) | Khớp |
| [Profile.PingWithStatus](service_profile.go#L346) | `GET /api/social/profile/ping` | 11142 | 136796,654096 | Qua `Profile.PingActive` | Khớp |
| [Profile.Deactive](service_profile.go#L376) | `GET /api/social/profile/deactive` | 11143 | 136797,654106,654116 | — | Khớp |
| [Profile.DeactiveWithStatus](service_profile.go#L396) | `GET /api/social/profile/deactive` | 11143 | 136797,654106,654116 | Qua `Profile.DeactiveV2` | Khớp |
| [Profile.GetLastOnline](service_profile.go#L410) | `GET /api/social/profile/lastOnline` | 12090 | 136798,654126 | [contact_center.go:2039](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L2039), [profiles.go:1748](https://github.com/kami2k1/zalo-go/blob/main/profiles.go#L1748) | Khớp |
| [Profile.GetOnlineFriends](service_profile.go#L424) | `GET /api/social/friend/onlines` | 11290 | 136789,652875 | [contact_center.go:1404](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L1404) | Khớp |
| [Profile.GetActivePCWeb](service_profile.go#L438) | `GET /api/social/friend/active-pcweb` | 12072 | 136804,654641 | [contact_center.go:1414](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L1414) | Khớp |
| [Profile.GetFriends](service_profile.go#L467) | `GET /api/social/friend/getfriends` | 11137 | 136772,650490 | [profiles.go:97](https://github.com/kami2k1/zalo-go/blob/main/profiles.go#L97) | Khớp |
| [Profile.VerifyFriend](service_profile.go#L506) | `POST /api/social/friend/verify` | 11138 | 136771,650463 | [contact_center.go:2395](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L2395) | Khớp |
| [Profile.GetCloseFriends](service_profile.go#L520) | `GET /api/social/friend/getclosedfriends` | 11141 | 136776,650617,651412 | [contact_center.go:1276](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L1276) | Khớp |
| [Profile.GetProfilesV2](service_profile.go#L546) | `POST /api/social/friend/getprofiles/v2` | 11140 | 136779,650645 | [member_profiles.go:445](https://github.com/kami2k1/zalo-go/blob/main/member_profiles.go#L445), [social_service.go:953](https://github.com/kami2k1/zalo-go/blob/main/social_service.go#L953) | Khớp |
| [Profile.GetMiniProfiles](service_profile.go#L566) | `POST /api/social/friend/getminiprofiles` | 12134 | 136808,654677 | [directory.go:1345](https://github.com/kami2k1/zalo-go/blob/main/directory.go#L1345), [group_admin.go:1599](https://github.com/kami2k1/zalo-go/blob/main/group_admin.go#L1599), [member_profiles.go:296](https://github.com/kami2k1/zalo-go/blob/main/member_profiles.go#L296), [member_profiles.go:303](https://github.com/kami2k1/zalo-go/blob/main/member_profiles.go#L303), [message_cards_rich.go:4119](https://github.com/kami2k1/zalo-go/blob/main/message_cards_rich.go#L4119), [message_info.go:472](https://github.com/kami2k1/zalo-go/blob/main/message_info.go#L472), [sender_profiles.go:1340](https://github.com/kami2k1/zalo-go/blob/main/sender_profiles.go#L1340), [sync.go:1438](https://github.com/kami2k1/zalo-go/blob/main/sync.go#L1438), [sync.go:1497](https://github.com/kami2k1/zalo-go/blob/main/sync.go#L1497) | Khớp |
| [Profile.GetGroupMembers](service_profile.go#L580) | `POST /api/social/group/members` | 12030 | 136775,650546 | [group_admin.go:1580](https://github.com/kami2k1/zalo-go/blob/main/group_admin.go#L1580), [member_profiles.go:425](https://github.com/kami2k1/zalo-go/blob/main/member_profiles.go#L425) | Khớp |
| [Profile.GetPhonebook](service_profile.go#L601) | `GET /api/social/friend/phonebook` | 11862 | 136790,652880 | — | Khớp |
| [Profile.GetPhonebookV2](service_profile.go#L623) | `GET /api/social/friend/phonebook/v2` | 12428 | 136791,652887 | — | Khớp |
| [Profile.SetMute](service_profile.go#L652) | `POST /api/social/profile/setmute` | 11288 | 136782,651322 | [mute.go:956](https://github.com/kami2k1/zalo-go/blob/main/mute.go#L956) | Khớp |
| [Profile.GetMute](service_profile.go#L663) | `GET /api/social/profile/getmute` | 11280 | 136783,651350 | [mute.go:552](https://github.com/kami2k1/zalo-go/blob/main/mute.go#L552) | Khớp |
| [Profile.GetRankFor](service_profile.go#L688) | `GET /api/social/profile/getrank` | 12012 | 136799,654352 | — | Khớp |
| [Profile.ChangeFgToBg](service_profile.go#L702) | `POST /api/social/profile/changefgtobg` | 12135 | 136805,654637 | [desktop.go:1304](https://github.com/kami2k1/zalo-go/blob/main/desktop.go#L1304) | Khớp |
| [Profile.GetVerificationStatus](service_profile.go#L713) | `GET /api/social/profile/verification/status` | 12150 | 136785,654660 | — | Khớp |
| [Profile.PushEkycOA](service_profile.go#L727) | `POST /api/social/ekyc/push-oa` | 12151 | 136786,654665 | — | Khớp |
| [Profile.BlockOA](service_profile.go#L741) | `POST /api/social/oa/block` | 12681 | 136812,651336 | [actions.go:202](https://github.com/kami2k1/zalo-go/blob/main/actions.go#L202), [contact_center.go:2433](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L2433), [social.go:408](https://github.com/kami2k1/zalo-go/blob/main/social.go#L408) | Khớp |
| [Profile.UnblockOA](service_profile.go#L752) | `POST /api/social/oa/unblock` | 12682 | 136813,651338 | [actions.go:204](https://github.com/kami2k1/zalo-go/blob/main/actions.go#L204), [contact_center.go:2435](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L2435), [social.go:410](https://github.com/kami2k1/zalo-go/blob/main/social.go#L410) | Khớp |
| [Profile.ConvertOAID](service_profile.go#L764) | `GET /api/social/oa/convertid` | 11863 | 136793,653029 | — | Khớp |
| [Profile.ConvertOAIDs](service_profile.go#L802) | `GET /api/social/oa/convertid` | 11863 | 136793,653029 | [links.go:764](https://github.com/kami2k1/zalo-go/blob/main/links.go#L764) | Khớp |
| [Profile.GetBizAccount](service_profile.go#L921) | `POST /api/social/friend/get-bizacc` | 12074 | 136800,654618 | — | Khớp |
| [Profile.RegisterBizTrial](service_profile.go#L935) | `POST /api/social/profile/biz-register-trial` | 12130 | 136806,654646 | — | Khớp |
| [Profile.RegisterBizTrialV2](service_profile.go#L949) | `POST /api/social/profile/biz-register-trial-v2` | 12152 | 136787,654651 | — | Khớp |
| [Profile.OffBizRemind](service_profile.go#L963) | `POST /api/social/profile/biz-off-remind` | 12131 | 136807,654656 | — | Khớp |
| [Profile.GetEnterpriseProfiles](service_profile.go#L974) | `POST /api/enterprise/profiles` | 12193 | 136801,654610 | — | Khớp |
| [Profile.EncryptGID](service_profile.go#L991) | `GET /api/gid/encrypt` | 12053 | 136773,650505 | [transfer_identity.go:67](https://github.com/kami2k1/zalo-go/blob/main/transfer_identity.go#L67) | Khớp |
| [Profile.DecryptGID](service_profile.go#L1015) | `GET /api/gid/decrypt` | 12054 | 136774,650510 | [transfer_identity.go:128](https://github.com/kami2k1/zalo-go/blob/main/transfer_identity.go#L128) | Khớp |
| [Profile.ReportAbuse](service_profile.go#L1029) | `POST /api/social/profile/reportabuse` | 31582 | 136777,654326 | [contact_center.go:2452](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L2452) | Khớp |
| [Profile.ReportAbuseV2](service_profile.go#L1043) | `POST /api/report/abuse-v2` | 15295 | 136778,654330 | [contact_center.go:2451](https://github.com/kami2k1/zalo-go/blob/main/contact_center.go#L2451) | Khớp |
| [Profile.GetEmojiStatusConfig](service_profile.go#L1064) | `GET /api/v1/emoji-status/resource-config` | 16300 | 485766,485768 | — | Khớp |
| [Profile.GetEmojiStatusFriends](service_profile.go#L1078) | `GET /api/v1/emoji-status/friends` | 16301 | 485767,485769 | — | Khớp |

## `service_sticker.go`

| Hàm core | HTTP và đường dẫn | Mã lệnh | Dòng JS | zalo-go | Đối chiếu |
|---|---|---|---|---|---|
| [Sticker.ListCategories](service_sticker.go#L25) | `GET /api/message/sticker/category/list` | 11155 | 136828,650765 | [stickers.go:3609](https://github.com/kami2k1/zalo-go/blob/main/stickers.go#L3609) | Khớp |
| [Sticker.ListCategoriesV2](service_sticker.go#L40) | `GET /api/message/sticker/category/list/v2` | 12020 | 136829,650774 | [stickers.go:3594](https://github.com/kami2k1/zalo-go/blob/main/stickers.go#L3594) | Khớp |
| [Sticker.GetCategoryDetail](service_sticker.go#L59) | `GET /api/message/sticker/category/detail` | 11156 | 136830,650784 | [stickers.go:3806](https://github.com/kami2k1/zalo-go/blob/main/stickers.go#L3806), [stickers.go:3866](https://github.com/kami2k1/zalo-go/blob/main/stickers.go#L3866) | Khớp |
| [Sticker.GetDetail](service_sticker.go#L106) | `GET /api/message/sticker/sticker_detail` | 11279 | 136831,650794 | [stickers.go:2583](https://github.com/kami2k1/zalo-go/blob/main/stickers.go#L2583), [stickers.go:3278](https://github.com/kami2k1/zalo-go/blob/main/stickers.go#L3278), [stickers.go:7407](https://github.com/kami2k1/zalo-go/blob/main/stickers.go#L7407), [stickers.go:7839](https://github.com/kami2k1/zalo-go/blob/main/stickers.go#L7839) | Khớp |
| [Sticker.GetCategoryStickerDetail](service_sticker.go#L154) | `GET /api/message/sticker/category/sticker_detail` | 11284 | 136832,650804 | [stickers.go:3800](https://github.com/kami2k1/zalo-go/blob/main/stickers.go#L3800), [stickers.go:3849](https://github.com/kami2k1/zalo-go/blob/main/stickers.go#L3849) | Khớp |
| [Sticker.Search](service_sticker.go#L208) | `GET /api/message/sticker/search` | 11747 | 136837,652912 | [stickers.go:3307](https://github.com/kami2k1/zalo-go/blob/main/stickers.go#L3307) | Khớp |
| [Sticker.ListRecommended](service_sticker.go#L222) | `GET /api/message/sticker/recommended` | 11748 | 136838,652922 | [stickers.go:3656](https://github.com/kami2k1/zalo-go/blob/main/stickers.go#L3656) | Khớp |
| [Sticker.SuggestKeywords](service_sticker.go#L236) | `GET /api/message/sticker/suggest/keywords` | 11740 | 136833,650814 | [sticker_suggestion.go:129](https://github.com/kami2k1/zalo-go/blob/main/sticker_suggestion.go#L129), [stickers.go:3335](https://github.com/kami2k1/zalo-go/blob/main/stickers.go#L3335) | Khớp |
| [Sticker.SuggestStickers](service_sticker.go#L251) | `GET /api/message/sticker/suggest/stickers` | 11741 | 136834,650825 | [sticker_suggestion.go:164](https://github.com/kami2k1/zalo-go/blob/main/sticker_suggestion.go#L164), [stickers.go:3317](https://github.com/kami2k1/zalo-go/blob/main/stickers.go#L3317) | Khớp |
| [Sticker.GetSuggestion](service_sticker.go#L269) | `GET /api/message/sticker/suggestion` | 11751 | 136844,653428 | [stickers.go:3338](https://github.com/kami2k1/zalo-go/blob/main/stickers.go#L3338) | Khớp |
| [Sticker.ListAIStickers](service_sticker.go#L283) | `GET /api/message/sticker/ai/list` | 12190 | 136839 | [stickers.go:3652](https://github.com/kami2k1/zalo-go/blob/main/stickers.go#L3652) | Khớp |
| [Sticker.ListPersonalized](service_sticker.go#L300) | `GET /api/message/sticker/personalized/list` | 11745 | 136840,652930 | [stickers.go:3648](https://github.com/kami2k1/zalo-go/blob/main/stickers.go#L3648), [stickers.go:5056](https://github.com/kami2k1/zalo-go/blob/main/stickers.go#L5056), [stickers.go:7423](https://github.com/kami2k1/zalo-go/blob/main/stickers.go#L7423), [stickers.go:7544](https://github.com/kami2k1/zalo-go/blob/main/stickers.go#L7544) | Khớp |
| [Sticker.UpdatePersonalized](service_sticker.go#L334) | `GET /api/message/sticker/personalized/update` | 11746 | 136841,652940 | [stickers.go:3943](https://github.com/kami2k1/zalo-go/blob/main/stickers.go#L3943) | Khớp |
| [Sticker.ListEffects](service_sticker.go#L348) | `GET /api/message/effects` | 11742 | 136827,650756 | [stickers.go:3660](https://github.com/kami2k1/zalo-go/blob/main/stickers.go#L3660) | Khớp |
| [Sticker.GetEffect](service_sticker.go#L362) | `GET /api/message/effect/get` | 11743 | 136836,652261 | [stickers.go:3922](https://github.com/kami2k1/zalo-go/blob/main/stickers.go#L3922) | Khớp |
| [Sticker.TenorMapping](service_sticker.go#L377) | `GET /api/message/sticker/tenor/mapping` | 12015 | 136835,650835 | — | Khớp |
| [Sticker.GuggyDefault](service_sticker.go#L391) | `GET /api/message/guggy/default` | 11749 | 136842,652998 | — | Khớp |
| [Sticker.GuggySearch](service_sticker.go#L405) | `GET /api/message/guggy/search` | 11750 | 136843,653009 | — | Khớp |
| [Sticker.GiphyCategories](service_sticker.go#L419) | `GET /api/message/giphy/cates` | 11294 | 136845,651034 | — | Khớp |
| [Sticker.GiphyGIFs](service_sticker.go#L451) | `GET /api/message/giphy/gifs` | 11295 | 136846,651047 | — | Khớp |
| [Sticker.GiphyTrending](service_sticker.go#L467) | `GET /api/message/giphy/trending` | 11296 | 136847,651061 | — | Khớp |
| [Sticker.GiphySearch](service_sticker.go#L483) | `GET /api/message/giphy/search` | 11297 | 136848,651074 | — | Khớp |
| [Sticker.GiphyDicts](service_sticker.go#L497) | `GET /api/message/giphy/dicts` | 11298 | 136849 | — | Chưa rõ HTTP |
| [Sticker.GiphyGIFsByDict](service_sticker.go#L513) | `GET /api/message/giphy/gifsbydict` | 11299 | 136850,651087 | — | Khớp |
