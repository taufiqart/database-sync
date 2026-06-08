package handler

import (
	"encoding/json"

	"database-sync/internal/auth"
	"database-sync/internal/errors"
	"database-sync/internal/model"
	"database-sync/internal/repository"
	"database-sync/internal/scheduler"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type JobHandler struct {
	db    *gorm.DB
	repo  *repository.JobRepo
	sched *scheduler.Scheduler
}

func NewJobHandler(db *gorm.DB, sched *scheduler.Scheduler) *JobHandler {
	return &JobHandler{
		db:    db,
		repo:  repository.NewJobRepo(db),
		sched: sched,
	}
}

// ---------- helper types ----------

type createJobInput struct {
	Name                   string  `json:"name" validate:"required,max=100"`
	Description            *string `json:"description"`
	SourceConnectionID     string  `json:"source_connection_id" validate:"required,uuid"`
	SourceTable            string  `json:"source_table" validate:"required,max=255"`
	DestinationConnectionID string `json:"destination_connection_id" validate:"required,uuid"`
	DestinationTable       string  `json:"destination_table" validate:"required,max=255"`
	FieldMapping           *string `json:"field_mapping"`
	SyncMode               string  `json:"sync_mode" validate:"omitempty,oneof=full incremental"`
	ScheduleType           string  `json:"schedule_type" validate:"required,oneof=interval cron one_time"`
	ScheduleConfig         string  `json:"schedule_config" validate:"required"`
	Timezone               string  `json:"timezone"`
	RetryCount             *int    `json:"retry_count"`
	RetryDelaySeconds      *int    `json:"retry_delay_seconds"`
	NotifyOnSuccess        *bool   `json:"notify_on_success"`
	NotifyOnFailed         *bool   `json:"notify_on_failed"`
	NotificationChannels   *string `json:"notification_channels"`
}

type updateJobInput struct {
	Name                   *string `json:"name"`
	Description            *string `json:"description"`
	SourceConnectionID     *string `json:"source_connection_id"`
	SourceTable            *string `json:"source_table"`
	DestinationConnectionID *string `json:"destination_connection_id"`
	DestinationTable       *string `json:"destination_table"`
	FieldMapping           *string `json:"field_mapping"`
	SyncMode               *string `json:"sync_mode"`
	ScheduleType           *string `json:"schedule_type"`
	ScheduleConfig         *string `json:"schedule_config"`
	Timezone               *string `json:"timezone"`
	RetryCount             *int    `json:"retry_count"`
	RetryDelaySeconds      *int    `json:"retry_delay_seconds"`
	Status                 *string `json:"status"`
	NotifyOnSuccess        *bool   `json:"notify_on_success"`
	NotifyOnFailed         *bool   `json:"notify_on_failed"`
	NotificationChannels   *string `json:"notification_channels"`
}

type schedulePreviewInput struct {
	ScheduleType   string `json:"schedule_type" validate:"required,oneof=interval cron one_time"`
	ScheduleConfig string `json:"schedule_config" validate:"required"`
	Timezone       string `json:"timezone"`
	Count          int    `json:"count"`
}

type paginatedResponse struct {
	Data       interface{} `json:"data"`
	Total      int64       `json:"total"`
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
	TotalPages int         `json:"total_pages"`
}

// ---------- routes ----------

// List returns all sync jobs with optional filters.
func (h *JobHandler) List(c *fiber.Ctx) error {
	filter := repository.JobFilter{
		Status:   c.Query("status"),
		Type:     c.Query("source_type"),
		Search:   c.Query("search"),
		Page:     c.QueryInt("page", 1),
		PageSize: c.QueryInt("page_size", 20),
	}

	// Optional user filter from JWT (if implemented)
	if uid := c.Locals("user_id"); uid != nil {
		if parsed, ok := uid.(uuid.UUID); ok {
			filter.UserID = parsed
		}
	}

	jobs, total, err := h.repo.List(filter)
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
		Data:       jobs,
		Total:      total,
		Page:       filter.Page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	})
}

