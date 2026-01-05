package database

import (
	"log"

	"tmp/internal/config"

	"github.com/go-redis/redis/v8"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var (
	DB    *gorm.DB
	Redis *redis.Client
)

func InitDatabase(cfg *config.Config) error {
	// 初始化MySQL
	if err := initMySQL(cfg); err != nil {
		return err
	}

	// 初始化Redis
	if err := initRedis(cfg); err != nil {
		return err
	}

	return nil
}

func initMySQL(cfg *config.Config) error {
	var err error
	DB, err = gorm.Open(mysql.Open(cfg.Database.DSN()), &gorm.Config{})
	if err != nil {
		return err
	}

	log.Println("MySQL连接成功")

	// 自动迁移
	if err := autoMigrate(); err != nil {
		return err
	}

	return nil
}

func initRedis(cfg *config.Config) error {
	Redis = redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	// 测试连接
	_, err := Redis.Ping(Redis.Context()).Result()
	if err != nil {
		return err
	}

	log.Println("Redis连接成功")
	return nil
}

func autoMigrate() error {
	return AutoMigrate()
}
