package db

import (
	"github.com/tomas-barros1/go-todo-api/models"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func Connect() (*gorm.DB, error) {
	dsn := "root:root@tcp(127.0.0.1:3306)/todo_api_go?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})

	db.AutoMigrate(models.Todo{}, models.User{})

	return db, err
}
