package database

import "tmp/internal/model"

func AutoMigrate() error {
	return DB.AutoMigrate(&model.User{}, &model.Notification{})
}
