# Roadmap khắc phục bảy phát hiện trong Customer Care Monitor

Status: PLAN

Ngày 03/12/2026, chủ dự án đồng ý với roadmap và thứ tự ưu tiên theo ba đợt dưới đây. Gói đầu tiên chuyển sang soạn [SPEC F01](../specs/CR7_F01_JOB_OUTPUT_CREDENTIALS_2026-12-03.md). Các quyết định nghiệp vụ về lịch gửi ở F06 vẫn thuộc checkpoint của gói đó.

Ngày 03/12/2026. Baseline đánh giá là `4b44fd90cee34bc122db8d858e6c9667f22838d0`. Người nhận là chủ sản phẩm, người vận hành và nhóm phát triển. Mục tiêu là bảo vệ khóa và dữ liệu đã lưu, gắn kết quả đúng hội thoại, gửi đúng lịch và bảo đảm lời mời thành công thực sự cấp quyền vào workspace.

## Design Control Gate

Chủ sản phẩm yêu cầu lập kế hoạch cho đúng bảy phát hiện. Cả bảy đang mở. Mức ưu tiên dưới đây phản ánh ảnh hưởng sản phẩm. Mỗi work order sẽ phân loại riêng rủi ro thực thi. Kế hoạch dùng dữ liệu tổng hợp trong môi trường cô lập cho các ca nghiệm thu. Dữ liệu vận hành, đổi khóa thật, xóa bản gốc, gửi tới người nhận thật và triển khai sản xuất thuộc quyết định vận hành riêng.

Mốc sản phẩm hiện hành là R160/FREEZE. M2-04 còn phần sau đồng bộ và phạm vi các đường xử lý được bật. R139/M3, R151, R154/RC-01, VN-15 và checkpoint Facebook/Zalo OA giữ chủ sở hữu, ngân sách và trạng thái theo [handoff R160](../../CVF_SESSION/handoffs/AGENT_HANDOFF_R160_M2_OPENAI_RERUN_2026-12-01.md). Khi chuẩn bị dispatch, Orchestrator đối chiếu phạm vi sửa với các tiêu chí đang giữ, đặc biệt F03/F05 với các đường AI. Chỉ dùng bằng chứng R160 cho đúng revision, cấu hình và đường gọi đã được nghiệm thu.

## Tiêu chí nghiệm thu đề xuất

