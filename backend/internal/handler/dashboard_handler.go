package handler

import (
	"time"

	"database-sync/internal/model"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type DashboardHandler struct {
	db *gorm.DB
}

func NewDashboardHandler(db *gorm.DB) *DashboardHandler {
	return &DashboardHandler{db: db}
}

type DashboardStats struct {
	TotalJobsActive int64            `json:"total_jobs_active"`
	JobsSuccess24h  int64            `json:"jobs_success_24h"`
	JobsFailed24h   int64            `json:"jobs_failed_24h"`
	JobsRunningNow  int64            `json:"jobs_running_now"`
	Trend7Days      []DayTrend       `json:"trend_7_days"`
	RecentActivity  []RecentActivity `json:"recent_activity"`
}

type DayTrend struct {
	Date    string `json:"date"`
	Success int64  `json:"success"`
	Failed  int64  `json:"failed"`
}

type RecentActivity struct {
	JobName     string    `json:"job_name"`
	Status      string    `json:"status"`
	TriggeredAt time.Time `json:"triggered_at"`
}

func (h *DashboardHandler) GetStats(c *fiber.Ctx) error {
	var stats DashboardStats
	var err error

	// total_jobs_active: count sync_jobs where status = 'active'
	if err = h.db.Model(&model.SyncJob{}).
		Where("status = ?", "active").
		Count(&stats.TotalJobsActive).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to count active jobs")
	}

	now := time.Now()
	since24h := now.Add(-24 * time.Hour)
	// jobs_success_24h
	if err = h.db.Model(&model.JobExecution{}).
		Where("status = ? AND started_at >= ?", "success", since24h).
		Count(&stats.JobsSuccess24h).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to count success 24h")
	}

	// jobs_failed_24h
	if err = h.db.Model(&model.JobExecution{}).
		Where("status = ? AND started_at >= ?", "failed", since24h).
		Count(&stats.JobsFailed24h).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to count failed 24h")
	}

	// jobs_running_now: executions where status = 'running'
	if err = h.db.Model(&model.JobExecution{}).
		Where("status = ?", "running").
		Count(&stats.JobsRunningNow).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to count running jobs")
	}

	timeRange := c.Query("range", "week")
	days := 7
	if timeRange == "month" {
		days = 30
	}

	stats.Trend7Days = make([]DayTrend, 0, days)
	for i := days - 1; i >= 0; i-- {
		day := now.AddDate(0, 0, -i)
		dayStart := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, day.Location())
		dayEnd := dayStart.Add(24 * time.Hour)

		var success, failed int64
		h.db.Model(&model.JobExecution{}).
			Where("status = ? AND started_at >= ? AND started_at < ?", "success", dayStart, dayEnd).
			Count(&success)
		h.db.Model(&model.JobExecution{}).
			Where("status = ? AND started_at >= ? AND started_at < ?", "failed", dayStart, dayEnd).
			Count(&failed)

		stats.Trend7Days = append(stats.Trend7Days, DayTrend{
			Date:    dayStart.Format("2006-01-02"),
			Success: success,
			Failed:  failed,
		})
	}

	// recent_activity: last 10 executions with job name
	var results []struct {
		JobName     string    `json:"job_name"`
		Status      string    `json:"status"`
		TriggeredAt time.Time `json:"triggered_at"`
	}
	if err = h.db.Table("job_executions").
		Select("sync_jobs.name as job_name, job_executions.status, job_executions.started_at as triggered_at").
		Joins("JOIN sync_jobs ON sync_jobs.id = job_executions.job_id").
		Order("job_executions.started_at DESC").
		Limit(10).
		Scan(&results).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to fetch recent activity")
	}

	stats.RecentActivity = make([]RecentActivity, len(results))
	for i, r := range results {
		stats.RecentActivity[i] = RecentActivity{
			JobName:     r.JobName,
			Status:      r.Status,
			TriggeredAt: r.TriggeredAt,
		}
	}

	return c.JSON(stats)
}
