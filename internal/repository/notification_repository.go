package repository

import (
	"context"
	"fmt"

	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
	"tmp/internal/model"
)

type NotificationRepository interface {
	Create(ctx context.Context, notification *model.Notification) error
	IncrementUnreadCount(ctx context.Context, userID string) error
	GetUnreadCount(ctx context.Context, userID string) (int64, error)
}

type notificationRepository struct {
	db    *gorm.DB
	redis *redis.Client
}

func NewNotificationRepository(db *gorm.DB, redisClient *redis.Client) NotificationRepository {
	return &notificationRepository{
		db:    db,
		redis: redisClient,
	}
}

func (r *notificationRepository) Create(ctx context.Context, notification *model.Notification) error {
	return r.db.WithContext(ctx).Create(notification).Error
}

// IncrementUnreadCount 增加用户的未读通知数（永久缓存）
func (r *notificationRepository) IncrementUnreadCount(ctx context.Context, userID string) error {
	key := fmt.Sprintf("notification:unread_count:%s", userID)
	return r.redis.Incr(ctx, key).Err()
}

// GetUnreadCount 获取用户的未读通知数（优先从Redis获取）
func (r *notificationRepository) GetUnreadCount(ctx context.Context, userID string) (int64, error) {
	key := fmt.Sprintf("notification:unread_count:%s", userID)
	count, err := r.redis.Get(ctx, key).Int64()
	if err != nil {
		if err == redis.Nil {
			// Redis中没有，从数据库查询未读通知数
			var count int64
			err := r.db.WithContext(ctx).Model(&model.Notification{}).
				Where("receiver_id = ? AND status = ?", userID, model.NotificationStatusUnread).
				Count(&count).Error
			if err != nil {
				return 0, err
			}
			// 将查询结果写入Redis（永久缓存）
			if err := r.redis.Set(ctx, key, count, 0).Err(); err != nil {
				// 缓存失败不影响查询结果
			}
			return count, nil
		}
		return 0, err
	}
	return count, nil
}
