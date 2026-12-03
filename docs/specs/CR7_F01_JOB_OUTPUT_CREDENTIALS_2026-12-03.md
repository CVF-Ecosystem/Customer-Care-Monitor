# F01 — Bảo vệ thông tin xác thực của đầu ra công việc

Status: SPEC_PENDING_REVIEW

Phạm vi theo [roadmap CR7](../roadmaps/CCMA_CODE_REVIEW_REMEDIATION_2026-12-03.md), baseline `4b44fd90cee34bc122db8d858e6c9667f22838d0`. Người có quyền đọc nhận cấu hình hiển thị của công việc. Người có quyền sửa giữ, thay hoặc xóa bí mật theo từng đầu ra. Bộ gửi đọc cấu hình nội bộ của đúng job.

## Đọc và tạo

- HTTP `GET /tenants/:tenantId/jobs`, `GET /tenants/:tenantId/jobs/:jobId`, phản hồi `POST /tenants/:tenantId/jobs` và MCP `cqa_list_jobs` cùng dùng một kiểu phản hồi công khai. Giữ các trường job hiện có và giữ `outputs` là chuỗi chứa mảng JSON. Khi không có đầu ra, trả `"[]"`.
- Mỗi đầu ra có `id`, `type`, `secret_configured` và các trường hiển thị sau. Cả hai loại có `template`, `custom_template`. Telegram có `chat_id`. Email có `smtp_host`, `smtp_port`, `smtp_user`, `from`, `to`. `secret_configured` phản ánh giá trị bí mật hiện có của đúng loại đầu ra. Không trả `bot_token`, `smtp_pass`, chế độ nhập bí mật hoặc thuộc tính chưa biết. Các serialization mặc định của model, kể cả `JobRun.Job`, ẩn cấu hình nội bộ.
- Phản hồi công khai có chuỗi `outputs_version` ở cấp job. Đây là phiên bản của cấu hình đầu ra, độc lập với thời điểm chạy hoặc chỉnh tên job. Mảng JSON trực tiếp và mảng JSON bọc chuỗi đều đọc được từ bản ghi cũ. Khi dữ liệu hỏng hoặc kiểu đầu ra không được hỗ trợ, trả HTTP 500 `job_outputs_unavailable` hoặc cùng mã lỗi trong kết quả MCP `isError`. Không xuất bản payload gốc nếu một phần tử hỏng.
- Tạo job chấp nhận mảng đầu ra hoặc mảng bọc chuỗi theo hợp đồng trước đây. Phần tử mới không có `id`. Input cũ khi tạo được suy ra từ giá trị bí mật cung cấp trực tiếp. Input mới có thể chỉ rõ `secret_action`. Telegram mới cần token. SMTP mới có tên đăng nhập cần mật khẩu. SMTP không có tên đăng nhập có thể lưu cấu hình không có mật khẩu và dùng hành vi vận chuyển SMTP hiện hành. Sau khi tạo, mọi phản hồi đều dùng dữ liệu công khai.

## Sửa cấu hình

- `PUT /tenants/:tenantId/jobs/:jobId` không có `outputs` giữ nguyên cấu hình và phiên bản đã lưu, kể cả khi đọc cấu hình đó thất bại. Nếu có `outputs`, giá trị phải là mảng JSON và yêu cầu `outputs_version` đang thấy trên GET. Mảng rỗng xóa toàn bộ đầu ra. Mảng khác rỗng là toàn bộ thứ tự mới. Phần tử cũ vắng mặt được xóa. Client cũ vẫn sửa các trường khác bằng cách bỏ `outputs`. Client không có phiên bản phải tải lại trước khi sửa đầu ra.
- Phần tử có `id` là đầu ra hiện có của cùng tenant và job. Phần tử không có `id` là đầu ra mới. ID trùng trong request, ID không thuộc cấu hình hiện hành, hoặc phiên bản thiếu/cũ trả 409 `job_outputs_conflict`. Sai kiểu dữ liệu, thao tác hoặc trường bí mật trả 400 `invalid_job_outputs`. Phản hồi không chứa giá trị client gửi. DB lỗi trả mã chung cho thao tác đó.
- Mọi phần tử có `secret_action`. `keep` chỉ hợp lệ với ID hiện hành và không mang trường bí mật. Chỉ dùng lại bí mật khi loại đầu ra và đích xác thực giữ nguyên. Với Telegram so sánh `chat_id`. Với email so sánh máy chủ SMTP, cổng, tên đăng nhập, địa chỉ gửi và tập người nhận. Cho phép chuẩn hóa khoảng trắng và tên máy chủ không phân biệt hoa thường. Tên đăng nhập SMTP vẫn phân biệt hoa thường. Có thể đổi template hay thứ tự mảng khi dùng `keep`.
- `replace` nhận một bí mật không rỗng của đúng loại trong `bot_token` hoặc `smtp_pass`. Giá trị chỉ gồm khoảng trắng, dấu sao, hoặc dấu tròn che mật khẩu là không hợp lệ. `clear` không nhận giá trị bí mật, chỉ dùng cho email không có tên đăng nhập và xóa giá trị đã lưu. Nếu người dùng muốn bỏ bí mật bắt buộc của Telegram hoặc email có tên đăng nhập, họ xóa cả đầu ra khỏi mảng. Không đưa dấu che vào trường nhập bí mật hoặc dùng dấu che làm thao tác.
- Nếu thay đích rồi dùng `keep`, máy chủ trả 400 `invalid_job_outputs`. Thay đích cần `replace`, hoặc chọn `clear` khi đầu ra là email không có tên đăng nhập. Khi thay loại, loại bỏ hoàn toàn trường nội bộ của loại cũ. Secret dùng bởi Telegram hoặc SMTP phải lấy từ đúng phần tử theo ID dưới khóa, kể cả khi hai phần tử có cùng loại và cùng đích.

