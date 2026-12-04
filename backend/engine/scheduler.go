package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/config"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db/models"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/notifications"
	"github.com/go-co-op/gocron/v2"
)

// Scheduler manages periodic tasks: channel sync, job analysis, output delivery.
type Scheduler struct {
	scheduler      gocron.Scheduler
	syncEngine     *SyncEngine
	cfg            *config.Config
	deliveryMu     sync.Mutex
	deliveryCancel context.CancelFunc
}

const (
	deliveryTaskName     = "due-output-delivery"
	deliveryInterval     = 5 * time.Second
	deliverySweepTimeout = 20 * time.Second
	deliverySweepLimit   = 12
)

// defaultScheduler is the global scheduler instance, accessible from handlers.
var defaultScheduler *Scheduler

// Private test seams (CCMAI-RUNTIME-025): the analyzer the cron and after-sync paths construct,
// and a hook called when an after-sync job goroutine finishes. Production values build the real
// Analyzer and do nothing.
var (
	newScheduledAnalyzer = NewAnalyzer
	afterSyncJobFinished = func(jobID string) {}
	deliveryNow          = time.Now
	deliverySweep        = func(ctx context.Context, sweep notifications.DueSweep) error {
		return notifications.NewDispatcher().SweepDue(ctx, db.DB, sweep)
	}
)

// SetDefaultScheduler sets the global scheduler (called once from main).
func SetDefaultScheduler(s *Scheduler) {
	defaultScheduler = s
}

// GetDefaultScheduler returns the global scheduler.
func GetDefaultScheduler() *Scheduler {
	return defaultScheduler
}

func NewScheduler(cfg *config.Config) (*Scheduler, error) {
	s, err := gocron.NewScheduler()
	if err != nil {
		return nil, err
	}

	return &Scheduler{
		scheduler:  s,
		syncEngine: NewSyncEngine(cfg),
		cfg:        cfg,
	}, nil
}

// Start begins the scheduler. Call this once at app startup.
func (s *Scheduler) Start() {
	// Check channels for sync every 5 minutes (per-channel interval in metadata)
	_, err := s.scheduler.NewJob(
		gocron.DurationJob(5*time.Minute),
		gocron.NewTask(s.syncAllChannelsTask),
		gocron.WithName("sync-all-channels"),
	)
	if err != nil {
		log.Printf("[scheduler] failed to create sync job: %v", err)
	}

	// Dọn nhật ký hệ thống quá hạn, 3h15 sáng — tránh giờ các công việc phân tích chạy
	if s.cfg.ActivityLogRetentionDays > 0 {
		_, err := s.scheduler.NewJob(
			gocron.CronJob("15 3 * * *", false),
			gocron.NewTask(func() { PruneActivityLogs(s.cfg.ActivityLogRetentionDays) }),
			gocron.WithName("prune-activity-logs"),
		)
		if err != nil {
			log.Printf("[scheduler] failed to create activity log cleanup job: %v", err)
		}
	}

	// CCMAI-RUNTIME-016: release expired leases of GET-only sync runs at
	// startup and every minute, independent of channel due time.
	s.recoverExpiredSyncLeasesTask()
	_, err = s.scheduler.NewJob(
		gocron.DurationJob(time.Minute),
		gocron.NewTask(s.recoverExpiredSyncLeasesTask),
		gocron.WithName("recover-expired-sync-leases"),
	)
	if err != nil {
		log.Printf("[scheduler] failed to create sync lease recovery job: %v", err)
	}

	// Load and schedule cron-based analysis jobs
	s.loadCronJobs()
	if err := s.registerDeliveryTask(); err != nil {
		log.Print("[scheduler] unable to register due output delivery")
	}

	s.scheduler.Start()
	log.Println("[scheduler] started")
}

// Stop gracefully shuts down the scheduler.
func (s *Scheduler) Stop() {
	s.stopDeliveryTask()
	if err := s.scheduler.Shutdown(); err != nil {
		log.Printf("[scheduler] shutdown error: %v", err)
	}
	log.Println("[scheduler] stopped")
}

