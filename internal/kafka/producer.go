package kafka

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"tmp/internal/config"

	"github.com/segmentio/kafka-go"
)

type NotificationMessage struct {
	UserID   string `json:"user_id"`   // 用户ID
	NoticeID string `json:"notice_id"` // 通知ID
	Title    string `json:"title"`     // 通知标题
	Content  string `json:"content"`   // 通知内容
	Type     int    `json:"type"`      // 通知类型：0-系统通知，1-业务通知
}

type Producer struct {
	writer *kafka.Writer
	topic  string
}

func NewProducer(cfg *config.KafkaConfig) *Producer {
	writer := &kafka.Writer{
		Addr:     kafka.TCP(cfg.Brokers...),
		Topic:    cfg.Topic,
		Balancer: &kafka.LeastBytes{},
		Async:    true, // 异步发送
	}

	return &Producer{
		writer: writer,
		topic:  cfg.Topic,
	}
}

// SendNotificationMessage 异步发送通知消息到 Kafka
func (p *Producer) SendNotificationMessage(ctx context.Context, msg *NotificationMessage) {
	go func() {
		// 创建一个独立的context，避免使用请求的context（请求完成后会被取消）
		// 设置30秒超时，确保Kafka发送操作有足够的时间完成
		sendCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		// 序列化消息
		messageBytes, err := json.Marshal(msg)
		if err != nil {
			log.Printf("序列化通知消息失败: %v, 消息内容: %+v", err, msg)
			return
		}

		// 发送消息到 Kafka
		err = p.writer.WriteMessages(sendCtx, kafka.Message{
			Key:   []byte(msg.UserID), // 使用用户ID作为key，保证同一用户的消息有序
			Value: messageBytes,
		})

		if err != nil {
			log.Printf("发送通知消息到Kafka失败: %v, 消息内容: %+v", err, msg)
			return
		}

		log.Printf("成功发送通知消息到Kafka: 用户ID=%s, 通知ID=%s, 标题=%s", msg.UserID, msg.NoticeID, msg.Title)
	}()
}

// Close 关闭生产者
func (p *Producer) Close() error {
	return p.writer.Close()
}
