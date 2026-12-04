package cli

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/config"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db/models"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/storage"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/storagecfg"
)

// MigrateFiles chuyển file đính kèm giữa đĩa máy chủ và S3.
func MigrateFiles(args []string) error {
	fs := flag.NewFlagSet("migrate-files", flag.ContinueOnError)
	tenantID := fs.String("tenant", "", "mã công ty cần chuyển; bỏ trống là làm mọi công ty đã bật S3")
	lenS3 := fs.Bool("up", false, "chép từ máy chủ lên S3 (mặc định)")
	veMayChu := fs.Bool("down", false, "chép ngược từ S3 về máy chủ")
	apply := fs.Bool("apply", false, "thực sự chép; bỏ trống là chỉ xem trước")
	deleteLocal := fs.Bool("delete-local", false, "chỉ dùng với -up: xoá bản trên máy chủ sau khi đã chắc chắn có trên S3")
	assumeYes := fs.Bool("yes", false, "bỏ qua bước gõ xác nhận khi xoá")
	attestCreate := fs.Bool("attest-conditional-create", false, "xác nhận dịch vụ S3 hỗ trợ tạo mới có điều kiện; chỉ dùng với -apply và -tenant theo chiều lên")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("parsing flags: %w", err)
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("migrate-files chỉ nhận các tuỳ chọn đã khai báo")
	}

	// Ghi cả hai chiều thì báo lỗi chứ không tự đoán.
	if *lenS3 && *veMayChu {
		return fmt.Errorf("chọn một chiều thôi: -up hoặc -down")
	}
	if *veMayChu && *deleteLocal {
		return fmt.Errorf("-delete-local chỉ dùng với chiều lên; chiều xuống cố ý không đụng gì tới bucket")
	}
	if *attestCreate && (*veMayChu || !*apply || strings.TrimSpace(*tenantID) == "") {
		return fmt.Errorf("-attest-conditional-create chỉ dùng khi chép lên với -apply và chỉ định -tenant")
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}
	if err := db.Connect(cfg.DSN(), cfg.IsProduction()); err != nil {
		return fmt.Errorf("không kết nối được cơ sở dữ liệu")
	}
	defer db.Close()

	congTy, err := danhSachCongTy(cfg, *tenantID, *veMayChu)
	if err != nil {
		return err
	}
	if len(congTy) == 0 {
		if *veMayChu {
			return fmt.Errorf("không có công ty nào còn thông tin S3 đã lưu — chép về cần đúng khoá đó, nếu đã xoá thì phải điền lại trong Cài đặt > Lưu trữ file")
		}
		return fmt.Errorf("không có công ty nào đang bật S3 — bật trong Cài đặt > Lưu trữ file trước đã")
	}

	ctx := context.Background()
	opts := storage.MigrateOptions{
		Apply:                   *apply,
		DeleteLocal:             *deleteLocal,
		StorageRoot:             cfg.StorageLocalDir,
		AttestConditionalCreate: *attestCreate,
	}
	for _, ct := range congTy {
		if err := chuyenMotCongTy(ctx, ct, *veMayChu, *assumeYes, opts); err != nil {
			return err
		}
	}
	return nil
}

// congTyCanChuyen là một công ty đã bật S3.
type congTyCanChuyen struct {
	ID     string
	Ten    string
	Bucket string
	Store  storage.Store
}

// danhSachCongTy chọn các công ty cần xử lý.
//
// Chiều lên chỉ làm cho công ty đang bật S3. Chiều xuống thì xét theo "còn
// thông tin S3 đã lưu" chứ không xét công tắc: tắt S3 xong mới nhớ ra chưa chép
// file về là tình huống thường gặp nhất, mà lúc đó công tắc đã ở local rồi.
func danhSachCongTy(cfg *config.Config, chiMot string, veMayChu bool) ([]congTyCanChuyen, error) {
	var tenants []models.Tenant
	q := db.DB.Model(&models.Tenant{})
	if chiMot != "" {
		q = q.Where("id = ?", chiMot)
	}
	if err := q.Find(&tenants).Error; err != nil {
		return nil, fmt.Errorf("không đọc được danh sách công ty")
	}

	var out []congTyCanChuyen
	for _, t := range tenants {
		sc, err := storagecfg.Load(cfg, t.ID)
		if err != nil {
			return nil, fmt.Errorf("không đọc được cấu hình lưu trữ của công ty %s", t.Name)
		}
		if veMayChu {
			// Đủ thông tin để đăng nhập vào bucket là làm được.
			if sc.S3Endpoint == "" || sc.S3Bucket == "" || sc.S3AccessKey == "" || sc.S3SecretKey == "" {
				continue
			}
		} else if strings.ToLower(sc.Backend) != "s3" {
			continue
		}
		st, err := storage.NewS3(sc)
		if err != nil {
			return nil, fmt.Errorf("cấu hình S3 không hợp lệ cho công ty %s", t.Name)
		}
		out = append(out, congTyCanChuyen{ID: t.ID, Ten: t.Name, Bucket: sc.S3Bucket, Store: st})
	}
	return out, nil
}

