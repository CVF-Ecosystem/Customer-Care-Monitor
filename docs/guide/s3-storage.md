> **Tài liệu kế thừa CQA — cần đối chiếu trước khi vận hành.** Trang này chưa được xác minh toàn bộ cho Customer Care Monitor AI. Bản fork chỉ có một workspace, build từ source, và CVF runtime chưa được tích hợp. Xem [kết quả rà soát](/reviews/USER_DOCS_AUDIT_2026-09-26) và [hướng dẫn bắt đầu](/guide/installation).

# Lưu file đính kèm lên S3

Mặc định CQA lưu ảnh, video, tài liệu từ Zalo và Facebook vào đĩa máy chủ. Ảnh chat dồn lên khá
nhanh, chạy lâu là đầy ổ. Chuyển sang S3 để khỏi phải nâng ổ cứng.

**Cấu hình riêng cho từng công ty.** Công ty này để trên S3, công ty kia vẫn lưu trên máy chủ,
không ảnh hưởng nhau — mỗi bên một bucket của riêng mình.

Tính năng lưu trữ dùng giao thức tương thích S3. Khi di chuyển tệp, hãy đối chiếu các điều kiện
ghi có điều kiện và bảo trì bên dưới với dịch vụ, endpoint và bucket đang dùng.

## Xem đang dùng bao nhiêu

Ngay ở đầu **Cài đặt > Lưu trữ file** có dòng cho biết công ty đang chiếm bao nhiêu dung lượng
đĩa máy chủ và bao nhiêu file — căn cứ để quyết định có cần chuyển sang S3 hay chưa.

Con số này đếm riêng cho từng công ty, và vẫn hiển thị sau khi đã bật S3, vì đó chính là phần
file cũ còn nằm lại trên máy chủ. Kết quả được giữ lại một phút nên mở đi mở lại không phải
đếm liên tục.

Kho quá lớn khiến việc đếm chưa xong trong thời gian cho phép thì con số kèm ghi chú
*(chưa đếm hết)* — phần đếm được vẫn hiện, không giấu đi.

## Cấu hình

Vào **Cài đặt > Lưu trữ file**, bật **Dùng S3 cho công ty này**, rồi điền:

| Ô | Ý nghĩa |
|---|---|
| **Địa chỉ dịch vụ** | Endpoint của nhà cung cấp, kèm `https://` |
| **Bucket** | Tên bucket đã tạo sẵn trên dịch vụ |
| **Region** | Tuỳ nhà cung cấp, để trống cũng được |
| **Access Key / Secret Key** | Khoá truy cập, cần đủ quyền đọc, ghi và xoá trên bucket |

Trong **Tuỳ chọn nâng cao** còn hai mục hiếm khi cần: *tiền tố khoá* khi dùng chung bucket với
thứ khác, và *path-style* cho vài nhà cung cấp không hỗ trợ tên bucket ở đầu domain.

Secret Key được mã hoá trước khi lưu. Lần sau mở lại, ô đó hiện dấu chấm — để nguyên là giữ khoá
cũ, chỉ điền khi muốn đổi.

## Phải kiểm tra kết nối mới lưu được

Bấm **Kiểm tra kết nối** trước, nút Lưu chỉ bật lên khi kiểm tra đạt.

Phép kiểm tra chạy trọn một vòng thật: ghi một file nhỏ lên bucket, đọc lại, đối chiếu nội dung,
rồi xoá đi. Cố ý không chỉ thử kết nối — khoá đọc được nhưng không ghi được là chuyện thường
gặp, mà chỉ ping thì vẫn báo "bình thường" rồi tới lúc đồng bộ mới hỏng, không ai biết vì sao.

Hỏng ở đâu thì báo đúng chỗ đó:

| Thông báo | Nghĩa là |
|---|---|
| Sai Access Key hoặc Secret Key | Khoá không đúng |
| Khoá này không đủ quyền trên bucket | Kết nối được nhưng thiếu quyền ghi hoặc xoá |
| Không tìm thấy bucket này trên dịch vụ | Sai tên bucket, hoặc bucket chưa được tạo |
| Không kết nối được tới dịch vụ | Sai endpoint, hoặc mạng chặn |