| ID | Kết quả quan sát được | Bằng chứng cần có trên revision sửa |
| --- | --- | --- |
| F01 | Người đọc được thông tin công việc nhưng không nhận token Telegram hay mật khẩu SMTP. Người có quyền sửa vẫn giữ hoặc thay bí mật của đúng đầu ra. | Kiểm tra phản hồi HTTP cho danh sách, chi tiết, tạo, công cụ MCP `cqa_list_jobs` và các nơi lồng dữ liệu công việc, với đầu ra cũ/mới và chuỗi đánh dấu tổng hợp. Sửa tên, sắp lại hai đầu ra, thay khóa và đọc lại. Kiểm tra bộ gửi còn dùng đúng bí mật qua đích thử cô lập. |
| F02 | Xóa demo chỉ loại bản ghi chứng minh được thuộc lần nhập mẫu. Kênh, hội thoại, công việc do người dùng tạo và cấu hình thật còn nguyên. | So sánh ID, nội dung và số lượng trước/sau trên workspace chỉ có demo, workspace hỗn hợp và dữ liệu cũ thiếu nguồn gốc. Với quan hệ mơ hồ, lỗi giữa giao dịch hoặc xung đột với đồng bộ, kiểm tra không có thay đổi từng phần. Xóa lặp có kết quả ổn định. |
| F03 | Chỉ tái dùng khóa khi đúng nhà cung cấp và đích đã lưu. Đổi đích với ô khóa đang che bị từ chối trước khi ghi cấu hình hoặc gửi yêu cầu. | Kiểm tra đổi riêng model, đổi nhà cung cấp, đổi máy chủ tùy chỉnh, nhập khóa mới, lỗi ghi giữa chừng và lượt chạy đồng thời với lúc lưu. Kiểm tra thêm tải danh mục model khi cache trống, làm mới thủ công và làm mới nền. Mỗi đường đọc luôn nhận một bộ cấu hình hoàn chỉnh. Với hai đích kiểm thử cô lập, xác nhận đích mới không nhận khóa đánh dấu của đích cũ. |
| F04 | Chỉ xóa bản cục bộ sau khi xác nhận đúng nội dung của bản từ xa và tệp nguồn vẫn là bản đã kiểm tra. | Qua đường CLI, tạo hai tệp cùng kích thước nhưng khác bytes, trường hợp trùng nội dung, lỗi đọc S3, nguồn thay đổi lúc chuyển và lần chạy lại sau gián đoạn. Kiểm tra bytes thực tế ở hai bên, số tệp đã xóa và mã thoát. Chế độ xem trước giữ nguyên cả hai bản. |
| F05 | Mỗi kết quả trong lô nhiều hội thoại phải xác định được đúng một hội thoại đầu vào trước khi ghi điểm, nhận xét hoặc snapshot. | Lô đúng ID lưu đúng cặp hội thoại–kết quả. Lô thiếu, null, trùng ID giữa các phần tử, khai báo hai khóa `conversation_id` trong một phần tử, thừa hoặc sai ID bị từ chối trước lần ghi kết quả đầu tiên. Với hợp đồng giữ thứ tự hiện hành, lô đảo thứ tự cũng bị từ chối. Ca hai điểm PASS khác nhau và ca phân loại không có nhãn phải phát hiện được ghép sai. Lô lỗi còn đủ điều kiện xét lại. |
| F06 | Người dùng tạo, sửa, tải lại được lịch gửi; thời điểm và số lần giao khớp với lựa chọn ngay, một lần, cron hoặc tắt. | Tách lịch phân tích khỏi lịch gửi. Kiểm tra trước/đúng hạn, múi giờ workspace, sửa sang tắt khi còn chờ, khởi động lại, hai worker cùng nhận việc và lỗi gửi chưa rõ kết quả. Kiểm tra giờ nhận và số lần nhận ở đích thử, đối chiếu manifest/receipt và xử lý bản ghi cũ. |
| F07 | HTTP thành công tương ứng với một thành viên có quyền đã yêu cầu. Tài khoản mới đăng nhập được. Lỗi tạo tài khoản hoặc membership không để lại dữ liệu dở dang. | Kiểm tra mật khẩu 72/73 byte, ký tự nhiều byte, tài khoản mới/có sẵn, hai lời mời đồng thời và lỗi ghi membership. Kiểm tra quyền thực tế sau đăng nhập, một membership duy nhất và mật khẩu cũ còn dùng được với tài khoản đã tồn tại. |

## Dispatch Boundary

**Đợt 1 — Ngăn lộ khóa và mất dữ liệu.** Chuẩn bị SPEC F01 trước vì luồng đọc thông thường đã đi qua trường chứa bí mật. F02 là gói kế tiếp cùng ưu tiên. F03 và F04 có thể tiến hành song song khi đã đối chiếu quyền thực thi và giao diện dùng chung. Mỗi gói có bằng chứng và review riêng.

