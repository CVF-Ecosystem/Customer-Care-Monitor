# R159 — MCP từ chối job can thiệp trước khi tạo lượt chạy

Risk: R2
Worker: Terra 6.1 High IMPLEMENTATION_WORKER
Reviewer: Root independent R2 REVIEWER

## Thay đổi được chấp nhận

MCP `cqa_trigger_job` trả lỗi tool `intervention_manual_only` cho job `intervention` cùng workspace. Handler xử lý quyền, tra cứu theo workspace và kiểm tra tham số theo thứ tự hiện có. Kiểm tra loại job chạy trước lệnh gọi `jobdispatch.Default.Dispatch`, nên nó trả ngay mà không tạo lượt chạy. Hai trường hợp quyền thiếu hoặc tham số sai vẫn giữ phản hồi trước đây. Job thông thường vẫn tới dispatcher như trước. [Handler](../../backend/mcp/handlers.go#L339)

Worker áp dụng đúng bản vá đã duyệt tại commit BUILD 5bab18a93f567e308850fdcf65dbc2c5e4f2f972. SHA-256 bản vá là 90ba3d3311b62586a6e92c75da8287df5778508728d176f49f209aff5e4e509f. Root đối chiếu bản vá ngược với worktree và kiểm tra diff. Hai tệp Go chiếm toàn bộ thay đổi sản phẩm.

## Bằng chứng kiểm thử

Sáu ca kiểm thử Go đạt trên MySQL 8.0 cô lập, không có ca bị bỏ qua. Phép thử mới dùng route MCP được mount trong tiến trình kiểm thử. Job can thiệp nhận lỗi MCP đồng bộ. Tổng số tải cấu hình, số khởi động worker và số hàng lượt chạy đều bằng 0. Các ca đối chứng của job thường, quyền truy cập, tra cứu giữa các workspace, tham số và danh mục tool đều đạt. MySQL và container chạy test dùng mạng Docker nội bộ, không mở cổng DB. Root xác minh đã dọn container và mạng. Lượt này dùng 0 yêu cầu OpenAI. [Kết quả kiểm thử](probes/r159_mcp_20261201/native_mcp_output_summary.txt) · [Thông tin môi trường](probes/r159_mcp_20261201/native_mcp_result.json)

Đây là bằng chứng cho đường điều phối MCP và trạng thái ở MySQL. Biên nhận OpenAI thật R157 tiếp tục xác nhận riêng đường can thiệp thủ công đã thử. M2-04 còn điều kiện nghiệm thu cho các đường được bật, và quy tắc VN-15 vẫn chờ chủ nghiệp vụ quyết định. [Kiểm kê R158](R158_M2_ENTRY_PATH_SOURCE_REVIEW_2026-12-01.md) · [Kiểm tra live R157](R157_M2_OPENAI_INDEPENDENT_REVIEW_2026-12-01.md)
