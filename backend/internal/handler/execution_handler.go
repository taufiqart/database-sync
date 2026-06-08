package handler

import (
	"time"

	"database-sync/internal/repository"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ExecutionHandler struct {
	db   *gorm.DB
	repo *repository.ExecutionRepo
}

func NewExecutionHandler(db *gorm.DB) *ExecutionHandler {
	return &ExecutionHandler{
		db:   db,
		repo: repository.NewExecutionRepo(db),
	}
}

// ListByJob returns paginated executions for a specific job.
func (h *ExecutionHandler) ListByJob(c *fiber.Ctx) error {
	jobID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid job ID")
	}

	filter := repository.ExecutionFilter{
		Status:   c.Query("status"),
		FromDate: c.Query("from_date"),
		ToDate:   c.Query("to_date"),
		Page:     c.QueryInt("page", 1),
		PageSize: c.QueryInt("page_size", 20),
	}

	execs, total, err := h.repo.FindByJobID(jobID, filter)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	pageSize := filter.PageSize
	if pageSize < 1 {
		pageSize = 20
	}
	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}

	return c.JSON(paginatedResponse{
		Data:       execs,
		Total:      total,
		Page:       filter.Page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	})
}

// ListAll returns the most recent executions across all jobs (for dashboard).
func (h *ExecutionHandler) ListAll(c *fiber.Ctx) error {
	limit := c.QueryInt("limit", 10)
	status := c.Query("status")

	var execs []struct {
		ID           uuid.UUID  `json:"id"`
		JobID        uuid.UUID  `json:"job_id"`
		JobName      string     `json:"job_name"`
		Status       string     `json:"status"`
		TriggeredBy  string     `json:"triggered_by"`
		StartedAt    time.Time  `json:"started_at"`
		FinishedAt   *time.Time `json:"finished_at"`
		RowsSynced   *int       `json:"rows_processed"`
		ErrorMessage *string    `json:"error_message"`
	}

	q := h.db.Table("job_executions").
		Select("job_executions.id, job_executions.job_id, sync_jobs.name as job_name, job_executions.status, job_executions.triggered_by, job_executions.started_at, job_executions.finished_at, job_executions.rows_synced as rows_processed, job_executions.error_message").
		Joins("JOIN sync_jobs ON sync_jobs.id = job_executions.job_id").
		Order("job_executions.started_at DESC").
		Limit(limit)

	if status != "" {
		q = q.Where("job_executions.status = ?", status)
	}

	if err := q.Scan(&execs).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(execs)
}

// GetByID returns a single execution with detail.
func (h *ExecutionHandler) GetByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid execution ID")
	}

	exec, err := h.repo.FindByID(id)
	if err != nil {
		return err
	}
	return c.JSON(exec)
}

// Cancel cancels a running execution.
func (h *ExecutionHandler) Cancel(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid execution ID")
	}

	if err := h.repo.Cancel(id); err != nil {
		return err
	}
	return c.JSON(fiber.Map{"message": "Execution cancelled"})
}
