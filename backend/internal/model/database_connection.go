package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type DatabaseConnection struct {
	ID               uuid.UUID      `gorm:"type:uuid;primaryKey;" json:"id"`
	Name             string         `gorm:"size:100;not null" json:"name"`
	Type             string         `gorm:"type:varchar(20);not null;check:type IN ('mysql','postgresql','mongodb','sqlite')" json:"type"`
	Host             string         `gorm:"size:255" json:"host"`
	Port             int            `gorm:"default:0" json:"port"`
	Username         string         `gorm:"size:100" json:"username"`
	PasswordEncrypted string        `gorm:"type:text" json:"-"`
	DatabaseName     string         `gorm:"size:100" json:"database_name"`
	SSLEnabled        bool           `gorm:"default:false" json:"ssl_enabled"`
	SSLConfig         *string        `gorm:"type:json" json:"ssl_config,omitempty"`
	
	UseSSH            bool           `gorm:"default:false" json:"use_ssh"`
	SSHHost           string         `gorm:"size:255" json:"ssh_host,omitempty"`
	SSHPort           int            `gorm:"default:22" json:"ssh_port,omitempty"`
	SSHUser           string         `gorm:"size:100" json:"ssh_user,omitempty"`
	SSHPasswordEncrypted string      `gorm:"type:text" json:"-"`
	SSHKeyEncrypted   string         `gorm:"type:text" json:"-"`

	Status            string         `gorm:"type:varchar(20);default:unknown" json:"status"`
	LastCheckedAt    *time.Time     `json:"last_checked_at,omitempty"`
	CreatedBy        uuid.UUID      `gorm:"type:uuid;not null" json:"created_by"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	Creator *User `gorm:"foreignKey:CreatedBy" json:"creator,omitempty"`
}

func (DatabaseConnection) TableName() string { return "database_connections" }
