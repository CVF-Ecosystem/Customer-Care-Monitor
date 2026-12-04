package notifications

import (
	"context"
	"errors"
	"strings"
	"time"
	_ "time/tzdata" // Supply the IANA database for minimal deployments.

	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db/models"
	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type OutputSchedule struct {
	Mode string
	At   *time.Time
	Cron string
}

var (
	ErrInvalidOutputSchedule     = errors.New("invalid_output_schedule")
	ErrInvalidOutputTimezone     = errors.New("invalid_output_timezone")
	ErrOutputScheduleUnavailable = errors.New("output_schedule_unavailable")
	outputCronParser             = cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
)

func ValidateOutputSchedule(schedule OutputSchedule) (OutputSchedule, error) {
	schedule.Cron = strings.Join(strings.Fields(schedule.Cron), " ")
	switch schedule.Mode {
	case "none", "instant":
		if schedule.At != nil || schedule.Cron != "" {
			return OutputSchedule{}, ErrInvalidOutputSchedule
		}
	case "scheduled":
		if schedule.At == nil || schedule.At.IsZero() || schedule.Cron != "" {
			return OutputSchedule{}, ErrInvalidOutputSchedule
		}
		at := schedule.At.UTC().Round(time.Millisecond)
		if at.Year() < 1000 || at.Year() > 9999 {
			return OutputSchedule{}, ErrInvalidOutputSchedule
		}
		schedule.At = &at
	case "cron":
		if schedule.At != nil {
			return OutputSchedule{}, ErrInvalidOutputSchedule
		}
		parsed, err := parseOutputCron(schedule.Cron)
		if err != nil || parsed.Next(time.Now().UTC()).IsZero() {
			return OutputSchedule{}, ErrInvalidOutputSchedule
		}
	default:
		return OutputSchedule{}, ErrInvalidOutputSchedule
	}
	return schedule, nil
}

func parseOutputCron(expression string) (cron.Schedule, error) {
	if len(expression) > 100 || len(strings.Fields(expression)) != 5 || strings.ContainsAny(expression, "=@") {
		return nil, ErrInvalidOutputSchedule
	}
	parsed, err := outputCronParser.Parse(expression)
	if err != nil {
		return nil, ErrInvalidOutputSchedule
	}
	return parsed, nil
}

func ReadOutputTimezone(ctx context.Context, db *gorm.DB, tenantID string) (*time.Location, error) {
	var setting models.AppSetting
	err := db.WithContext(ctx).Session(&gorm.Session{Logger: logger.Discard}).
		Select("value_plain").Where("tenant_id = ? AND setting_key = ?", tenantID, "timezone").Take(&setting).Error
	zone := setting.ValuePlain
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		zone = "Asia/Ho_Chi_Minh"
	case err != nil:
		return nil, ErrOutputScheduleUnavailable
	case zone == "" || zone == "Local":
		return nil, ErrInvalidOutputTimezone
	}
	location, err := time.LoadLocation(zone)
	if err != nil {
		return nil, ErrInvalidOutputTimezone
	}
	return location, nil
}

// DueAt consumes a validated tuple and the already persisted finish instant.
// Cron.Next is strict, so subtract one nanosecond to include an exact minute.
func (schedule OutputSchedule) DueAt(finishedAt time.Time, zone *time.Location) (time.Time, error) {
	finishedAt = finishedAt.UTC().Round(time.Millisecond)
	switch schedule.Mode {
	case "none":
		return time.Time{}, nil
	case "instant":
		return finishedAt, nil
	case "scheduled":
		if schedule.At == nil {
			return time.Time{}, ErrInvalidOutputSchedule
		}
		if at := schedule.At.UTC().Round(time.Millisecond); at.After(finishedAt) {
			return at, nil
		}
		return finishedAt, nil
	case "cron":
		if zone == nil || zone == time.Local || zone.String() == "Local" {
			return time.Time{}, ErrInvalidOutputTimezone
		}
		parsed, err := parseOutputCron(schedule.Cron)
		if err != nil {
			return time.Time{}, err
		}
		due := nextOutputCron(parsed, finishedAt, zone)
		if !due.IsZero() {
			return due, nil
		}
	}
	return time.Time{}, ErrInvalidOutputSchedule
}

// Evaluate the pinned cron schedule within each constant-offset segment.
// Its calendar jumps can otherwise skip valid wall minutes when an IANA
// transition moves the offset by a fraction of an hour.
func nextOutputCron(schedule cron.Schedule, at time.Time, zone *time.Location) time.Time {
	// robfig/cron considers at most the current local year and five more.
	horizon := time.Date(at.In(zone).Year()+6, time.January, 1, 0, 0, 0, 0, zone)
	for cursor := at; cursor.Before(horizon); {
		local := cursor.In(zone)
		_, end := local.ZoneBounds()
		name, offset := local.Zone()
		due := schedule.Next(cursor.In(time.FixedZone(name, offset)).Add(-time.Nanosecond))
		// A transition's instant belongs to the new offset. Restart at that
		// exact instant so repeated and skipped wall times use real instants.
		if !due.IsZero() && !due.Before(cursor) && due.Before(horizon) && (end.IsZero() || due.Before(end)) {
			return due.UTC()
		}
		if end.IsZero() || !end.After(cursor) {
			break
		}
		cursor = end
	}
	return time.Time{}
}
