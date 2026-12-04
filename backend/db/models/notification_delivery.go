package models

import (
	"context"
	"fmt"
	"reflect"
	"strconv"
	"time"

	"gorm.io/gorm/schema"
)

// notificationUTC stores scheduled instants as Unix milliseconds. The MySQL
// driver's connection location can then neither shift writes nor reinterpret
// an existing obligation when a worker restarts in a different process zone.
type notificationUTC struct{}

func init() { schema.RegisterSerializer("notification_utc", notificationUTC{}) }

func (notificationUTC) Scan(ctx context.Context, field *schema.Field, destination reflect.Value, value any) error {
	if value == nil {
		return field.Set(ctx, destination, (*time.Time)(nil))
	}
	var milliseconds int64
	var err error
	switch raw := value.(type) {
	case int64:
		milliseconds = raw
	case []byte:
		milliseconds, err = strconv.ParseInt(string(raw), 10, 64)
	case string:
		milliseconds, err = strconv.ParseInt(raw, 10, 64)
	default:
		return fmt.Errorf("invalid persisted notification instant type %T", raw)
	}
	if err != nil {
		return fmt.Errorf("invalid persisted notification instant")
	}
	instant := time.UnixMilli(milliseconds).UTC()
	return field.Set(ctx, destination, &instant)
}

func (notificationUTC) Value(_ context.Context, _ *schema.Field, _ reflect.Value, value any) (any, error) {
	instant, ok := value.(*time.Time)
	if !ok && value != nil {
		return nil, fmt.Errorf("invalid notification instant type %T", value)
	}
	if instant == nil {
		return nil, nil
	}
	return instant.UnixMilli(), nil
}

// NotificationDeliveryManifest freezes the result IDs and required output identities
// captured for one terminal job run. It never contains credentials or rendered content.
type NotificationDeliveryManifest struct {
	ID                 string    `gorm:"type:char(36);primaryKey" json:"-"`
	TenantID           string    `gorm:"type:char(36);not null;index:idx_delivery_manifest_tenant_run;index:idx_delivery_manifest_job_schedule,priority:1" json:"-"`
	JobRunID           string    `gorm:"type:char(36);not null;uniqueIndex:uq_delivery_manifest_run" json:"-"`
	JobID              string    `gorm:"type:char(36);not null;index:idx_delivery_manifest_job_schedule,priority:2" json:"-"`
	ManifestHash       string    `gorm:"type:char(64);not null" json:"-"`
	ConfigurationHash  string    `gorm:"type:char(64);not null" json:"-"`
	CapturedResultIDs  string    `gorm:"type:json;not null" json:"-"`
	RequiredOutputKeys string    `gorm:"type:json;not null" json:"-"`
	CreatedAt          time.Time `gorm:"not null" json:"-"`

	// Zero is the legacy (unscheduled) contract. Old rows acquire no due time.
	ScheduleVersion int        `gorm:"not null;default:0;index:idx_delivery_manifest_job_schedule,priority:3;index:idx_delivery_manifest_marker,priority:1" json:"-"`
	ScheduleMode    string     `gorm:"type:varchar(20)" json:"-"`
	OutputsRevision string     `gorm:"type:varchar(64)" json:"-"`
	OutputTimezone  string     `gorm:"type:varchar(128)" json:"-"`
	RunFinishedAt   *time.Time `gorm:"type:bigint;serializer:notification_utc" json:"-"`
	RunFinishedWall string     `gorm:"type:varchar(26)" json:"-"`
	DueAt           *time.Time `gorm:"type:bigint;serializer:notification_utc" json:"-"`
	Reason          string     `gorm:"type:varchar(40)" json:"-"`
	MarkedAt        *time.Time `gorm:"type:bigint;serializer:notification_utc;index:idx_delivery_manifest_marker,priority:2" json:"-"`
	MarkerBlocked   bool       `gorm:"not null;default:false;index:idx_delivery_manifest_marker,priority:3" json:"-"`
}

func (NotificationDeliveryManifest) TableName() string { return "notification_delivery_manifests" }

// NotificationDeliveryReceipt is the single durable state for one required output
// of a frozen run manifest. A crash left in sending stays ambiguous and is not retried.
type NotificationDeliveryReceipt struct {
	ID              string     `gorm:"type:char(36);primaryKey" json:"-"`
	TenantID        string     `gorm:"type:char(36);not null;index:idx_delivery_receipt_tenant_run;index:idx_delivery_receipt_job_status,priority:1" json:"-"`
	JobID           string     `gorm:"type:char(36);not null;index:idx_delivery_receipt_job_status,priority:2" json:"-"`
	JobRunID        string     `gorm:"type:char(36);not null;uniqueIndex:uq_delivery_receipt_run_output,priority:1" json:"-"`
	ManifestHash    string     `gorm:"type:char(64);not null" json:"-"`
	OutputKey       string     `gorm:"type:char(64);not null;uniqueIndex:uq_delivery_receipt_run_output,priority:2" json:"-"`
	ChannelType     string     `gorm:"type:varchar(20);not null" json:"-"`
	Status          string     `gorm:"type:varchar(20);not null;index:idx_delivery_receipt_run_status;index:idx_delivery_receipt_due_claim,priority:1;index:idx_delivery_receipt_job_status,priority:3" json:"-"`
	AttemptCount    int        `gorm:"not null;default:0" json:"-"`
	ActiveAttemptID string     `gorm:"type:char(36)" json:"-"`
	SafeError       string     `gorm:"type:varchar(255)" json:"-"`
	SentAt          *time.Time `json:"-"`
	CreatedAt       time.Time  `gorm:"not null" json:"-"`
	UpdatedAt       time.Time  `gorm:"not null" json:"-"`
	DueAt           *time.Time `gorm:"type:bigint;serializer:notification_utc;index:idx_delivery_receipt_due_claim,priority:2" json:"-"`
	ClaimedAt       *time.Time `gorm:"type:bigint;serializer:notification_utc" json:"-"`
	AttemptEndedAt  *time.Time `gorm:"type:bigint;serializer:notification_utc" json:"-"`
	CatchupUsed     bool       `gorm:"not null;default:false;index:idx_delivery_receipt_due_claim,priority:3" json:"-"`
	Reason          string     `gorm:"type:varchar(40)" json:"-"`
}

func (NotificationDeliveryReceipt) TableName() string { return "notification_delivery_receipts" }