- **F01 · Đọc và sửa công việc.** Dùng kiểu phản hồi API chỉ công khai trạng thái đã cấu hình. Tách dữ liệu hiển thị khỏi cấu hình nội bộ mà dispatcher sử dụng. SPEC khóa ngữ nghĩa giữ/thay/xóa bí mật, gồm output cũ lưu dưới dạng JSON bọc chuỗi và chỉnh nhiều đích cùng loại. Nếu đổi cách lưu, thiết kế đường đọc tương thích và một bước chuyển có thể chạy lại trước khi loại dữ liệu cũ. [Job handlers](../../backend/api/handlers/jobs.go) · [Biểu mẫu đầu ra](../../frontend/src/components/JobWizard/StepOutput.vue) · [Đọc manifest](../../backend/notifications/delivery_manifest.go)
- **F02 · Xóa dữ liệu mẫu.** Tái dùng `IsDemoFixture` của kênh. Truy vết từng nhóm bản ghi do importer tạo, đặc biệt công việc và dữ liệu con được người dùng thêm sau import. Tín hiệu ở cấp tenant hoặc tên giống mẫu không đủ để kết luận quyền xóa. Nếu chưa phân biệt được nguồn gốc, từ chối toàn bộ thao tác trước khi ghi và giải thích trên UI. Giữ khóa giao dịch và kiểm tra lịch sử can thiệp hiện có. [Import/reset](../../backend/api/handlers/demo.go) · [Quy ước fixture](../specs/RUNTIME_DEMO_CHANNEL_SYNC_ADMISSION_S1_2026-09-29.md) · [Cam kết với người dùng](../admin/demo-data.md)
- **F03 · Khóa AI theo đích.** Chuẩn hóa danh tính đích từ provider và endpoint có hiệu lực, bao gồm endpoint mặc định. Xác thực trước rồi ghi provider, endpoint, model và khóa trong cùng giao dịch. Cả đường thử khóa và đường chạy phải đọc cùng một phiên bản cấu hình. Với cấu hình cũ, chỉ tái sử dụng khi xác định được liên kết hiện tại. Dùng lại cơ chế mã hóa sẵn có. [Cài đặt](../../backend/api/handlers/settings.go) · [Đường chạy](../../backend/engine/analyzer.go) · [Form AI](../../frontend/src/views/Settings.vue)
- **F04 · Di chuyển tệp.** Giữ thao tác chép và thu hồi dung lượng tách biệt. So sánh digest nội dung bằng thuật toán chung cho hai bên. Khi backend S3 không cho checksum đáng tin cậy, dùng đường đọc lại hoặc giữ bản nguồn. Hai bản khác nhau cùng tên phải được báo là xung đột trước thao tác xóa. Sau khi đã xóa nguồn, chỉ có thể phục hồi từ bản đã xác minh hoặc bản sao lưu. SPEC chọn cơ chế bảo vệ tệp đang thay đổi, đo số byte phải đọc và ghi rõ ảnh hưởng tới thời gian dọn kho. [Migrate](../../backend/storage/migrate.go) · [Test hiện có](../../backend/storage/migrate_test.go) · [Hướng dẫn CLI](../guide/s3-storage.md)

**Đợt 2 — Gắn đánh giá đúng hội thoại.** F05 là ưu tiên cao. Có thể chuẩn bị SPEC trong đợt 1. Trước khi nhập thay đổi, tích hợp với F03 trên cùng revision nếu cả hai chạm luồng phân tích. Đối chiếu hợp đồng prompt và test đang chấp nhận lô không ID. Xác thực tập ID trước khi publish bất kỳ kết quả nào. Giữ hành vi một hội thoại khi xác định được duy nhất đầu vào. Nhật ký chi phí vẫn phản ánh lượt gọi đã tiêu thụ. Kết quả lịch sử thiếu bằng chứng ghép cặp giữ trạng thái chưa xác minh; việc chấm lại cần phạm vi và ngân sách riêng. [Prompt](../../backend/ai/prompts.go) · [Bộ kiểm tra](../../backend/engine/result_validation.go) · [Test cần đổi](../../backend/engine/result_validation_test.go)

**Đợt 3 — Khôi phục hành vi đã hứa với người dùng.** F06 phụ thuộc hợp đồng đầu ra của F01. F07 độc lập và có thể nhận sớm khi có worker trống.

- **F06 · Gửi đúng lịch.** Ngày 03/12/2026, chủ sản phẩm duyệt gửi riêng từng lượt phân tích. Sau khi khởi động lại, chỉ gửi bù một lần cho lượt đã đến hạn và chắc chắn chưa gửi. Nếu kết quả giao chưa rõ, giữ lượt để người vận hành kiểm tra. Khi tắt lịch hoặc đổi đích, hủy các lượt đang chờ và ghi lý do. SPEC chốt đích nhận và phiên cấu hình ở thời điểm xếp hàng hoặc giao, cách xử lý khi đổi đích/khóa, đổi lịch hoặc tắt lúc đang chờ. Sửa cả hợp đồng create/update, định dạng giờ từ `datetime-local` và đường chạy sau khi phân tích. Dùng lại manifest đóng băng đích, cơ chế nhận quyền gửi và biên nhận hiện có. Sau restart, lần giao chưa rõ kết quả cần được phân biệt với lần chắc chắn chưa gửi để tránh gửi trùng. [Chọn lịch](../../frontend/src/components/JobWizard/StepOutputSchedule.vue) · [Cập nhật job](../../backend/api/handlers/jobs.go) · [Giao thông báo](../../backend/notifications/dispatcher.go)
- **F07 · Mời thành viên.** Dùng chung kiểm tra giới hạn byte của bcrypt, xử lý lỗi hash và ghi tài khoản cùng membership trong một transaction. Dựa vào khóa duy nhất hiện có khi hai lời mời tranh chấp. Tách lỗi đọc DB khỏi trường hợp chưa có tài khoản; giữ quy tắc mời tài khoản đã tồn tại. [Handler mời](../../backend/api/handlers/users.go) · [Luật mật khẩu](../../backend/pkg/password/password.go) · [Khóa membership](../../backend/db/models/user.go)