// Create validates input, checks FK references, persists, registers with scheduler, and audits.
func (h *JobHandler) Create(c *fiber.Ctx) error {
	var input createJobInput
	if err := c.BodyParser(&input); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	// Parse and validate UUIDs
	srcID, err := uuid.Parse(input.SourceConnectionID)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid source_connection_id")
	}
	dstID, err := uuid.Parse(input.DestinationConnectionID)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid destination_connection_id")
	}

	// Validate FK: source and destination connections exist
	if err := verifyConnectionsExist(h.db, srcID, dstID); err != nil {
		return err
	}

	// Check duplicate name
	existing, _ := h.repo.FindByName(input.Name, uuid.Nil)
	if existing != nil {
		return errors.ErrJobNameConflict
	}

	// Defaults
	syncMode := input.SyncMode
	if syncMode == "" {
		syncMode = "full"
	}
	timezone := input.Timezone
	if timezone == "" {
		timezone = "UTC"
	}
	retryCount := 3
	if input.RetryCount != nil {
		retryCount = *input.RetryCount
	}
	retryDelay := 300
	if input.RetryDelaySeconds != nil {
		retryDelay = *input.RetryDelaySeconds
	}

	// Resolve user ID
	userID := resolveUserID(c)

	job := &model.SyncJob{
		Name:                    input.Name,
		Description:             input.Description,
		Status:                  "draft",
		SourceConnectionID:      srcID,
		SourceTable:             input.SourceTable,
		DestinationConnectionID: dstID,
		DestinationTable:        input.DestinationTable,
		FieldMapping:            input.FieldMapping,
		SyncMode:                syncMode,
		ScheduleType:            input.ScheduleType,
		ScheduleConfig:          input.ScheduleConfig,
		Timezone:                timezone,
		RetryCount:              retryCount,
		RetryDelaySeconds:       retryDelay,
		CreatedBy:               userID,
	}

	if input.NotifyOnSuccess != nil {
		job.NotifyOnSuccess = *input.NotifyOnSuccess
	}
	if input.NotifyOnFailed != nil {
		job.NotifyOnFailed = *input.NotifyOnFailed
	}
	if input.NotificationChannels != nil {
		job.NotificationChannels = *input.NotificationChannels
	}

	if err := h.repo.Create(job); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	// Audit
	detail := "Created sync job"
	h.repo.LogAudit(userID, "CREATE", "sync_job", job.ID.String(), &detail, c.IP())

	return c.Status(fiber.StatusCreated).JSON(job)
}

// GetByID returns a single job with source/destination connection info.
func (h *JobHandler) GetByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid job ID")
	}

	job, err := h.repo.FindByID(id, "SourceConnection", "DestinationConnection", "Creator")
	if err != nil {
		return err
	}
	return c.JSON(job)
}