## Lưu trữ và đồng thời

- Giữ cấu hình nội bộ dưới dạng mảng tương thích với dispatcher. Mỗi phần tử mới có ID do máy chủ sinh. Với phần tử cũ chưa có ID, đọc tạo ID thay thế xác định từ tenant, job và vị trí trong cấu hình gốc. Đọc không ghi DB. Khi lần đầu cập nhật đầu ra dưới khóa, lưu ID thay thế của phần tử được giữ, kể cả reordering các phần tử cũ cùng loại hoặc cùng đích. Kiểm tra và từ chối ID trùng có sẵn. Cách chuyển đổi không phụ thuộc vào giá trị bí mật và lặp lại được trước lần ghi đầu tiên.
- Bản ghi cũ chưa có phiên bản đọc trả `legacy`. Khi tạo hoặc ghi cấu hình đầu ra thành công, lưu phiên bản mới do máy chủ sinh cùng với mảng JSON trong một lệnh ghi hoặc giao dịch. Dưới khóa hàng của đúng tenant/job, kiểm tra lại job được phép sửa, phiên bản, ID và toàn bộ thay đổi trước khi ghi. Hai phiên từ cùng một bản đọc chỉ có thể ghi thành công một lần. Một đầu ra không hợp lệ giữ nguyên mọi trường của yêu cầu cập nhật và cấu hình trước đó. Sau khi lỗi kết nối khiến kết quả lưu chưa rõ, client tải lại để xác định phiên bản.
- Điều kiện áp dụng của kiểm tra phiên bản là một tập hợp writer đã nâng cấp, cùng dùng khóa hàng và ghi phiên bản trong giao dịch. Dừng writer cũ trước khi cho phép sửa đầu ra trên bản mới. Ghi trực tiếp vào DB hoặc binary cũ có thể thay cấu hình mà giữ nguyên phiên bản, nằm ngoài cam kết phát hiện xung đột này.
- DB session ghi cấu hình chứa bí mật không được phát SQL có tham số nội suy ra log. Các lỗi bind, giải mã, SQL và đường gửi thử trả mã cố định. `POST /tenants/:tenantId/test-output` tiếp tục chỉ gửi thử Telegram với token người sửa vừa nhập. API này không lấy lại token đã lưu. Cho phép job cũ giữ token và lưu chỉnh sửa không liên quan đến đích mà không cần thử gửi lại.
- Giữ cách dispatcher định danh đích cho manifest/receipt hiện có. ID quản lý sửa không sửa lại manifest lịch sử. Dispatcher giữ nguyên dữ liệu vận chuyển nội bộ với mọi cấu hình hợp lệ. F06 kế thừa ID sửa cấu hình khi chốt hợp đồng xếp lịch.
- Kiểm đường gửi trên lượt chạy mới, bằng manifest mới của cấu hình sau khi lưu. Dispatcher hiện phân biệt các đầu ra có cùng định danh giao nhận bằng thứ tự xuất hiện. Đảo các đầu ra trùng định danh nhưng dùng khóa khác giữ đúng liên kết ID ↔ bí mật khi chỉnh sửa và khi giao trên lượt mới. Manifest đã tạo có thể dùng lại các khóa định danh cũ cho các vị trí trùng, nên kiểm tra này không chứng minh việc gửi lại một manifest cũ sau khi đổi thứ tự hoặc đổi bí mật.

## Nghiệm thu trên revision sửa

| Ca | Quan sát bắt buộc |
| --- | --- |
| Đọc HTTP/MCP | Với hai giá trị đánh dấu tổng hợp khác nhau, kiểm tra danh sách, chi tiết, tạo, MCP JSON lồng và serialization của job lồng. So sánh trường công khai, quyền hiện hành, status, toàn bộ response/lỗi, và log ghi cấu hình. Kiểm tra cũ dạng mảng, bọc chuỗi, đầu ra rỗng và cấu hình hỏng. |
| Chỉnh cấu hình cũ | Sửa tên không đổi cấu hình; đảo hai đầu ra cùng loại/cùng đích nhưng dùng bí mật khác; bỏ một đầu ra, thêm một đầu ra, thay bí mật và đọc lại. Kiểm tra ID trước và sau khi lưu, phiên bản, đích và bí mật nội bộ tương ứng. |
| Xung đột | Hai request từ cùng phiên bản, ID trùng, ID của job hoặc tenant khác, đổi đích/auth khi dùng `keep`, trường chứa dấu che, và một mục sai trong yêu cầu nhiều mục. Từ chối trước khi ghi bất kỳ field nào. |
| Đường gửi | Với đích thử cô lập, xác nhận dispatcher nhận đúng cấu hình trước và sau chỉnh sửa và bảo toàn cách tính manifest/receipt. Đầu ra mới thiếu bí mật bắt buộc bị từ chối lúc lưu. Đây là kiểm tra đường giao thông báo với dữ liệu tổng hợp. |
| Giao diện | Ô nhập bí mật trống khi mở job đã lưu, có dấu hiệu đã cấu hình riêng, phân biệt giữ/thay/xóa. Đổi tên không gửi giá trị bí mật hoặc cấu hình đầu ra không đổi. Thêm, xóa hoặc sắp xếp đầu ra gửi ID và phiên bản đúng. Xung đột hướng người dùng tải lại. Luồng tạo không lấy bí mật từ phản hồi để điền lại giao diện. |

Reviewer độc lập kiểm tra hợp đồng này và phạm vi work order trước dispatch. Luân chuyển khóa từng được trả trong các bản cài cũ thuộc quyết định vận hành riêng.
