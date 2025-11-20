package mysql

import (
	"github.com/noobone/go-clean-arch/app/helloworld/internal/adapter/repository"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// NewGormDB 初始化 MySQL 连接
func NewGormDB() (*gorm.DB, error) {
	dsn := "root:password@tcp(127.0.0.1:3306)/test?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// 自动迁移数据库表（仅开发环境使用）
	err = db.AutoMigrate(&repository.UserDO{})
	if err != nil {
		return nil, err
	}

	return db, nil
}