// Update modifies a job, recalculates schedule, re-registers if active+schedule changed, and audits.
func (h *JobHandler) Update(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid job ID")
	}

	job, err := h.repo.FindByID(id)
	if err != nil {
		return err
	}

	var input updateJobInput
	if err := c.BodyParser(&input); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	// Track if schedule changed
	scheduleChanged := false

	if input.Name != nil {
		// Check duplicate name
		existing, _ := h.repo.FindByName(*input.Name, job.ID)
		if existing != nil {
			return errors.ErrJobNameConflict
		}
		job.Name = *input.Name
	}
	if input.Description != nil {
		job.Description = input.Description
	}
	if input.SourceConnectionID != nil {
		srcID, err := uuid.Parse(*input.SourceConnectionID)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "Invalid source_connection_id")
		}
		if err := verifyConnectionExists(h.db, srcID); err != nil {
			return err
		}
		job.SourceConnectionID = srcID
	}
	if input.SourceTable != nil {
		job.SourceTable = *input.SourceTable
	}
	if input.DestinationConnectionID != nil {
		dstID, err := uuid.Parse(*input.DestinationConnectionID)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "Invalid destination_connection_id")
		}
		if err := verifyConnectionExists(h.db, dstID); err != nil {
			return err
		}
		job.DestinationConnectionID = dstID
	}
	if input.DestinationTable != nil {
		job.DestinationTable = *input.DestinationTable
	}
	if input.FieldMapping != nil {
		job.FieldMapping = input.FieldMapping
	}
	if input.SyncMode != nil {
		job.SyncMode = *input.SyncMode
	}
	if input.ScheduleType != nil {
		job.ScheduleType = *input.ScheduleType
		scheduleChanged = true
	}
	if input.ScheduleConfig != nil {
		job.ScheduleConfig = *input.ScheduleConfig
		scheduleChanged = true
	}
	if input.Timezone != nil {
		job.Timezone = *input.Timezone
		scheduleChanged = true
	}
	if input.RetryCount != nil {
		job.RetryCount = *input.RetryCount
	}
	if input.RetryDelaySeconds != nil {
		job.RetryDelaySeconds = *input.RetryDelaySeconds
	}
	if input.NotifyOnSuccess != nil {
		job.NotifyOnSuccess = *input.NotifyOnSuccess
	}
	if input.NotifyOnFailed != nil {
		job.NotifyOnFailed = *input.NotifyOnFailed
	}
	if input.NotificationChannels != nil {
		job.NotificationChannels = *input.NotificationChannels
	}
	if input.Status != nil {
		job.Status = *input.Status
		scheduleChanged = true
	}

	if err := h.repo.Update(job); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	// Resync scheduler if needed
	if scheduleChanged {
		h.sched.UnregisterJob(job.ID)
		if job.Status == "active" {
			if err := h.sched.RegisterJob(job); err != nil {
				// Log but don't fail the update
				_ = err
			}
		} else {
			job.NextRunAt = nil
			h.repo.UpdateNextRunAt(job.ID, nil)
		}
	}

	// Audit
	userID := resolveUserID(c)
	detail := "Updated sync job"
	h.repo.LogAudit(userID, "UPDATE", "sync_job", job.ID.String(), &detail, c.IP())

	return c.JSON(job)
}

// Delete removes a job. Requires confirmation query param.
func (h *JobHandler) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid job ID")
	}

	confirm := c.Query("confirm")
	if confirm != "true" {
		return errors.ErrDeleteConfirmation
	}

	// Fetch for audit
	job, err := h.repo.FindByID(id)
	if err != nil {
		return err
	}

	h.sched.UnregisterJob(id)

	if err := h.repo.Delete(id); err != nil {
		return err
	}

	// Audit
	userID := resolveUserID(c)
	detail := "Deleted sync job"
	h.repo.LogAudit(userID, "DELETE", "sync_job", job.ID.String(), &detail, c.IP())

	return c.SendStatus(fiber.StatusNoContent)
}

// Toggle enables or disables a job (active <-> disabled).
func (h *JobHandler) Toggle(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid job ID")
	}

	job, err := h.repo.FindByID(id)
	if err != nil {
		return err
	}

	if job.Status == "active" {
		job.Status = "disabled"
		job.NextRunAt = nil
		h.sched.UnregisterJob(job.ID)
	} else {
		job.Status = "active"
		if err := h.sched.RegisterJob(job); err != nil {
			// If the schedule is invalid, revert
			job.Status = "disabled"
			h.repo.Update(job)
			return errors.ErrInvalidSchedule
		}
	}

	if err := h.repo.Update(job); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	userID := resolveUserID(c)
	detail := "Toggled sync job to " + job.Status
	h.repo.LogAudit(userID, "TOGGLE", "sync_job", job.ID.String(), &detail, c.IP())

	return c.JSON(job)
}

