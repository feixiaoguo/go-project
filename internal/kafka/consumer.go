package kafka

import (
	"context"
	"encoding/json"
	"log"
	"sync"

	"tmp/internal/config"

	"github.com/segmentio/kafka-go"
)

type Consumer struct {
	reader *kafka.Reader
	topic  string
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

func NewConsumer(cfg *config.KafkaConfig, groupID string) *Consumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  cfg.Brokers,
		Topic:    cfg.Topic,
		GroupID:  groupID,
		MinBytes: 10e3, // 10KB
		MaxBytes: 10e6, // 10MB
	})

	ctx, cancel := context.WithCancel(context.Background())

	return &Consumer{
		reader: reader,
		topic:  cfg.Topic,
		ctx:    ctx,
		cancel: cancel,
	}
}

// Start 启动消费者，使用多个协程并发消费
func (c *Consumer) Start(workerCount int) {
	log.Printf("启动Kafka消费者，主题: %s, 工作协程数: %d", c.topic, workerCount)

	for i := 0; i < workerCount; i++ {
		c.wg.Add(1)
		go c.worker(i)
	}
}

// worker 工作协程，消费消息
func (c *Consumer) worker(workerID int) {
	defer c.wg.Done()

	log.Printf("消费者工作协程 %d 启动", workerID)

	for {
		// ReadMessage会阻塞，直到有消息或context取消
		// 当context被取消时，ReadMessage会立即返回context.Canceled错误
		message, err := c.reader.ReadMessage(c.ctx)
		if err != nil {
			// 如果是上下文取消，正常退出
			if err == context.Canceled || err == context.DeadlineExceeded {
				log.Printf("消费者工作协程 %d 收到停止信号: %v", workerID, err)
				return
			}
			// 其他错误（如网络错误、Kafka连接问题等），记录日志但继续消费
			log.Printf("消费者工作协程 %d 读取消息失败: %v，继续尝试", workerID, err)
			continue
		}

		// 处理消息
		if err := c.handleMessage(workerID, message); err != nil {
			// 处理失败，记录日志但继续消费（避免阻塞队列）
			// 注意：这里消息已经被消费了，但处理失败，实际项目中应该考虑重试或死信队列
			log.Printf("消费者工作协程 %d 处理消息失败: %v，消息已消费但处理失败", workerID, err)
			continue
		}
	}
}

// handleMessage 处理单条消息
func (c *Consumer) handleMessage(workerID int, message kafka.Message) error {
	// 反序列化消息
	var msg NotificationMessage
	if err := json.Unmarshal(message.Value, &msg); err != nil {
		return err
	}

	// 打印推送日志（练手阶段，后续可扩展短信/邮件推送）
	log.Printf("[推送日志] 工作协程=%d, 用户ID=%s, 通知ID=%s, 标题=%s, 内容=%s, 类型=%d",
		workerID, msg.UserID, msg.NoticeID, msg.Title, msg.Content, msg.Type)

	return nil
}

// Stop 停止消费者
func (c *Consumer) Stop() {
	log.Println("正在停止Kafka消费者...")
	c.cancel()
	c.wg.Wait()
	if err := c.reader.Close(); err != nil {
		log.Printf("关闭Kafka消费者失败: %v", err)
	}
	log.Println("Kafka消费者已停止")
}