## Các đường cần kiểm tra trước khi chốt SPEC

- **F01.** Bổ sung MCP `cqa_list_jobs` và phản hồi tạo job vào cùng hợp đồng dữ liệu công khai. Log/test chỉ dùng giá trị đánh dấu. Bản vá bảo vệ phản hồi trong tương lai. Nếu có bản cài từng dùng các đầu ra này, người vận hành đánh giá phạm vi lộ và quyết định luân chuyển khóa. Quay lui mã không thu hồi được khóa đã được trả về. [MCP handlers](../../backend/mcp/handlers.go)
- **F02.** Import đang ghi lại toàn bộ `Tenant.Settings` khi đặt cờ demo. Đối chiếu các khóa cài đặt từ trước import tới sau reset. Khi chưa xác định được chủ sở hữu của job hoặc log cũ, giữ dữ liệu và báo rõ lý do. Rollback transaction bảo vệ lần xóa lỗi; phục hồi dữ liệu sau khi đã commit đòi hỏi bản sao lưu đã kiểm tra.
- **F03.** Bao phủ cả tải danh mục model khi cache trống, làm mới nền và nút làm mới. Kiểm tra callback đang chạy khi người dùng đổi đích; kết quả từ đích cũ phải gắn đúng phiên cấu hình. Các hàm lưu cài đặt phải trả lỗi ghi cho transaction xử lý. [Danh mục model](../../backend/api/handlers/ai_models.go)
- **F06.** Nếu gửi trễ chưa sẵn sàng, SPEC có thể đề xuất bản giảm thiểu sớm: báo rõ chế độ chưa hỗ trợ ở cả API và UI, giữ tác vụ đã hẹn ở trạng thái chờ có thể kiểm tra. Product Owner quyết định cách chuyển lịch đã lưu. Chỉ đóng F06 khi lịch thực sự được thực thi theo tiêu chí.

## Trách nhiệm, bằng chứng và quyết định

Orchestrator quản lý thứ tự, phụ thuộc và đối chiếu `docs/milestone-coverage-authority.json` trước dispatch. Mỗi finding đi qua SPEC, work order giới hạn đường sửa/tác động, BUILD, REVIEW độc lập và FREEZE. Phân công đề xuất theo yêu cầu của chủ dự án: Terra 6.1 High chuẩn bị fixture, giao diện và gói F07; Sol 6.2 Medium xử lý hợp đồng bí mật, transaction, storage, batch và scheduler; Sol 6.2 High review độc lập. Người thực hiện một gói không tự duyệt gói đó.

| Checkpoint | Bằng chứng và người quyết định | Kết quả |
| --- | --- | --- |
| Trước dispatch từng gói | Orchestrator kiểm tra baseline, nguồn thẩm quyền, toàn bộ tiêu chí liên quan, phần còn lại có người chịu trách nhiệm, SPEC và work order qua gate với đúng packet. | Mở BUILD trong phạm vi đã duyệt hoặc chuyển câu hỏi còn thiếu cho đúng chủ sở hữu. Quyết định F06 chỉ chặn phần phụ thuộc F06. |
| Khi worker trả kết quả | Reviewer kiểm tra đường vào sản phẩm, dữ liệu cũ, lỗi giữa chừng, test tái hiện trước/sau trên revision ghi rõ và bằng chứng đọc lại sau thao tác. Fixture UI chỉ chứng minh giao diện. | Chấp nhận đúng tiêu chí hoặc trả finding cụ thể. Khi một lần sửa hoàn tất vẫn không đạt mục tiêu, Orchestrator ghi lần sửa, bằng chứng và chi phí, rồi audit nguyên nhân theo R139 trước lần sửa phụ thuộc. |
| Khi tích hợp các gói | Reviewer kiểm lại F01 với F06 trên job có cấu hình cũ, F03 với F05 trên cùng luồng phân tích, và F02 trên workspace chứa cả dữ liệu mẫu lẫn công việc do người dùng tạo. | Closer đối chiếu đủ F01–F07 trên revision tích hợp. Tiêu chí thiếu bằng chứng giữ OPEN và có người nhận tiếp. |

