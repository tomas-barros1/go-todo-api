package db

import (
	"github.com/tomas-barros1/go-todo-api/config"
	"github.com/tomas-barros1/go-todo-api/models"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func Connect() (*gorm.DB, error) {
	db, err := gorm.Open(mysql.Open(config.Cfg.DB_DSN), &gorm.Config{})

	db.AutoMigrate(&models.Todo{}, &models.User{})

	return db, err
}