Máy chủ tự chạy lại phép kiểm tra một lần nữa lúc bấm Lưu, nên không có đường nào lưu được một
cấu hình hỏng.

## Hệ thống đang chạy thì sao

**Bật S3 lên là dùng được ngay, không phải chuyển file cũ trước.**

- File mới đồng bộ về sẽ lên S3
- File cũ vẫn nằm trên đĩa và **vẫn xem được bình thường** — khi đọc, CQA tìm trên S3 trước,
  không thấy thì tìm tiếp trên đĩa
- Việc chuyển file cũ lên S3 làm lúc nào cũng được, không gấp

## S3 trục trặc thì sao

Ảnh mới đồng bộ về mà không ghi được lên S3 — mạng chập, khoá hết hạn, bucket đầy — thì CQA
**ghi tạm xuống máy chủ** chứ không bỏ tấm ảnh đó. Link ảnh bên Zalo và Facebook hết hạn sau ít
lâu, bỏ là mất hẳn không tải lại được.

Log sẽ ghi:

```
[sync] kho chính (s3) không nhận file <khoá>: <lý do> — ghi tạm xuống đĩa,
chạy migrate-files -up để chuyển lên sau
```

Ảnh vẫn hiển thị bình thường trong lúc đó vì CQA đọc S3 trước rồi tìm tiếp trên máy chủ. Sau khi xử
lý sự cố, xem trước các tệp còn trên đĩa rồi làm theo quy trình chép dưới đây.

## Chuyển file cũ lên S3

Chạy trên máy chủ trong thư mục chứa `docker-compose.yml`. Lấy mã workspace từ URL của workspace
hiện tại và thay `<tenant-id>` trong các ví dụ. Bắt đầu bằng bản xem trước khi dịch vụ `app` đang chạy:

```bash
docker compose exec app /app/cqa-server migrate-files -up -tenant <tenant-id>
```

Xem trước chỉ đọc để tính số tệp, số byte và phần còn phải chép. Mã thoát khác 0 báo có xung đột
hoặc tệp không thể kiểm tra. Nếu object đích có cùng tên, lệnh đọc lại nội dung và đối chiếu số
byte cùng SHA-256. Hai bản khác nhau được giữ lại để người vận hành đối chiếu.

Để chép tệp chưa có trên S3, trước hết xác nhận dịch vụ đang dùng áp dụng nguyên tử
`If-None-Match: *` cho thao tác tạo object. Sau khi đã xác nhận khả năng đó cho endpoint và bucket
của workspace, chạy:

```bash
docker compose exec app /app/cqa-server migrate-files -up -apply -tenant <tenant-id> -attest-conditional-create
```

- Cờ xác nhận chỉ dùng theo chiều lên với `-apply` và một `-tenant` cụ thể. Bản xem trước và đối
  chiếu object đã có không cần cờ này. Lượt chép thiếu xác nhận giữ nguyên tệp chưa có object và
  báo lỗi cho tệp đó.
- Mỗi object mới được ghi bằng một PUT có điều kiện, tối đa 5 GiB. Một số dịch vụ có thể áp dụng
  mức thấp hơn. Lệnh giữ bản trên đĩa nếu vượt giới hạn, dịch vụ từ chối thao tác, hoặc kết quả
  đọc lại không rõ ràng. Phép kiểm tra kết nối trong Cài đặt chỉ kiểm tra ghi, đọc và xoá thử, nên
  cần xác nhận riêng khả năng tạo có điều kiện trước khi dùng cờ.
- Nếu object xuất hiện đồng thời, lệnh đọc lại bản đang có để xác minh. Lệnh không ghi đè bản khác
  nội dung. Khi chạy lại sau gián đoạn, các bản trùng nội dung đã đọc và xác minh được bỏ qua.

## Thu hồi dung lượng đĩa

