package models

import (
	"time"

	"github.com/google/uuid"
)

type Project struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name        string    `gorm:"type:varchar(255);not null;uniqueIndex" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	Status      string    `gorm:"type:varchar(32);not null;default:'active';index" json:"status"`
	CreatedAt   time.Time `gorm:"type:timestamp;not null;default:now();autoCreateTime" json:"createdAt"`
	UpdatedAt   time.Time `gorm:"type:timestamp;not null;default:now();autoUpdateTime" json:"updatedAt"`
}

func (Project) TableName() string {
	return "projects"
}
