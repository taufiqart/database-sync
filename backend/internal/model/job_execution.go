package model

import (
	"time"

	"github.com/google/uuid"
)

type JobExecution struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;" json:"id"`
	JobID           uuid.UUID  `gorm:"type:uuid;not null;index" json:"job_id"`
	Status          string     `gorm:"type:varchar(20);not null;default:running;check:status IN ('running','success','failed','cancelled')" json:"status"`
	TriggeredBy     string     `gorm:"type:varchar(20);not null;check:triggered_by IN ('scheduler','manual')" json:"triggered_by"`
	StartedAt       time.Time  `json:"started_at"`
	FinishedAt      *time.Time `json:"finished_at,omitempty"`
	DurationSeconds *int       `json:"duration_seconds,omitempty"`
	RowsSynced      *int       `json:"rows_synced,omitempty"`
	ErrorMessage    *string    `gorm:"type:text" json:"error_message,omitempty"`
	Logs            *string    `gorm:"type:text" json:"logs,omitempty"`
	RetryAttempt    int        `gorm:"default:0" json:"retry_attempt"`
	CreatedAt       time.Time  `json:"created_at"`

	// Relations
	Job *SyncJob `gorm:"foreignKey:JobID" json:"job,omitempty"`
}

func (JobExecution) TableName() string { return "job_executions" }
