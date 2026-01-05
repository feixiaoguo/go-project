package model

import (
	"time"

	"gorm.io/gorm"
)

// NotificationType 通知类型枚举
type NotificationType int

const (
	NotificationTypeSystem   NotificationType = 0 // 系统通知
	NotificationTypeBusiness NotificationType = 1 // 业务通知
)

// NotificationStatus 通知状态枚举
type NotificationStatus int

const (
	NotificationStatusUnread NotificationStatus = 0 // 未读
	NotificationStatusRead   NotificationStatus = 1 // 已读
)

type Notification struct {
	ID         string             `gorm:"primaryKey;type:varchar(36)" json:"id"`
	ReceiverID string             `gorm:"type:varchar(36);not null;index" json:"receiver_id"` // 接收者用户ID
	Title      string             `gorm:"type:varchar(32);not null" json:"title"`             // 通知标题
	Content    string             `gorm:"type:text;not null" json:"content"`                  // 通知内容
	Type       NotificationType   `gorm:"type:tinyint;not null;default:0" json:"type"`        // 通知类型：0-系统通知，1-业务通知
	Status     NotificationStatus `gorm:"type:tinyint;not null;default:0" json:"status"`      // 通知状态：0-未读，1-已读
	CreatedAt  time.Time          `json:"created_at"`
	UpdatedAt  time.Time          `json:"updated_at"`
	DeletedAt  gorm.DeletedAt     `gorm:"index" json:"-"`
}

func (Notification) TableName() string {
	return "notifications"
}
