> **Tài liệu kế thừa CQA — cần đối chiếu trước khi vận hành.** Trang này chưa được xác minh toàn bộ cho Customer Care Monitor AI. Bản fork chỉ có một workspace, build từ source, và CVF runtime chưa được tích hợp. Xem [kết quả rà soát](/reviews/USER_DOCS_AUDIT_2026-09-26) và [hướng dẫn bắt đầu](/guide/installation).

# Dữ liệu demo

CQA cung cấp bộ dữ liệu demo gồm **220 cuộc hội thoại mẫu** từ kịch bản quán coffee. Giúp bạn trải nghiệm đầy đủ tính năng trước khi kết nối kênh chat thật.

Mẫu được tạo trong `backend/api/handlers/demo.go`. Khi import, ứng dụng lưu chúng vào MySQL của workspace hiện tại (schema mặc định `CCMA`), chủ yếu ở các bảng `channels`, `conversations`, `messages`, `jobs`, `job_runs` và `job_results`; tên kênh trên giao diện được đọc từ database này. Sửa mẫu trong source chỉ ảnh hưởng lần import sau khi backend được build/deploy lại; dữ liệu đã import cần được cập nhật riêng.

## Import dữ liệu demo

### Từ Dashboard

Khi công ty chưa có dữ liệu, Dashboard sẽ hiển thị banner:

> "Bạn chưa có dữ liệu. Import dữ liệu demo để trải nghiệm?"

Bấm **Import dữ liệu demo**.

### Dữ liệu demo bao gồm

- **220 cuộc hội thoại** mẫu (đa dạng kịch bản: khiếu nại, hỏi giá, đặt bàn, góp ý...)
- **Kênh chat giả lập** để chứa dữ liệu
- Tin nhắn có nội dung thực tế bằng tiếng Việt

Sau khi import, bạn có thể:
1. Xem tin nhắn trong menu **Tin nhắn**
2. Tạo công việc QC hoặc Phân loại
3. Chạy phân tích AI
4. Xem kết quả, xuất CSV/Excel
5. Xem Dashboard với dữ liệu

## Xóa dữ liệu mẫu

Trên Dashboard, chọn **Xóa dữ liệu mẫu** và xác nhận lần nhập hiện tại. Ứng dụng chỉ xóa các bản ghi chứng minh được thuộc lần nhập mẫu đó; dữ liệu và cài đặt khác được giữ lại. Một yêu cầu lặp sau khi dữ liệu mẫu đã được xóa có kết quả ổn định.

Nếu dữ liệu mẫu đã thay đổi, đang được sử dụng, hoặc có dữ liệu khác tham chiếu tới dữ liệu mẫu, hệ thống từ chối thao tác và giữ nguyên dữ liệu. Hãy kiểm tra tình trạng sử dụng rồi tải lại trước khi thực hiện lại.

Các bản nhập cũ có thể không có thông tin để xác định chính xác dữ liệu thuộc lần nhập. Khi Dashboard thông báo không thể xác định dữ liệu an toàn, không có thao tác xóa tự động. Quản trị viên cần quyết định một quy trình xử lý riêng, dựa trên bản sao lưu đã kiểm tra; không xóa rộng toàn workspace để thay thế.

Nếu cửa sổ xác nhận được mở trước khi dữ liệu mẫu thay đổi, yêu cầu cũ sẽ không xóa lần nhập mới. Hãy đóng cửa sổ, tải lại trạng thái và xem lại trước khi xác nhận.

## Kịch bản trải nghiệm đề xuất

1. **Import demo** → Xem tin nhắn
2. **Cấu hình AI** (nếu chưa) → Nhập API key
3. **Tạo công việc QC** → Dùng mẫu quy tắc CSKH → Chạy thử
4. **Tạo công việc Phân loại** → Thêm nhãn: Khiếu nại, Góp ý, Hỏi giá, Đặt bàn → Chạy thử
5. **Xem kết quả** → So sánh 2 loại kết quả
6. **Xuất CSV/Excel** → Kiểm tra nội dung file
7. **Xóa demo** → Bắt đầu dùng thật
