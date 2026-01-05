package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"tmp/internal/config"
	"tmp/internal/controller"
	"tmp/internal/database"
	"tmp/internal/kafka"
	"tmp/internal/repository"
	"tmp/internal/router"
	"tmp/internal/service"
)

func main() {
	// 加载配置
	cfg := config.LoadConfig()

	// 初始化数据库
	if err := database.InitDatabase(cfg); err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}

	// 初始化repository
	userRepo := repository.NewUserRepository(database.DB, database.Redis)
	notificationRepo := repository.NewNotificationRepository(database.DB, database.Redis)

	// 初始化Kafka生产者
	kafkaProducer := kafka.NewProducer(&cfg.Kafka)
	defer kafkaProducer.Close()

	// 初始化service
	userService := service.NewUserService(userRepo)
	notificationService := service.NewNotificationService(notificationRepo, userRepo, kafkaProducer)

	// 初始化controller
	userController := controller.NewUserController(userService)
	notificationController := controller.NewNotificationController(notificationService)

	// 初始化Kafka消费者（使用多个协程并发消费）
	consumerGroupID := getEnv("KAFKA_CONSUMER_GROUP_ID", "notification-consumer-group")
	workerCount := 3 // 默认3个协程并发消费
	kafkaConsumer := kafka.NewConsumer(&cfg.Kafka, consumerGroupID)
	kafkaConsumer.Start(workerCount)
	defer kafkaConsumer.Stop()

	// 设置路由
	r := router.SetupRouter(userController, notificationController)

	// 优雅关闭：监听系统信号
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// 在协程中启动服务器
	go func() {
		addr := ":" + cfg.Server.Port
		log.Printf("服务器启动在端口 %s", addr)
		if err := r.Run(addr); err != nil {
			log.Fatalf("服务器启动失败: %v", err)
		}
	}()

	// 等待中断信号
	<-sigChan
	log.Println("收到停止信号，正在优雅关闭...")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