Bước này chỉ thực hiện khi đã sao lưu, kiểm tra khả năng phục hồi, và giữ độc quyền ghi vào tệp
cục bộ và object S3 trong phạm vi chuyển. Dừng mọi bản đang chạy của ứng dụng, kể cả bản cũ hoặc
tiến trình đồng bộ. Dừng công cụ ghi trực tiếp vào ổ đĩa và các dịch vụ có thể sửa hoặc xoá object
trên S3. Khoá theo tệp chỉ phối hợp các tiến trình ứng dụng cùng sử dụng một thư mục gốc và hệ
thống tệp hỗ trợ khoá. Nếu chưa bảo đảm được các điều kiện này, hãy giữ bản trên đĩa.

Ví dụ với cấu hình Compose mặc định, giữ cơ sở dữ liệu đang chạy và dùng cùng volume lưu trữ:

```bash
docker compose stop app
docker compose run --rm --no-deps app migrate-files -up -apply -delete-local -tenant <tenant-id>
```

Nhập `XOA` để xác nhận. Cờ `-yes` chỉ bỏ câu hỏi này. Trước khi xoá từng tệp, lệnh đọc lại object
đích và kiểm tra lại danh tính, số byte và SHA-256 của tệp nguồn trong lúc giữ khoá. Tệp nguồn bị
thay thế, kể cả khi bản thay thế có cùng nội dung, vẫn được giữ lại. Lỗi đọc, lỗi khoá hoặc xung
đột cũng giữ lại tệp liên quan.

Đối chiếu số tệp đã xoá, số byte đã đọc, các nhóm lỗi và mã thoát trước khi kết thúc bảo trì.
Nếu còn tệp chưa có trên S3, xử lý riêng bước chép và xác minh rồi mới chạy lại bước thu hồi.
Khi đã xử lý hoặc chấp nhận giữ lại các tệp lỗi, có thể mở lại ứng dụng bằng `docker compose start app`.

## Quay lại lưu trên máy chủ

Chép tệp về và xác minh lại trước khi đổi cấu hình:

1. **Chép file về trước:**
   ```bash
   docker compose exec app /app/cqa-server migrate-files -down -apply -tenant <tenant-id>
   ```
2. Kiểm tra vài cuộc chat cũ, ảnh vẫn hiện bình thường
3. Tắt công tắc trong **Cài đặt > Lưu trữ file**, xác nhận ở hộp thoại
4. Giữ bản sao dự phòng đến khi đã kiểm tra đầy đủ. Chiều xuống giữ nguyên object trên S3 và từ
   chối `-delete-local` hoặc `-attest-conditional-create`

Tắt trước rồi mới nhớ ra chưa chép cũng không sao: **thông tin S3 được giữ lại** sau khi tắt, nên
`migrate-files -down -apply` vẫn chạy được bình thường, chép xong là ảnh hiện lại.

::: warning
Trong khoảng thời gian đã tắt mà chưa chép về, file nằm trên S3 sẽ **không hiển thị** — chúng vẫn
nằm nguyên trong bucket, không mất. Đừng xoá khoá S3 trong lúc này, vì chép về cần đúng khoá đó.
:::

### Tự chép bằng công cụ khác

Ai quen rclone hay aws-cli thì không cần dùng lệnh của CQA. Khoá file trên S3 trùng đúng đường
dẫn trên máy chủ nên chép thẳng là chạy:

```bash
rclone copy s3:ten-bucket/<mã công ty>/ /var/lib/cqa/files/<mã công ty>/
```

## Ảnh đi đường nào tới trình duyệt

CQA đọc file từ S3 rồi trả về cho trình duyệt, không đưa link S3 ra ngoài. Bucket giữ ở chế độ
riêng tư, không cần mở công khai, và quyền xem vẫn kiểm như cũ: phải đăng nhập, và phải thuộc
đúng công ty sở hữu file.

Đổi lại, lưu lượng ảnh vẫn đi qua máy chủ. Với khối lượng ảnh chat thông thường thì không đáng
kể, bù lại không có đường nào rò link ảnh của khách ra ngoài.
