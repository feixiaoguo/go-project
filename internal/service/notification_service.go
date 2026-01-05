package service

import (
	"context"
	"errors"
	"log"
	"unicode/utf8"

	"tmp/internal/kafka"
	"tmp/internal/model"
	"tmp/internal/repository"

	"github.com/google/uuid"
)

type NotificationService interface {
	CreateNotification(ctx context.Context, req *CreateNotificationRequest) (*CreateNotificationResponse, error)
}

type CreateNotificationRequest struct {
	ReceiverID string `json:"receiver_id" binding:"required"` // 接收者用户ID
	Title      string `json:"title" binding:"required"`       // 通知标题
	Content    string `json:"content" binding:"required"`     // 通知内容
	Type       int    `json:"type" binding:"min=0,max=1"`     // 通知类型：0-系统通知，1-业务通知
}

type CreateNotificationResponse struct {
	ID         string `json:"id"`
	ReceiverID string `json:"receiver_id"`
	Title      string `json:"title"`
	Content    string `json:"content"`
	Type       int    `json:"type"`
	Status     int    `json:"status"`
	CreatedAt  string `json:"created_at"`
}

type notificationService struct {
	notificationRepo repository.NotificationRepository
	userRepo         repository.UserRepository
	kafkaProducer    *kafka.Producer
}

func NewNotificationService(
	notificationRepo repository.NotificationRepository,
	userRepo repository.UserRepository,
	kafkaProducer *kafka.Producer,
) NotificationService {
	return &notificationService{
		notificationRepo: notificationRepo,
		userRepo:         userRepo,
		kafkaProducer:    kafkaProducer,
	}
}

func (s *notificationService) CreateNotification(ctx context.Context, req *CreateNotificationRequest) (*CreateNotificationResponse, error) {
	// 参数校验
	if err := s.validateCreateNotificationRequest(req); err != nil {
		return nil, err
	}

	// 业务校验：验证接收者用户是否存在（先查Redis，再查MySQL）
	cachedUser, err := s.userRepo.GetCachedUser(ctx, req.ReceiverID)
	if err != nil {
		// Redis查询出错，记录日志但继续从数据库查询
		log.Printf("从Redis查询用户失败: %v", err)
	}
	if cachedUser == nil {
		// Redis中没有，从数据库查询
		user, err := s.userRepo.FindByID(ctx, req.ReceiverID)
		if err != nil {
			return nil, err
		}
		if user == nil {
			return nil, errors.New("接收者用户不存在")
		}
		// 查询到用户后，写入Redis缓存
		if err := s.userRepo.CacheUser(ctx, user); err != nil {
			// 缓存失败不影响验证结果，记录日志即可
			log.Printf("缓存用户到Redis失败: %v", err)
		}
	}

	// 生成唯一通知ID
	notificationID := uuid.New().String()

	// 创建通知
	notification := &model.Notification{
		ID:         notificationID,
		ReceiverID: req.ReceiverID,
		Title:      req.Title,
		Content:    req.Content,
		Type:       model.NotificationType(req.Type),
		Status:     model.NotificationStatusUnread, // 默认未读
	}

	// 保存到MySQL
	if err := s.notificationRepo.Create(ctx, notification); err != nil {
		return nil, err
	}

	// 更新Redis中该用户的未读通知数（自增1，永久缓存）
	if err := s.notificationRepo.IncrementUnreadCount(ctx, req.ReceiverID); err != nil {
		// 缓存失败不影响通知创建，记录日志即可
		log.Printf("更新Redis未读通知数失败: %v", err)
	}

	// 异步发送通知消息到 Kafka
	if s.kafkaProducer != nil {
		s.kafkaProducer.SendNotificationMessage(ctx, &kafka.NotificationMessage{
			UserID:   notification.ReceiverID,
			NoticeID: notification.ID,
			Title:    notification.Title,
			Content:  notification.Content,
			Type:     int(notification.Type),
		})
	}

	// 返回响应
	return &CreateNotificationResponse{
		ID:         notification.ID,
		ReceiverID: notification.ReceiverID,
		Title:      notification.Title,
		Content:    notification.Content,
		Type:       int(notification.Type),
		Status:     int(notification.Status),
		CreatedAt:  notification.CreatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

func (s *notificationService) validateCreateNotificationRequest(req *CreateNotificationRequest) error {
	// 用户ID校验：非空
	if req.ReceiverID == "" {
		return errors.New("接收者用户ID不能为空")
	}

	// 通知标题校验：非空，长度1-32位
	titleLen := utf8.RuneCountInString(req.Title)
	if titleLen == 0 {
		return errors.New("通知标题不能为空")
	}
	if titleLen < 1 || titleLen > 32 {
		return errors.New("通知标题长度必须在1-32位之间")
	}

	// 通知内容校验：非空
	if req.Content == "" {
		return errors.New("通知内容不能为空")
	}

	// 通知类型校验：必须是合法的枚举值（0-系统通知，1-业务通知）
	if req.Type != int(model.NotificationTypeSystem) && req.Type != int(model.NotificationTypeBusiness) {
		return errors.New("通知类型必须为0（系统通知）或1（业务通知）")
	}

	return nil
}
