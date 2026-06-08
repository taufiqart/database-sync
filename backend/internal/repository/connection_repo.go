package repository

import (
	"database-sync/internal/model"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ConnectionRepo struct {
	db *gorm.DB
}

func NewConnectionRepo(db *gorm.DB) *ConnectionRepo {
	return &ConnectionRepo{db: db}
}

func (r *ConnectionRepo) FindByID(id uuid.UUID) (*model.DatabaseConnection, error) {
	var conn model.DatabaseConnection
	err := r.db.Preload("Creator").First(&conn, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &conn, nil
}

func (r *ConnectionRepo) FindByIDAndUser(id, userID uuid.UUID) (*model.DatabaseConnection, error) {
	var conn model.DatabaseConnection
	err := r.db.Preload("Creator").First(&conn, "id = ? AND created_by = ?", id, userID).Error
	if err != nil {
		return nil, err
	}
	return &conn, nil
}

func (r *ConnectionRepo) Create(conn *model.DatabaseConnection) error {
	return r.db.Create(conn).Error
}

func (r *ConnectionRepo) Update(conn *model.DatabaseConnection) error {
	return r.db.Save(conn).Error
}

func (r *ConnectionRepo) Delete(conn *model.DatabaseConnection) error {
	return r.db.Delete(conn).Error
}

type ListOptions struct {
	Page    int
	PerPage int
	Type    string
	UserID  uuid.UUID // if set, filter by owner
}

type ListResult struct {
	Data       []model.DatabaseConnection
	Total      int64
	Page       int
	PerPage    int
	TotalPages int
}

func (r *ConnectionRepo) List(opts ListOptions) (*ListResult, error) {
	q := r.db.Model(&model.DatabaseConnection{}).Preload("Creator")

	if opts.Type != "" {
		q = q.Where("type = ?", opts.Type)
	}
	if opts.UserID != uuid.Nil {
		q = q.Where("created_by = ?", opts.UserID)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, err
	}

	if opts.Page < 1 {
		opts.Page = 1
	}
	if opts.PerPage < 1 || opts.PerPage > 100 {
		opts.PerPage = 20
	}

	var data []model.DatabaseConnection
	offset := (opts.Page - 1) * opts.PerPage
	if err := q.Offset(offset).Limit(opts.PerPage).Order("created_at DESC").Find(&data).Error; err != nil {
		return nil, err
	}

	totalPages := int(total) / opts.PerPage
	if int(total)%opts.PerPage != 0 {
		totalPages++
	}

	return &ListResult{
		Data:       data,
		Total:      total,
		Page:       opts.Page,
		PerPage:    opts.PerPage,
		TotalPages: totalPages,
	}, nil
}

func (r *ConnectionRepo) CreateAuditLog(userID uuid.UUID, action, resource, resourceID string, detail *string, ip string) error {
	detailStr := ""
	if detail != nil {
		detailStr = *detail
	}
	return r.db.Create(&model.AuditLog{
		UserID:     userID,
		Action:     action,
		Resource:   resource,
		ResourceID: resourceID,
		Detail:     &detailStr,
		IP:         ip,
	}).Error
}

func (r *ConnectionRepo) UpdateStatus(id uuid.UUID, status string) error {
	now := time.Now()
	return r.db.Model(&model.DatabaseConnection{}).Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":          status,
			"last_checked_at": now,
		}).Error
}
