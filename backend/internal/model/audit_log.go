package model

import (
	"time"

	"github.com/google/uuid"
)

type AuditLog struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey;" json:"id"`
	UserID     uuid.UUID  `gorm:"type:uuid;index" json:"user_id"`
	Action     string     `gorm:"size:100;not null" json:"action"`
	Resource   string     `gorm:"size:100" json:"resource"`
	ResourceID string     `gorm:"size:100" json:"resource_id,omitempty"`
	Detail     *string    `gorm:"type:text" json:"detail,omitempty"`
	IP         string     `gorm:"size:45" json:"ip,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}

func (AuditLog) TableName() string { return "audit_logs" }