func (s *Scheduler) registerDeliveryTask() error {
	s.deliveryMu.Lock()
	defer s.deliveryMu.Unlock()
	if s.deliveryCancel != nil {
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	startedAt := deliveryNow().UTC()
	_, err := s.scheduler.NewJob(gocron.DurationJob(deliveryInterval),
		gocron.NewTask(func() { s.deliveryTick(ctx, startedAt) }),
		gocron.WithName(deliveryTaskName),
		gocron.WithStartAt(gocron.WithStartImmediately()),
		gocron.WithSingletonMode(gocron.LimitModeReschedule))
	if err != nil {
		cancel()
		return err
	}
	s.deliveryCancel = cancel
	return nil
}

func (s *Scheduler) stopDeliveryTask() {
	s.deliveryMu.Lock()
	defer s.deliveryMu.Unlock()
	if s.deliveryCancel != nil {
		s.deliveryCancel()
	}
}

func (s *Scheduler) deliveryTick(ctx context.Context, startedAt time.Time) {
	if ctx.Err() != nil {
		return
	}
	bounded, cancel := context.WithTimeout(ctx, deliverySweepTimeout)
	defer cancel()
	if err := deliverySweep(bounded, notifications.DueSweep{
		Now: deliveryNow().UTC(), StartedAt: startedAt, Limit: deliverySweepLimit,
	}); err != nil && ctx.Err() == nil {
		log.Print("[scheduler] due output delivery incomplete")
	}
}

func (s *Scheduler) syncAllChannelsTask() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	var chans []models.Channel
	// Demo fixtures are excluded before the due-check: they can never sync, so
	// they must not be reserved, decrypted or have their status rewritten.
	db.DB.Where("is_active = true AND is_demo_fixture = FALSE").Find(&chans)

	now := time.Now()
	synced := 0
	for _, ch := range chans {
		// Check per-channel sync interval from metadata
		interval := 15 // default 15 minutes
		if ch.Metadata != "" {
			var meta map[string]interface{}
			if json.Unmarshal([]byte(ch.Metadata), &meta) == nil {
				if si, ok := meta["sync_interval"]; ok {
					if v, ok := si.(float64); ok && v > 0 {
						interval = int(v)
					}
				}
			}
		}

		if !channelSyncDue(ch, interval, now) {
			continue
		}

		if err := s.syncEngine.SyncChannel(ctx, ch); errors.Is(err, ErrSyncAlreadyRunning) {
			// Another entry path is already syncing this channel: skip it
			// without counting it or touching its status.
			log.Printf("[scheduler] channel %s is already syncing; skipped", ch.Name)
		} else if err != nil {
			log.Printf("[scheduler] sync channel %s failed: %v", ch.Name, err)
		} else {
			synced++
		}
	}
	if synced > 0 {
		log.Printf("[scheduler] synced %d/%d channels", synced, len(chans))
	}
}

// recoverExpiredSyncLeasesTask runs one bounded lease-recovery batch. It
// launches no sync: a released channel waits for its normal throttle.
func (s *Scheduler) recoverExpiredSyncLeasesTask() {
	released, err := RecoverExpiredSyncLeases(syncLeaseRecoveryBatch)
	if err != nil {
		log.Printf("[scheduler] sync lease recovery incomplete: %v (released %d)", err, released)
	} else if released > 0 {
		log.Printf("[scheduler] released %d expired sync leases", released)
	}
}

// channelSyncDue throttles on the last attempt, not only the last success:
// partial/error keep last_sync_at unchanged, so throttling on it alone would
// retry a failing channel on every scheduler tick.
func channelSyncDue(ch models.Channel, intervalMinutes int, now time.Time) bool {
	lastAttempt := ch.LastSyncAt
	if (ch.LastSyncStatus == "partial" || ch.LastSyncStatus == "error") &&
		(lastAttempt == nil || ch.UpdatedAt.After(*lastAttempt)) {
		lastAttempt = &ch.UpdatedAt
	}
	if lastAttempt == nil {
		return true
	}
	return now.Sub(*lastAttempt) >= time.Duration(intervalMinutes)*time.Minute
}

// PruneActivityLogs xoá nhật ký hệ thống cũ hơn số ngày cấu hình. Bảng này chỉ
// ghi thêm, không bao giờ tự vơi, nên chạy lâu là thành một trong những bảng
// nặng nhất database.
//
// Xoá theo lô để không khoá bảng lâu. Trả về số dòng đã xoá.
func PruneActivityLogs(retentionDays int) int64 {
	if retentionDays <= 0 {
		return 0
	}
	cutoff := time.Now().AddDate(0, 0, -retentionDays)

	const batchSize = 5000
	var total int64
	// Trần vòng lặp để một lần chạy không kéo dài vô hạn khi tồn đọng quá lớn;
	// phần còn lại để lượt chạy hôm sau.
	for i := 0; i < 200; i++ {
		res := db.DB.Where("created_at < ?", cutoff).
			Limit(batchSize).
			Delete(&models.ActivityLog{})
		if res.Error != nil {
			log.Printf("[scheduler] lỗi dọn nhật ký hệ thống: %v", res.Error)
			return total
		}
		total += res.RowsAffected
		if res.RowsAffected < batchSize {
			break
		}
	}
	if total > 0 {
		log.Printf("[scheduler] đã dọn %d dòng nhật ký hệ thống cũ hơn %d ngày", total, retentionDays)
	}
	return total
}

// tenantTimezone returns the timezone configured for a tenant, defaulting to Asia/Ho_Chi_Minh.
func tenantTimezone(tenantID string) string {
	var setting models.AppSetting
	db.DB.Where("tenant_id = ? AND setting_key = 'timezone'", tenantID).First(&setting)
	if setting.ValuePlain != "" {
		return setting.ValuePlain
	}
	return "Asia/Ho_Chi_Minh"
}

