package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type SyncJob struct {
	ID                     uuid.UUID      `gorm:"type:uuid;primaryKey;" json:"id"`
	Name                   string         `gorm:"size:100;not null" json:"name"`
	Description            *string        `gorm:"type:text" json:"description,omitempty"`
	Status                 string         `gorm:"type:varchar(20);not null;default:draft;check:status IN ('active','disabled','draft')" json:"status"`
	SourceConnectionID     uuid.UUID      `gorm:"type:uuid;not null" json:"source_connection_id"`
	SourceTable            string         `gorm:"size:255;not null" json:"source_table"`
	DestinationConnectionID uuid.UUID     `gorm:"type:uuid;not null" json:"destination_connection_id"`
	DestinationTable       string         `gorm:"size:255;not null" json:"destination_table"`
	FieldMapping           *string        `gorm:"type:json" json:"field_mapping,omitempty"`
	SyncMode               string         `gorm:"type:varchar(20);not null;default:full;check:sync_mode IN ('full','incremental')" json:"sync_mode"`
	ScheduleType           string         `gorm:"type:varchar(20);not null;check:schedule_type IN ('interval','cron','one_time')" json:"schedule_type"`
	ScheduleConfig         string         `gorm:"type:json;not null" json:"schedule_config"`
	Timezone               string         `gorm:"size:50;default:UTC" json:"timezone"`
	RetryCount             int            `gorm:"default:3" json:"retry_count"`
	RetryDelaySeconds      int            `gorm:"default:300" json:"retry_delay_seconds"`
	NotifyOnSuccess        bool           `gorm:"default:false" json:"notify_on_success"`
	NotifyOnFailed         bool           `gorm:"default:false" json:"notify_on_failed"`
	NotificationChannels   string         `gorm:"type:text;default:''" json:"notification_channels"` // comma-separated: discord,telegram
	NextRunAt              *time.Time     `json:"next_run_at,omitempty"`
	LastRunAt              *time.Time     `json:"last_run_at,omitempty"`
	CreatedBy              uuid.UUID      `gorm:"type:uuid;not null" json:"created_by"`
	CreatedAt              time.Time      `json:"created_at"`
	UpdatedAt              time.Time      `json:"updated_at"`
	DeletedAt              gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	SourceConnection      *DatabaseConnection `gorm:"foreignKey:SourceConnectionID" json:"source_connection,omitempty"`
	DestinationConnection *DatabaseConnection `gorm:"foreignKey:DestinationConnectionID" json:"destination_connection,omitempty"`
	Creator               *User               `gorm:"foreignKey:CreatedBy" json:"creator,omitempty"`
}

func (SyncJob) TableName() string { return "sync_jobs" }
