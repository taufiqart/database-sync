package model

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AutoMigrate runs all table migrations.
func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&User{},
		&DatabaseConnection{},
		&SyncJob{},
		&JobExecution{},
		&AuditLog{},
		&Setting{},
	)
}

// BeforeCreate hooks for UUID generation
func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil { u.ID = uuid.New() }
	return nil
}
func (d *DatabaseConnection) BeforeCreate(tx *gorm.DB) error {
	if d.ID == uuid.Nil { d.ID = uuid.New() }
	return nil
}
func (s *SyncJob) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil { s.ID = uuid.New() }
	return nil
}
func (j *JobExecution) BeforeCreate(tx *gorm.DB) error {
	if j.ID == uuid.Nil { j.ID = uuid.New() }
	return nil
}
func (a *AuditLog) BeforeCreate(tx *gorm.DB) error {
	if a.ID == uuid.Nil { a.ID = uuid.New() }
	return nil
}