// loadCronJobs loads active jobs with cron schedules and registers them.
func (s *Scheduler) loadCronJobs() {
	var jobs []models.Job
	db.DB.Where("is_active = true AND schedule_type = 'cron' AND schedule_cron != ''").Find(&jobs)

	for _, job := range jobs {
		jobID := job.ID
		jobName := job.Name
		tz := tenantTimezone(job.TenantID)
		cronExpr := fmt.Sprintf("TZ=%s %s", tz, job.ScheduleCron)
		_, err := s.scheduler.NewJob(
			gocron.CronJob(cronExpr, false),
			gocron.NewTask(func() { s.runScheduledJob(jobID, jobName) }),
			gocron.WithName("job-"+jobID),
		)
		if err != nil {
			log.Printf("[scheduler] failed to schedule job %s: %v", jobName, err)
		}
	}

	log.Printf("[scheduler] loaded %d cron jobs", len(jobs))
}

// runScheduledJob đọc lại job từ DB rồi chạy. Bắt buộc phải đọc lại: nếu dùng bản
// sao capture lúc đăng ký cron, last_run_at trong bộ nhớ đứng yên suốt vòng đời
// tiến trình, mốc quét bị đóng băng ở thời điểm app khởi động và job quét lại toàn
// bộ hội thoại kể từ mốc đó, mỗi ngày một lần.
func (s *Scheduler) runScheduledJob(jobID, jobName string) {
	var j models.Job
	if err := db.DB.First(&j, "id = ?", jobID).Error; err != nil {
		log.Printf("[scheduler] job %s (%s) không đọc được từ DB, bỏ lượt này: %v", jobName, jobID, err)
		return
	}
	if !j.IsActive {
		log.Printf("[scheduler] job %s đã tắt, bỏ lượt này", j.Name)
		return
	}
	log.Printf("[scheduler] running analysis job %s (%s)", j.Name, j.ID)
	analyzer := newScheduledAnalyzer(s.cfg)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	if _, err := analyzer.RunJob(ctx, j); errors.Is(err, ErrJobBusy) {
		// CCMAI-RUNTIME-028: the shared admission refused; no run row, no provider call.
		log.Printf("[scheduler] job %s skipped: already running", j.Name)
	} else if err != nil {
		log.Printf("[scheduler] job %s failed: %v", j.Name, err)
	}
}

// ReloadJobs removes all cron analysis jobs and reloads from DB.
// Call this after creating, updating, or deleting a job.
func (s *Scheduler) ReloadJobs() {
	// Remove existing cron analysis jobs
	jobs := s.scheduler.Jobs()
	for _, j := range jobs {
		if len(j.Name()) > 4 && j.Name()[:4] == "job-" {
			if err := s.scheduler.RemoveJob(j.ID()); err != nil {
				log.Printf("[scheduler] error removing job %s: %v", j.Name(), err)
			}
		}
	}
	// Reload from DB
	s.loadCronJobs()
	log.Println("[scheduler] cron jobs reloaded")
}

// TriggerAfterSyncJobs triggers all active after_sync jobs for a tenant+channel.
func (s *Scheduler) TriggerAfterSyncJobs(tenantID, channelID string) {
	var jobs []models.Job
	if err := db.DB.Where("tenant_id = ? AND is_active = true AND schedule_type = 'after_sync'",
		tenantID).Find(&jobs).Error; err != nil {
		log.Printf("[scheduler] error querying after_sync jobs: %v", err)
		return
	}

	for _, job := range jobs {
		// Check if this job uses the synced channel
		var channelIDs []string
		if err := json.Unmarshal([]byte(job.InputChannelIDs), &channelIDs); err != nil {
			continue
		}
		found := false
		for _, id := range channelIDs {
			if id == channelID {
				found = true
				break
			}
		}
		if !found {
			continue
		}

		j := job // capture
		log.Printf("[scheduler] after-sync trigger: job=%s tenant=%s channel=%s", j.Name, tenantID, channelID)
		go func() {
			defer afterSyncJobFinished(j.ID)
			defer func() {
				if r := recover(); r != nil {
					log.Printf("[security] panic in after-sync job %s: %v", j.Name, r)
				}
			}()
			analyzer := newScheduledAnalyzer(s.cfg)
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
			defer cancel()
			if _, err := analyzer.RunJob(ctx, j); errors.Is(err, ErrJobBusy) {
				log.Printf("[scheduler] after-sync job %s skipped: already running", j.Name)
			} else if err != nil {
				log.Printf("[scheduler] after-sync job %s failed: %v", j.Name, err)
			}
		}()
	}
}

// SyncEngine returns the sync engine for manual trigger.
func (s *Scheduler) SyncEngine() *SyncEngine {
	return s.syncEngine
}