// Clone duplicates a job (including schedule config) with a new name.
func (h *JobHandler) Clone(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid job ID")
	}

	original, err := h.repo.FindByID(id)
	if err != nil {
		return err
	}

	userID := resolveUserID(c)
	newName := original.Name + " (copy)"

	// Avoid duplicate name collision
	existing, _ := h.repo.FindByName(newName, uuid.Nil)
	if existing != nil {
		newName = newName + " " + uuid.New().String()[:8]
	}

	clone := &model.SyncJob{
		Name:                    newName,
		Description:             original.Description,
		Status:                  "draft",
		SourceConnectionID:      original.SourceConnectionID,
		SourceTable:             original.SourceTable,
		DestinationConnectionID: original.DestinationConnectionID,
		DestinationTable:        original.DestinationTable,
		FieldMapping:            original.FieldMapping,
		SyncMode:                original.SyncMode,
		ScheduleType:            original.ScheduleType,
		ScheduleConfig:          original.ScheduleConfig,
		Timezone:                original.Timezone,
		RetryCount:              original.RetryCount,
		RetryDelaySeconds:       original.RetryDelaySeconds,
		CreatedBy:               userID,
	}

	if err := h.repo.Create(clone); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	detail := "Cloned from job " + original.ID.String()
	h.repo.LogAudit(userID, "CLONE", "sync_job", clone.ID.String(), &detail, c.IP())

	return c.Status(fiber.StatusCreated).JSON(clone)
}

// RunNow enqueues a manual execution of the job (regardless of status).
func (h *JobHandler) RunNow(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid job ID")
	}

	job, err := h.repo.FindByID(id)
	if err != nil {
		return err
	}

	h.sched.EnqueueJob(job.ID, "manual")

	userID := resolveUserID(c)
	detail := "Manual run triggered"
	h.repo.LogAudit(userID, "RUN_NOW", "sync_job", job.ID.String(), &detail, c.IP())

	return c.JSON(fiber.Map{
		"message": "Sync job enqueued for execution",
		"job_id":  job.ID,
	})
}

// SchedulePreview calculates the next N run times given a schedule config without saving.
func (h *JobHandler) SchedulePreview(c *fiber.Ctx) error {
	var input schedulePreviewInput
	if err := c.BodyParser(&input); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	count := input.Count
	if count < 1 || count > 100 {
		count = 5
	}
	tz := input.Timezone
	if tz == "" {
		tz = "UTC"
	}

	runs, err := h.sched.GetNextNRuns(input.ScheduleType, input.ScheduleConfig, tz, count)
	if err != nil {
		return errors.ErrInvalidSchedule
	}

	return c.JSON(fiber.Map{
		"schedule_type":   input.ScheduleType,
		"schedule_config": json.RawMessage(input.ScheduleConfig),
		"timezone":        tz,
		"next_runs":       runs,
	})
}

// NextRuns returns the next 5 run times for an existing job.
func (h *JobHandler) NextRuns(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid job ID")
	}

	job, err := h.repo.FindByID(id)
	if err != nil {
		return err
	}

	count := c.QueryInt("count", 5)
	if count < 1 || count > 100 {
		count = 5
	}

	runs, err := h.sched.GetNextNRuns(job.ScheduleType, job.ScheduleConfig, job.Timezone, count)
	if err != nil {
		return errors.ErrInvalidSchedule
	}

	return c.JSON(fiber.Map{
		"job_id":    job.ID,
		"next_runs": runs,
	})
}

// ---------- helpers ----------

func resolveUserID(c *fiber.Ctx) uuid.UUID {
	claims := auth.GetUser(c)
	if claims != nil {
		return claims.UserID
	}
	return uuid.Nil
}

func verifyConnectionsExist(db *gorm.DB, ids ...uuid.UUID) error {
	for _, id := range ids {
		if err := verifyConnectionExists(db, id); err != nil {
			return err
		}
	}
	return nil
}

func verifyConnectionExists(db *gorm.DB, id uuid.UUID) error {
	var count int64
	db.Model(&model.DatabaseConnection{}).Where("id = ?", id).Count(&count)
	if count == 0 {
		return errors.ErrConnectionNotAccessible
	}
	return nil
}
