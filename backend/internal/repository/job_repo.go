package repository

import (
	"time"

	"database-sync/internal/errors"
	"database-sync/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// JobFilter holds optional filter criteria for listing sync jobs.
type JobFilter struct {
	Status   string
	Type     string // source connection type (mysql, postgresql, etc.)
	UserID   uuid.UUID
	Search   string // matches name or description
	Page     int
	PageSize int
}

const defaultPageSize = 20

type JobRepo struct {
	db *gorm.DB
}

func NewJobRepo(db *gorm.DB) *JobRepo {
	return &JobRepo{db: db}
}

func (r *JobRepo) FindByID(id uuid.UUID, preload ...string) (*model.SyncJob, error) {
	q := r.db
	for _, p := range preload {
		q = q.Preload(p)
	}
	var job model.SyncJob
	if err := q.First(&job, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrNotFound
		}
		return nil, err
	}
	return &job, nil
}

func (r *JobRepo) FindByIDAndUser(id, userID uuid.UUID, preload ...string) (*model.SyncJob, error) {
	q := r.db.Where("created_by = ?", userID)
	for _, p := range preload {
		q = q.Preload(p)
	}
	var job model.SyncJob
	if err := q.First(&job, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrNotFound
		}
		return nil, err
	}
	return &job, nil
}

func (r *JobRepo) Create(job *model.SyncJob) error {
	return r.db.Create(job).Error
}

func (r *JobRepo) Update(job *model.SyncJob) error {
	return r.db.Save(job).Error
}

func (r *JobRepo) Delete(id uuid.UUID) error {
	res := r.db.Delete(&model.SyncJob{}, "id = ?", id)
	if res.RowsAffected == 0 {
		return errors.ErrNotFound
	}
	return res.Error
}

func (r *JobRepo) List(filter JobFilter) ([]model.SyncJob, int64, error) {
	q := r.db.Model(&model.SyncJob{})

	if filter.Status != "" {
		q = q.Where("status = ?", filter.Status)
	}
	if filter.Type != "" {
		q = q.Where("source_connection_id IN (SELECT id FROM database_connections WHERE type = ?)", filter.Type)
	}
	if filter.UserID != uuid.Nil {
		q = q.Where("created_by = ?", filter.UserID)
	}
	if filter.Search != "" {
		like := "%" + filter.Search + "%"
		q = q.Where("name LIKE ? OR COALESCE(description, '') LIKE ?", like, like)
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

	var jobs []model.SyncJob
	err := q.
		Preload("SourceConnection").
		Preload("DestinationConnection").
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&jobs).Error
	return jobs, total, err
}

// ActiveScheduledJobs returns all active jobs with a schedule type (not draft).
func (r *JobRepo) ActiveScheduledJobs() ([]model.SyncJob, error) {
	var jobs []model.SyncJob
	err := r.db.
		Where("status = ?", "active").
		Where("schedule_type IS NOT NULL").
		Find(&jobs).Error
	return jobs, err
}

// FindByName checks for duplicate names.
func (r *JobRepo) FindByName(name string, excludeID uuid.UUID) (*model.SyncJob, error) {
	var job model.SyncJob
	q := r.db.Where("name = ?", name)
	if excludeID != uuid.Nil {
		q = q.Where("id != ?", excludeID)
	}
	err := q.First(&job).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &job, nil
}

// Audit log helper.
func (r *JobRepo) LogAudit(userID uuid.UUID, action, resource, resourceID string, detail *string, ip string) error {
	entry := &model.AuditLog{
		UserID:     userID,
		Action:     action,
		Resource:   resource,
		ResourceID: resourceID,
		Detail:     detail,
		IP:         ip,
	}
	return r.db.Create(entry).Error
}

// ListByIDs fetches multiple jobs by their IDs (for batch scheduler init).
func (r *JobRepo) ListByIDs(ids []uuid.UUID) ([]model.SyncJob, error) {
	var jobs []model.SyncJob
	err := r.db.Where("id IN ?", ids).Find(&jobs).Error
	return jobs, err
}

// UpdateNextRunAt updates only the next_run_at timestamp.
func (r *JobRepo) UpdateNextRunAt(id uuid.UUID, nextRunAt *time.Time) error {
	return r.db.Model(&model.SyncJob{}).Where("id = ?", id).Update("next_run_at", nextRunAt).Error
}

// UpdateLastRunAt updates only the last_run_at timestamp.
func (r *JobRepo) UpdateLastRunAt(id uuid.UUID, lastRunAt time.Time) error {
	return r.db.Model(&model.SyncJob{}).Where("id = ?", id).Update("last_run_at", lastRunAt).Error
}
