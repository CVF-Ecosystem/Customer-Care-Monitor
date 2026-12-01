# R160 — kiểm chứng OpenAI cho luồng chạy lại có grant

Risk: R2
Worker: Terra 6.1 High và Sol 6.2 Medium
Reviewer: Root

**Đạt trên backend CCM tại mã nguồn 0f3a1057.** Root dựng backend từ 277 tệp của Git archive đã chốt và gắn bộ quan sát HTTP một lượt. Phép thử chạy trong MySQL riêng bằng dữ liệu Pancake giả lập. Biên nhận lưu cả lần local đầu trả HTTP 404 khi lưu phiên bản dữ liệu. Root xác minh cùng fixture vẫn giữ nguyên ca WAIT_DATA và tin nhắn giả lập đã thêm, với 0 phiên bản dữ liệu và 0 lần gọi. Phép thử tiếp tục trên chính ca đó bằng kết nối nội bộ giữ chiều ghi mở tới khi nhận phản hồi. Sau thay đổi cách kết nối, API trả HTTP 201. Lỗi truy vấn gốc không được quan sát, nên nhận định về đóng kết nối sớm giữ ở mức khả dĩ. [Bằng chứng lượt đầu](probes/r160_rerun_20261201/first_negative_failure.json)

| Phép thử | Kết quả |
| --- | --- |
| Hội thoại rỗng, lưu dữ liệu bổ sung, yêu cầu chạy lại | WAIT_DATA. HTTP 201 ở hai bước lưu. Giữ bản chụp ban đầu. |
| Chưa cấp grant | Readiness là AWAITING_OPERATOR_AUTHORITY. |
| Tài khoản chỉ đọc | HTTP 403, không có thay đổi số lượt. |
| Phiên bản ca sai với grant hợp lệ | HTTP 409 case_conflict, grant vẫn ISSUED. Tổng tiêu thụ, attempt, execution và proposal đều bằng 0 trước khi mở provider. |
| Phiên bản đúng với grant hợp lệ | HTTP 202 xác nhận yêu cầu. OpenAI trả HTTP 200. GET trạng thái xác nhận PUBLISHED và có đề xuất. |
| Đọc lại độc lập từ MySQL | 1 grant CONSUMED, 1 attempt, 1 execution, 1 proposal PENDING_REVIEW. Biên nhận PROPOSAL_VALID, mã tin nhắn và câu trích dẫn khớp nguồn. Bản chụp ban đầu, phiên bản dữ liệu và yêu cầu chạy lại vẫn truy vết được. |

[Bằng chứng ca âm](probes/r160_rerun_20261201/negative.json) · [Phản hồi thật](probes/r160_rerun_20261201/wire-response.json) · [Đọc lại MySQL](probes/r160_rerun_20261201/independent_readback.json)

Mô hình gpt-5.4-mini-2026-03-17 ghi 219 token đầu vào và 172 đầu ra. Một yêu cầu, giá chuẩn ước tính 0,00093825 USD trong trần 10 USD đã duyệt. Hóa đơn cuối kỳ chưa được đối chiếu. Fixture, container và mạng của lượt thử đã được dọn. [Giá OpenAI](https://developers.openai.com/api/docs/models/gpt-5.4-mini) · [Bằng chứng dọn fixture](probes/r160_rerun_20261201/runtime-cleaned.json)

Chấp nhận đường chạy lại backend với dữ liệu giả lập trong M2-04. Phạm vi nghiệm thu tất cả đường vào M2-04 và luồng qua trình duyệt của M3 còn mở. Đường sau đồng bộ là phần kỹ thuật kế tiếp. Quyết định nghiệp vụ VN-15 và 8 ca giữ riêng tiếp tục theo bàn giao R159. Lượt này chỉ tạo biên nhận local.
