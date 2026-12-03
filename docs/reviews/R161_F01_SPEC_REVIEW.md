# R161 — Review độc lập SPEC bảo vệ thông tin xác thực đầu ra

Status: SPEC_REVIEW_PASS

Reviewer độc lập: Sol 6.2 High, vai trò REVIEWER. Ngày 03/12/2026. Phạm vi là R161 / CR7-F01 ở bước SPEC. Baseline sản phẩm `4b44fd90cee34bc122db8d858e6c9667f22838d0`. [SPEC đã review](../specs/CR7_F01_JOB_OUTPUT_CREDENTIALS_2026-12-03.md) có SHA-256 theo byte trên đĩa `d7d62ea616ec6caa34889c2828a74790cd0e25f4731f53845369b2c170ce4916` tại thời điểm review.

## Đối chiếu hợp đồng với mã nguồn

- Phạm vi phản hồi bao gồm HTTP danh sách, chi tiết, tạo job và MCP `cqa_list_jobs`. Hợp đồng giữ `outputs` ở dạng chuỗi chứa mảng JSON, công khai danh sách trường xác định và trạng thái có khóa. Quy tắc cho cả serialization mặc định của model bảo vệ cả job lồng trong lượt chạy. Ca nghiệm thu phải soát toàn bộ phản hồi và lỗi, kể cả JSON lồng và giá trị đánh dấu tổng hợp. [HTTP handlers](../../backend/api/handlers/jobs.go) · [MCP handlers](../../backend/mcp/handlers.go) · [Job model](../../backend/db/models/job.go)
- Đổi tên job giữ nguyên cấu hình đầu ra. Mảng hoặc chuỗi JSON bọc mảng cũ có đường đọc tương thích. ID chỉnh sửa ổn định, phiên bản và khóa hàng giúp giữ khóa thuộc đúng đầu ra khi đổi thứ tự, đồng thời từ chối ID lạ hoặc ghi từ bản đọc cũ. Cùng một giao dịch phải xử lý toàn bộ cập nhật. Quy tắc phát hiện xung đột áp dụng giữa các writer đã nâng cấp và dùng chung giao thức ghi. [SPEC chỉnh sửa và đồng thời](../specs/CR7_F01_JOB_OUTPUT_CREDENTIALS_2026-12-03.md#sửa-cấu-hình)
- Hợp đồng giữ cơ chế nhận diện manifest và biên nhận hiện có. Bằng chứng gửi cần dùng một lượt mới và manifest mới, kiểm tra kết quả tới đích thử cô lập trước và sau chỉnh sửa. Dispatcher dùng thứ tự để phân biệt các đầu ra có cùng định danh giao nhận. Gửi lại manifest cũ sau khi đổi thứ tự hoặc khóa của các đầu ra trùng định danh nằm ngoài kết luận. [Định danh đầu ra](../../backend/notifications/delivery_contract.go) · [Manifest](../../backend/notifications/delivery_manifest.go)
- Bảng CR7 trong roadmap và packet DRAFT có đủ F01–F07. SHA-256 của mục tiêu chí sau chuẩn hóa về LF khớp với giá trị khai báo trong cả hai bản. R161 chỉ chọn xử lý F01 khi packet được duyệt. [Roadmap](../roadmaps/CCMA_CODE_REVIEW_REMEDIATION_2026-12-03.md) · [Work order](../work_orders/CCMAI_RUNTIME_161_F01_JOB_OUTPUT_CREDENTIALS.md)

## Khả năng kiểm thử và kết luận

- Go `1.26.0 windows/amd64` có ở `.cvf/runtime/toolchain/go/bin/go.exe`. Kiểm tra tĩnh thấy 79/79 thư mục phiên bản module khai báo trong `go.mod` hiện diện trong cache mặc định. Node `22.17.0` đáp ứng điều kiện của Vite đã cài, và launcher Vitest và Vue typecheck có trên đĩa. Chưa chạy bộ kiểm thử trên bản sửa.
- Có Docker CLI. Lúc kiểm tra, tiến trình reviewer không có `TEST_DB_DSN` và không thấy tiến trình MySQL hoặc Docker bằng tên dịch vụ tương ứng. R159 chứng minh cách dùng Go và MySQL 8.0 cô lập, không công bố cổng DB, trên một revision trước. Thông tin này không xác nhận môi trường đang sẵn sàng. Việc nghiệm thu đường HTTP/MCP và đường gửi cần fixture cô lập, dữ liệu tổng hợp, lệnh và cổng kiểm thử xác định, cùng bằng chứng dọn fixture. Nếu thiếu MySQL, giữ các tiêu chí tích hợp ở trạng thái HELD. [Bằng chứng lịch sử R159](probes/r159_mcp_20261201/native_mcp_result.json) · [Kiểm thử backend](../../.github/workflows/backend.yml)

Chấp nhận SPEC ở đúng SHA đã ghi để Orchestrator hoàn tất work order và review trước dispatch. Quyết định này không cấp quyền BUILD hoặc xác nhận runtime, gửi thật, hoàn tất F01 hay luân chuyển khóa vận hành. Không có provider call, credential thật, truy cập mạng, khởi động daemon hoặc thao tác dữ liệu trong lượt review này.
