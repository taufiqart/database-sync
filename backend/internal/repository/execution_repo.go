package repository

import (
	"time"

	"database-sync/internal/errors"
	"database-sync/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ExecutionFilter holds filter criteria for listing executions.
type ExecutionFilter struct {
	Status   string
	FromDate string // RFC3339
	ToDate   string // RFC3339
	Page     int
	PageSize int
}

type ExecutionRepo struct {
	db *gorm.DB
}

func NewExecutionRepo(db *gorm.DB) *ExecutionRepo {
	return &ExecutionRepo{db: db}
}

func (r *ExecutionRepo) FindByID(id uuid.UUID) (*model.JobExecution, error) {
	var exec model.JobExecution
	if err := r.db.Preload("Job").First(&exec, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrNotFound
		}
		return nil, err
	}
	return &exec, nil
}

func (r *ExecutionRepo) FindByJobID(jobID uuid.UUID, filter ExecutionFilter) ([]model.JobExecution, int64, error) {
	q := r.db.Model(&model.JobExecution{}).Where("job_id = ?", jobID)

	if filter.Status != "" {
		q = q.Where("status = ?", filter.Status)
	}
	if filter.FromDate != "" {
		if t, err := time.Parse(time.RFC3339, filter.FromDate); err == nil {
			q = q.Where("started_at >= ?", t)
		}
	}
	if filter.ToDate != "" {
		if t, err := time.Parse(time.RFC3339, filter.ToDate); err == nil {
			q = q.Where("started_at <= ?", t)
		}
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize < 1 {
		pageSize = defaultPageSize
	}

	var execs []model.JobExecution
	err := q.
		Order("started_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&execs).Error
	return execs, total, err
}

func (r *ExecutionRepo) Create(exec *model.JobExecution) error {
	return r.db.Create(exec).Error
}

func (r *ExecutionRepo) Update(exec *model.JobExecution) error {
	return r.db.Save(exec).Error
}

func (r *ExecutionRepo) Cancel(id uuid.UUID) error {
	res := r.db.Model(&model.JobExecution{}).
		Where("id = ? AND status = ?", id, "running").
		Updates(map[string]interface{}{
			"status":      "cancelled",
			"finished_at": time.Now(),
		})
	if res.RowsAffected == 0 {
		// Check if execution exists at all
		var count int64
		r.db.Model(&model.JobExecution{}).Where("id = ?", id).Count(&count)
		if count == 0 {
			return errors.ErrNotFound
		}
		return errors.ErrExecutionNotCancellable
	}
	return res.Error
}
