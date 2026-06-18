package models

import (
	"time"

	"github.com/google/uuid"
)

type File struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ProjectID    uuid.UUID `gorm:"type:uuid;not null;index" json:"projectId"`
	OriginalName string    `gorm:"type:varchar(512);not null" json:"originalName"`
	ContentType  string    `gorm:"type:varchar(255)" json:"contentType"`
	SizeBytes    int64     `gorm:"not null" json:"sizeBytes"`
	SHA256       string    `gorm:"type:char(64);index" json:"sha256"`
	StoragePath  string    `gorm:"type:text;not null" json:"storagePath"`
	Status       string    `gorm:"type:varchar(16);not null;default:'uploaded'" json:"status"`
	UploadedAt   time.Time `gorm:"type:timestamp;not null;default:now();autoCreateTime" json:"uploadedAt"`

	Project *Project `gorm:"foreignKey:ProjectID;constraint:OnDelete:CASCADE" json:"-"`
}

func (File) TableName() string {
	return "files"
}