func chuyenMotCongTy(ctx context.Context, ct congTyCanChuyen, veMayChu, assumeYes bool, opts storage.MigrateOptions) error {
	// File của mỗi công ty nằm trong thư mục con mang tên công ty đó, nên chỉ
	// quét đúng phần của họ.
	localDir := filepath.Join(opts.StorageRoot, ct.ID)
	opts.KeyPrefix = ct.ID

	chieu := "từ máy chủ lên S3"
	nguon := "File trên máy chủ       "
	daCo := "Đã xác minh trên S3     "
	if veMayChu {
		chieu = "từ S3 về máy chủ"
		nguon = "File trên S3            "
		daCo = "Đã có trên máy chủ, bỏ qua"
	}

	fmt.Printf("Chuyển file đính kèm %s\n", chieu)
	fmt.Println(strings.Repeat("-", 52))
	fmt.Printf("Công ty            : %s\n", ct.Ten)
	fmt.Printf("Thư mục trên máy chủ: %s\n", localDir)
	fmt.Printf("Bucket             : %s\n\n", ct.Bucket)

	chay := func(options storage.MigrateOptions, progress func(storage.MigrateStats)) (storage.MigrateStats, error) {
		operation, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
		defer stop()
		if veMayChu {
			return storage.MigrateRemoteToLocal(operation, ct.Store, localDir, options, progress)
		}
		return storage.MigrateLocalToRemote(operation, ct.Store, localDir, options, progress)
	}

	// Luôn xem trước để biết khối lượng, kể cả khi đã truyền -apply.
	plan, err := chay(storage.MigrateOptions{StorageRoot: opts.StorageRoot, KeyPrefix: opts.KeyPrefix}, nil)
	fmt.Printf("%s : %d (%s)\n", nguon, plan.Scanned, khoiLuong(plan.BytesTotal))
	fmt.Printf("%s : %d\n", daCo, plan.AlreadyOK)
	fmt.Printf("Cần chép                 : %d (%s)\n", plan.Scanned-plan.AlreadyOK-plan.Failed, khoiLuong(plan.BytesToDo))
	inKetQuaKiemTra(plan)
	if err != nil || ctx.Err() != nil {
		return fmt.Errorf("không hoàn thành bước xem trước")
	}
	if !opts.Apply && plan.Failed > 0 {
		return fmt.Errorf("xem trước gặp lỗi với %d file", plan.Failed)
	}

	if plan.Scanned == 0 {
		fmt.Println("\nKhông có file nào để chuyển. Không cần làm gì.")
		return nil
	}

	if !opts.Apply {
		fmt.Println("\nĐây là bản xem trước, chưa chép gì.")
		fmt.Println("Chạy lại kèm -apply để chép thật.")
		return nil
	}

	if opts.DeleteLocal && !assumeYes {
		fmt.Printf("\nCó %d file cần kiểm tra. Chỉ xoá bản trên đĩa sau khi xác minh nội dung và tệp nguồn.\n", plan.Scanned)
		fmt.Println("Hãy sao lưu và dừng mọi tiến trình có thể thay đổi tệp hoặc object trong phạm vi chuyển.")
		fmt.Print("Gõ XOA rồi Enter để tiếp tục: ")
		answer, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		if strings.TrimSpace(answer) != "XOA" {
			fmt.Println("Đã huỷ, không đụng gì.")
			return nil
		}
	}

	fmt.Println()
	st, err := chay(opts,
		func(s storage.MigrateStats) {
			fmt.Printf("\r  đã xử lý %d/%d file", s.Scanned, plan.Scanned)
		})
	fmt.Println()
	fmt.Printf("\nĐã chép   : %d file\n", st.Copied)
	fmt.Printf("Bỏ qua    : %d file (đã có sẵn)\n", st.AlreadyOK)
	if opts.DeleteLocal {
		fmt.Printf("Đã xoá đĩa: %d file\n", st.Deleted)
	}
	inKetQuaKiemTra(st)
	if err != nil || ctx.Err() != nil {
		return fmt.Errorf("không hoàn thành lượt chuyển file")
	}
	if st.Failed > 0 {
		return fmt.Errorf("%d file chưa chuyển được", st.Failed)
	}
	if !opts.DeleteLocal && !veMayChu {
		fmt.Println("\nBản trên máy chủ vẫn còn. Kiểm tra ảnh hiển thị bình thường vài ngày rồi")
		fmt.Println("chỉ chạy lại kèm -delete-local trong thời gian bảo trì đã dừng các tiến trình ghi.")
	}
	if veMayChu {
		fmt.Println("\nBucket không bị đụng tới. Tắt S3 trong Cài đặt > Lưu trữ file lúc nào cũng được.")
	}
	return nil
}

func inKetQuaKiemTra(st storage.MigrateStats) {
	fmt.Printf("Đã đọc trên đĩa         : %d B\n", st.BytesReadLocal)
	fmt.Printf("Đã đọc trên S3          : %d B\n", st.BytesReadRemote)
	if st.Failed == 0 {
		return
	}
	fmt.Printf("Không xử lý được        : %d file\n", st.Failed)
	fmt.Printf("Xung đột nội dung       : %d file\n", st.Conflicts)
	fmt.Printf("Chưa xác nhận tạo mới   : %d file\n", st.AttestationRequired)
	fmt.Printf("Nguồn đã thay đổi       : %d file\n", st.SourceChanged)
	fmt.Printf("Không xác minh được     : %d file\n", st.VerificationFailures)
	fmt.Printf("Tạo mới có điều kiện bị từ chối: %d file\n", st.UnsupportedCondition)
	fmt.Printf("Không khoá được tệp     : %d file\n", st.LockFailures)
}

func khoiLuong(b int64) string {
	switch {
	case b >= 1<<30:
		return fmt.Sprintf("%.1f GB", float64(b)/float64(1<<30))
	case b >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(b)/float64(1<<20))
	case b >= 1<<10:
		return fmt.Sprintf("%.1f KB", float64(b)/float64(1<<10))
	default:
		return fmt.Sprintf("%d B", b)
	}
}
