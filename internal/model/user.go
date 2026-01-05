package model

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        string         `gorm:"primaryKey;type:varchar(36)" json:"id"`
	Username  string         `gorm:"type:varchar(16);not null;index" json:"username"`
	Phone     string         `gorm:"type:varchar(11);not null;uniqueIndex" json:"phone"`
	Password  string         `gorm:"type:varchar(255);not null" json:"-"` // 不返回密码字段
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (User) TableName() string {
	return "users"
}
