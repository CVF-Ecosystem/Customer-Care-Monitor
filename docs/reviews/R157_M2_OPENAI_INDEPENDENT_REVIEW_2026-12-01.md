# Nghiệm thu M2-09 và bộ tester tiếng Việt — 01/12/2026

Risk: R2
Worker: Sol 6.2 Medium và Terra 6.1 High
Reviewer: Root

**M2-09 đạt trên đường chạy thủ công của CCM, với dữ liệu Pancake giả lập và OpenAI.** Mã backend tại e389026e7486904c01547c8e9c9706626bd83513 được đóng gói từ Git. Root đã đối chiếu 277 tệp nguồn. Bản kiểm thử thêm bộ quan sát tại lớp HTTP để đếm yêu cầu và ghi phản hồi đã lọc thông tin xác thực. Bộ quan sát giữ nguyên prompt, nội dung và phản hồi cho backend. MySQL 8.0.46, tài khoản và dữ liệu kiểm thử thuộc môi trường riêng.

| Đường chạy | Kết quả đã kiểm tra |
| --- | --- |
| Thành viên chỉ có quyền đọc, chạy ca khiếu nại đủ dữ liệu | HTTP 403. Quyền đã đối chiếu trong DB. Bộ đếm HTTP, số lượt gọi trong DB và số đơn vị ngân sách đã dùng đều bằng 0. |
| Chủ workspace, chạy hội thoại trống | HTTP 200, WAIT_DATA, NOT_RUN. DB lưu lý do chờ. Ba bộ đếm vẫn bằng 0. |
| Chủ workspace, chạy ca khiếu nại đủ dữ liệu | OpenAI trả HTTP 200. CCM lưu đúng 1 đề xuất chờ người duyệt. Mã tin nhắn, trích dẫn, bản chụp nguồn, kết quả API và bản ghi MySQL khớp nhau. Lượt gọi dùng 213 token vào và 170 token ra. |

[Biên nhận hai ca âm](probes/r157_m2_openai_20261201/negative.json) · [Phản hồi OpenAI](probes/r157_m2_openai_20261201/wire-response.json) · [Đối chiếu MySQL](probes/r157_m2_openai_20261201/complaint.db.json)

## Bộ hồi quy tiếng Việt

Terra soạn 24 ca giả lập thuộc 6 nhóm. Root chốt nhãn và trích dẫn trước khi chạy OpenAI. Model chấm mù 16 ca phát triển và tạo các biến thể diễn đạt cho ca có đủ nội dung. Tám ca còn lại được giữ riêng cho lần kiểm tra sau sửa. Đợt này đo mức đồng thuận giữa tester và đáp án tham chiếu trên tập nhỏ đã chọn.

- **Nhãn khớp 15/16.** Tại VN-15, nhân viên nói “Em sẽ kiểm tra giúp mình.” và khách trả lời “Dạ.”. Tester đánh dấu cần theo dõi vì có lời hứa. Đáp án giữ mức thiếu ngữ cảnh vì không có thông tin nhân viên định kiểm tra việc gì. Giữ nguyên cả hai cách đọc để chủ nghiệp vụ chốt quy tắc.
- **Cấu trúc phản hồi đạt 12/16 ngay trên đường truyền.** Bốn ca đầu dùng trường text cho trích dẫn. Hướng dẫn ban đầu chưa đặt rõ tên thuộc tính con. Root kiểm tra bốn trích dẫn khớp nguồn và chuẩn hóa tên trường trên một bản sao để so nhãn. Biên nhận gốc và kết quả trượt cấu trúc được giữ lại. Ba nhóm chưa gửi dùng JSON Schema ghi rõ trường quote và đều đạt. Mỗi nhóm chỉ gửi một lần.
- Năm yêu cầu OpenAI, gồm một yêu cầu từ CCM và bốn yêu cầu tester, dùng tổng cộng 2.573 token vào và 1.438 token ra. Theo giá chuẩn tại thời điểm chạy, ước tính **0,00840075 USD** trong trần 5 USD và 40 yêu cầu. Hóa đơn cuối kỳ chưa được đối chiếu. Giá tham chiếu và ID của từng yêu cầu nằm trong [bảng sử dụng](probes/r157_m2_openai_20261201/campaign_usage.json).

[16 ca phát triển và đáp án](probes/r157_m2_openai_20261201/dev_reviewed.json) · [8 ca giữ riêng](probes/r157_m2_openai_20261201/holdout_reviewed.json) · [Kết quả từng ca và biến thể tiếng Việt](probes/r157_m2_openai_20261201/tester_cases.json)

## Phạm vi và bước kế tiếp

Chấp nhận tiêu chí M2-09 cho đường chạy đã thử. M2-01 đến M2-08 giữ các điều kiện nghiệm thu còn mở. Nhánh R139/M3 vẫn chờ bằng chứng cho M3-05/M3-08. M4/pilot, M5 và tài khoản Facebook/Zalo OA giữ nguyên trạng thái. Bước kế tiếp cho M2 là đối chiếu các đường vào đang bật theo M2-04 và chốt cách phân loại lời hứa thiếu ngữ cảnh ở VN-15 trước khi dùng tập giữ riêng. Đợt này chỉ thay đổi hồ sơ và bằng chứng local.

Môi trường lần đầu chờ MySQL 55 giây rồi hết hạn. Docker cũng giữ cổng ứng dụng bên trong mạng riêng. Phép thử tiếp tục trên cùng DB và container ứng dụng, qua localhost bên trong container. Đã xác minh dọn các container, mạng, volume và thư mục khóa tạm sau lượt thật. Các image build vẫn có trong cache Docker. [Bằng chứng dọn môi trường](probes/r157_m2_openai_20261201/runtime-cleaned.json)
