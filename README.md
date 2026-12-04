# Customer Care Monitor AI

Customer Care Monitor AI giúp người phụ trách chăm sóc khách hàng tìm những cuộc hội thoại cần xem lại. Mỗi bản cài đặt có **một workspace** cho công ty hoặc cá nhân. Trong workspace đó, quản trị viên kết nối các kênh, mời thành viên và phân quyền truy cập.

## Từ hội thoại đến kết quả đánh giá

```mermaid
flowchart TD
    channels["Kênh đã kết nối<br/>Zalo OA · Facebook Messenger · Pancake"]
    inbox["Hội thoại và tin nhắn trong workspace"]
    job["Công việc phân tích<br/>Chọn hội thoại và đặt tiêu chí"]
    quality["Đánh giá chất lượng CSKH"]
    classify["Phân loại nội dung"]
    results["Kết quả theo từng hội thoại"]
    review["Người phụ trách đọc lại hội thoại<br/>và quyết định có cần xử lý"]
    notify["Gửi thông báo ngay hoặc theo lịch"]

    channels -->|Đồng bộ| inbox
    inbox --> job
    job --> quality
    job --> classify
    quality --> results
    classify --> results
    results --> review
    results -->|Nếu đã cấu hình| notify
```

Ví dụ, để kiểm tra việc xử lý khiếu nại, hãy tạo công việc **đánh giá chất lượng** với tiêu chí của nhóm. Nếu chỉ cần biết khách đang hỏi về giao hàng, đổi trả hay thanh toán, hãy dùng **phân loại nội dung**. Khi một kết quả cần chú ý, người phụ trách mở hội thoại gốc để kiểm tra ngữ cảnh trước khi hành động. Workspace cũng ghi nhận chi phí AI và nhật ký hoạt động.

Quy trình rà soát chuyên biệt mặc định tắt. Có thể bật quy trình này cho dữ liệu minh họa theo [hướng dẫn chạy với dữ liệu tổng hợp](docs/reference/INTERVENTION_SYNTHETIC_RUNBOOK.md).

## Chạy lần đầu bằng Docker Compose

Cài Docker có hỗ trợ Compose. Ứng dụng được build trực tiếp từ mã nguồn.

1. Tại thư mục gốc của dự án, tạo `.env` từ `.env.example`. Trên PowerShell dùng `Copy-Item .env.example .env`; trên macOS hoặc Linux dùng `cp .env.example .env`. Nếu đã có `.env`, dùng lại tệp hiện tại.
2. Điền `DB_PASSWORD` và `MYSQL_ROOT_PASSWORD` cho MySQL. Đặt `JWT_SECRET` là chuỗi ngẫu nhiên ít nhất 32 ký tự và `ENCRYPTION_KEY` dài đúng 32 byte.
3. Chạy lệnh sau từ thư mục gốc.

   ```sh
   docker compose up -d --build
   ```

4. Mở [ứng dụng trên máy của bạn](http://localhost:8088). Ở lần đầu, nhập tên công ty hoặc cá nhân và tạo tài khoản quản trị. Ứng dụng tạo workspace cùng với tài khoản này.

Để thử giao diện trước khi kết nối kênh thật, xem [hướng dẫn dữ liệu minh họa](docs/admin/demo-data.md). Các bước cài đặt và vận hành chi tiết có trong [sổ tay sử dụng](https://cvf-ecosystem.github.io/Customer-Care-Monitor/).

## Bên trong bản cài đặt

```mermaid
flowchart LR
    browser["Trình duyệt"]
    proxy["nginx<br/>Cổng HTTP mặc định 8088"]
    app["app<br/>Backend Go phục vụ API và giao diện Vue"]
    db[("db<br/>MySQL 8.0")]
    files[("file_storage<br/>Tệp đính kèm cục bộ")]
    ai["Nhà cung cấp AI đã cấu hình"]

    browser --> proxy --> app
    app -->|Đọc và ghi| db
    app -->|Lưu tệp| files
    app -->|Yêu cầu phân tích| ai
```

Ba dịch vụ `nginx`, `app`, `db` và các volume được khai báo trong [docker-compose.yml](docker-compose.yml). Khi cần chuyển tệp đính kèm sang lưu trữ S3, xem [hướng dẫn lưu trữ](docs/guide/s3-storage.md).

## Phát triển và kiểm tra

| Thành phần | Công cụ | Chạy từ thư mục thành phần |
| --- | --- | --- |
| [Backend](backend/) | Go 1.26 | `go build ./...` để biên dịch. Dùng MySQL dành riêng cho kiểm thử khi chạy `go test -p 1 ./...`. |
| [Frontend](frontend/) | Vue, Node.js 24 | `npm ci` để cài phụ thuộc, `npm test` để chạy test, `npm run build` để kiểm tra kiểu và đóng gói. |

Tham khảo [workflow kiểm thử backend](.github/workflows/backend.yml) để cấu hình `TEST_DB_DSN`. Khi chuyển sang máy khác, dùng [hướng dẫn tiếp tục dự án](docs/reference/CVF_PROJECT_PORTABLE_CONTINUATION.md).

[Blackbird081](https://github.com/Blackbird081) định hướng và phát triển sản phẩm với sự hỗ trợ của Claude và Codex. Quy trình thay đổi mã và tài liệu được ghi trong [AGENTS.md](AGENTS.md). Phần tích hợp CVF vào luồng AI khi ứng dụng chạy đang ở giai đoạn thiết kế. Xem [định hướng sản phẩm](docs/PRODUCT_DIRECTION.md).

## Giấy phép

Dự án sử dụng [giấy phép MIT](LICENSE). Giữ các thông báo bản quyền theo điều khoản trong tệp giấy phép.
