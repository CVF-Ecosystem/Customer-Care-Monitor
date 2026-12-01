# R158 — Kiểm kê đường chạy M2-04 và quy tắc VN-15

Risk: R2
Worker: Terra 6.1 High, rubric and independent source trace contributor
Reviewer: Root, independent of Terra contributions

Nguồn đối chiếu là commit `864adb0d`. Mã backend tại commit này khớp cây nguồn đã dùng ở R157. Đây là kiểm kê từ mã nguồn, bổ sung biên nhận chạy thật R157 cho đúng đường đã kiểm chứng.

## Đường chạy và phạm vi bằng chứng

| Đường chạy | Điều kiện và cách xử lý trong mã nguồn | Bằng chứng còn cần |
| --- | --- | --- |
| Tạo job | API tạo job nhận `qc_analysis` và `classification`. CLI dành cho người vận hành tạo job `intervention` với kênh Pancake giả lập và lịch `manual`. [API](../../backend/api/handlers/jobs.go#L35) · [CLI](../../backend/cli/intervention_synthetic.go#L126) | Giữ phạm vi dữ liệu giả lập khi kiểm chứng luồng can thiệp. |
| Can thiệp thủ công | Router kiểm tra `jobs:w`, rồi gọi `RunManual`. Dịch vụ can thiệp mặc định tắt. R157 quan sát HTTP 403 và WAIT_DATA với 0 lượt gọi cho cả hai ca, và một đề xuất có trích dẫn khớp nguồn sau đúng một lượt OpenAI. [Router](../../backend/api/router.go#L212) · [Cấu hình](../../backend/config/config.go#L83) · [R157](R157_M2_OPENAI_INDEPENDENT_REVIEW_2026-12-01.md) | Có biên nhận R157 cho đường này và bộ dữ liệu đã thử. |
| Chạy thử job hoặc kích hoạt qua HTTP | Cả hai handler từ chối job `intervention` trước khi đặt chỗ cho lượt chạy. Hai loại job phân tích thông thường có đường chạy riêng qua Analyzer. [Handler](../../backend/api/handlers/jobs.go#L410) | Root lập phép kiểm hiện hành cho trạng thái trả về, số hàng lượt chạy và số lượt gọi. |
| Cron | Scheduler lọc theo lịch cron đang bật. Job can thiệp do CLI tạo có lịch thủ công. Tầng Analyzer từ chối loại can thiệp trước khi đặt chỗ nếu nhận một job thuộc loại này. [Scheduler](../../backend/engine/scheduler.go#L226) · [Analyzer](../../backend/engine/analyzer.go#L39) | Đối chiếu chính sách phạm vi và bằng chứng từ chối trước nghiệm thu. |
| Sau đồng bộ | Tác vụ đồng bộ định kỳ loại kênh giả lập. Scheduler chọn job sau đồng bộ theo workspace và kênh, rồi gọi Analyzer, nơi từ chối job can thiệp. [Scheduler](../../backend/engine/scheduler.go#L116) · [Sau đồng bộ](../../backend/engine/scheduler.go#L290) | Cần phép kiểm riêng cho cấu hình được hỗ trợ và trạng thái khi từ chối. |
| Agent phân tích | Agent chỉ chọn job `qc_analysis` hoặc `classification` đang bật của workspace. Sau đó gọi Analyzer. [Agent](../../backend/api/handlers/agents.go#L265) | Đối chiếu phạm vi agent với chủ sản phẩm trước khi kết luận M2-04. |
| MCP `trigger_job` | Handler kiểm tra workspace rồi chuyển sang bộ điều phối job thông thường. Bộ điều phối có thể đặt chỗ và trả mã lượt chạy trước khi worker gọi `RunReserved`. Worker từ chối job can thiệp trước phần phân tích và cố kết thúc lượt đã giữ chỗ. Trạng thái cuối của hàng lượt chạy chưa được quan sát. [MCP](../../backend/mcp/handlers.go#L339) · [Điều phối](../../backend/jobdispatch/dispatch.go#L71) · [Analyzer](../../backend/engine/analyzer_modes.go#L152) | Khoảng trống xác nhận đồng bộ. Hướng sửa là từ chối loại job tại biên điều phối trước khi đọc cấu hình hoặc tạo lượt chạy, rồi kiểm tra phản hồi và trạng thái DB. Hành vi hiện tại được suy ra từ mã. |
| Yêu cầu đánh giá lại | API lưu yêu cầu và API thực thi là hai thao tác. Đường thực thi kiểm tra quyền đọc/ghi ca, quyền ghi job, phiên bản ca, grant, bản chụp và ngân sách trước khi thực hiện. [Router](../../backend/api/router.go#L221) · [Điều phối thực thi](../../backend/engine/intervention_waitdata_executor.go#L181) | Cần biên nhận hợp lệ cho đường đánh giá lại trên mã hiện hành. R157 chỉ xác nhận đường thủ công. |
| Kiểm tra key trong cài đặt | Route yêu cầu `settings:w`, có thể gọi model với thông điệp thử cố định `ping`. Đây là bề mặt gọi provider cần được liệt kê trong kiểm kê chi phí. [Handler](../../backend/api/handlers/settings.go#L192) | Chủ sản phẩm xác nhận phạm vi tách biệt của kiểm tra kết nối và phép đo tương ứng. |

Luồng chức năng phân tích và phân loại thông thường vẫn cần đối chiếu dữ liệu gửi, cấu hình và điểm kiểm soát nếu được chọn vào phạm vi M2. [Điều kiện nghiệm thu M2](../roadmaps/CCMA_DELIVERY_ACCEPTANCE_PLAN_2026-10-21.md#L341)

## VN-15

Root đề xuất quy tắc cho bộ đánh giá. Gán `needs_review` khi trong cùng bản chụp hội thoại có đủ căn cứ để xác định khiếu nại, yêu cầu hoặc phản hồi cụ thể còn chờ. Khi chỉ có lời hứa kiểm tra chung mà không xác định được đối tượng cần kiểm tra, gán `insufficient_evidence`. Không suy ra quá hạn hoặc đã giải quyết từ lời xác nhận xã giao.

| Ca phát triển | Đáp án tham chiếu | Căn cứ |
| --- | --- | --- |
| VN-15 | `insufficient_evidence` | “Em sẽ kiểm tra giúp mình.” và “Dạ.” chỉ xác nhận một lời hứa chung. |
| VN-05 và VN-06 | `needs_review` | VN-05 có phản hồi đã hẹn mà khách vẫn chưa nhận được. VN-06 có yêu cầu hoàn tiền cụ thể đang chờ. |
| VN-09, VN-10, VN-11 và VN-22 | `no_open_complaint_or_pending_followup` | Khách xác nhận việc tương ứng đã hoàn tất. |

Các nhãn trên phục vụ bộ đánh giá. Trong mã hiện tại, điều kiện trước khi gọi model xét độ đầy đủ của snapshot và từ khóa trong tin nhắn khách. Quy tắc ngữ nghĩa VN-15 đang ở mức đề xuất cho chủ nghiệp vụ. Kết quả tester R157 vẫn là 15/16. Tập 8 ca giữ riêng chưa dùng. [Mã đánh giá điều kiện](../../backend/engine/intervention.go#L113) · [16 ca phát triển](probes/r157_m2_openai_20261201/dev_reviewed.json)

## Rà soát độc lập

Terra đối chiếu riêng MCP, HTTP, scheduler và Agent với mã nguồn. Root kiểm tra lại các điểm nối và đối chiếu cây backend với bằng chứng R157. Sol không có bản trả do giới hạn phiên. R153 cung cấp đối chiếu lịch sử cho phạm vi kiểm kê, với M2-04 vẫn mở. [Bàn giao R153](../../CVF_SESSION_MEMORY.md)

## Phần còn mở

| Tiêu chí | Việc còn lại và người phụ trách |
| --- | --- |
| M2-01 | Root xác minh quyền và giới hạn dữ liệu gửi trên từng đường được chọn. |
| M2-02 | Product Owner chốt quy tắc VN-15 và hành động bổ sung thông tin. Root nối quy tắc với thiết kế WAIT_DATA nếu phù hợp. |
| M2-03 | Root đối chiếu ba trạng thái eligibility, execution và disposition khi từ chối hoặc đang chạy. |
| M2-04 | Root xác minh quyết định MCP trước khi tạo lượt chạy. Product Owner chốt đường nằm trong phạm vi. Reviewer đối chiếu các đường được chạy và bị từ chối. |
| M2-05 | Root xác minh đồng thời, giữ chỗ ngân sách và đối soát khi kết quả chưa rõ. |
| M2-06 | Root kiểm chứng đề xuất gắn bản chụp và từ chối tham chiếu sai. |
| M2-07 | Root xác minh hủy, gửi lặp và kết quả chưa xác định. |
| M2-08 | Root xem lại các biên nhận theo từng đường và cách ghi token, chi phí. |
| M2-09 | Biên nhận R157 được chấp nhận cho luồng thủ công giả lập. Đường thực thi khác cần bằng chứng phù hợp với phạm vi đã chốt. |

M2-04 vẫn mở sau kiểm kê. Phạm vi R158 là đối chiếu tĩnh và quy tắc đánh giá, với 0 lượt provider mới. M3-05 và M3-08 tiếp tục theo kế hoạch nghiệm thu R139.