Kiểm thử chức năng dùng API, DB, filesystem hoặc dịch vụ thử cô lập theo tác động từng gói. Nếu cần kết luận về AI/provider hay CVF kiểm soát hành vi AI ở runtime, work order phải có phạm vi gọi thật, ngân sách, request/response đã làm sạch và review độc lập. Không tái dùng lượt gọi đã tiêu thụ của R160. Bảy tiêu chí được nghiệm thu sẽ khép phạm vi khắc phục của review này. Quyết định phát hành sản phẩm thuộc [kế hoạch nghiệm thu sản phẩm](CCMA_DELIVERY_ACCEPTANCE_PLAN_2026-10-21.md).

## Trạng thái máy đọc được

Local đăng ký CR7 theo bảng tiêu chí đã được chủ dự án đồng ý. Cả bảy tiêu chí vẫn mở; work order F01 cần SPEC và review độc lập trước dispatch.

```cvf-milestone-coverage-json
{
  "schemaVersion": "cvf.milestoneCoverage@1.0.0",
  "authority": {
    "path": "docs/roadmaps/CCMA_CODE_REVIEW_REMEDIATION_2026-12-03.md",
    "heading": "## Tiêu chí nghiệm thu đề xuất",
    "sha256": "678bf3d624a7fd2bf8c2554ff6f3a96f5909096d41109aff7d0ddc2f72e56f92"
  },
  "milestone": {
    "id": "CR7",
    "consumer": "Workspace owner and operators",
    "outcome": "Resolve the seven findings against the listed acceptance criteria",
    "checkpoint": {
      "trigger": "Before each implementation dispatch",
      "owner": "ORCHESTRATOR",
      "decision": "Admit bounded scope and retain ownership of remaining criteria"
    }
  },
  "phase": "PLAN",
  "action": {
    "kind": "PLAN",
    "selected": [],
    "owner": "ORCHESTRATOR",
    "output": "docs/work_orders/CCMAI_RUNTIME_161_F01_JOB_OUTPUT_CREDENTIALS.md",
    "budgetMinutes": 60,
    "stop": "Stop on scope drift or unresolved SPEC and authority",
    "next": "Complete F01 SPEC and work order, then independent pre-dispatch review"
  },
  "rows": [
    {
      "id": "F01",
      "state": "NOT_STARTED",
      "gap": "F01 implementation and acceptance evidence remain open",
      "owner": "ORCHESTRATOR",
      "destination": "Separate governed F01 work order and independent review",
      "evidence": []
    },
    {
      "id": "F02",
      "state": "NOT_STARTED",
      "gap": "F02 implementation and acceptance evidence remain open",
      "owner": "ORCHESTRATOR",
      "destination": "Separate governed F02 work order and independent review",
      "evidence": []
    },
    {
      "id": "F03",
      "state": "NOT_STARTED",
      "gap": "F03 implementation and acceptance evidence remain open",
      "owner": "ORCHESTRATOR",
      "destination": "Separate governed F03 work order and independent review",
      "evidence": []
    },
    {
      "id": "F04",
      "state": "NOT_STARTED",
      "gap": "F04 implementation and acceptance evidence remain open",
      "owner": "ORCHESTRATOR",
      "destination": "Separate governed F04 work order and independent review",
      "evidence": []
    },
    {
      "id": "F05",
      "state": "NOT_STARTED",
      "gap": "F05 implementation and acceptance evidence remain open",
      "owner": "ORCHESTRATOR",
      "destination": "Separate governed F05 work order and independent review",
      "evidence": []
    },
    {
      "id": "F06",
      "state": "NOT_STARTED",
      "gap": "F06 implementation and acceptance evidence remain open",
      "owner": "ORCHESTRATOR",
      "destination": "Separate governed F06 work order and independent review",
      "evidence": []
    },
    {
      "id": "F07",
      "state": "NOT_STARTED",
      "gap": "F07 implementation and acceptance evidence remain open",
      "owner": "ORCHESTRATOR",
      "destination": "Separate governed F07 work order and independent review",
      "evidence": []
    }
  ],
  "supportingWork": [],
  "conclusions": {
    "tranche": "PENDING",
    "trancheSummary": "Planning and F01 preparation in progress",
    "trancheEvidence": [],
    "product": "PENDING",
    "productSummary": "All seven findings require implementation and acceptance",
    "acceptance": [],
    "owner": "ORCHESTRATOR"
  }
}
```
