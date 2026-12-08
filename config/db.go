package config

import (
	"blog/internal/model"
	"fmt"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// DB 全局数据库
var DB *gorm.DB

// InitDB 初始化数据库
func InitDB() error {
	dsn := AppConfig.Database.Dsn
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})

	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}

	if err := db.AutoMigrate(&model.Post{}, &model.User{}); err != nil {
		return fmt.Errorf("auto migrate: %w", err)
	}

	DB = db

	return nil
}
