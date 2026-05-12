package models

import "gorm.io/gorm"

type Todo struct {
	gorm.Model
	Description string `json:"description"`
	Done        bool   `gorm:"default:false" json:"done"`
	UserID      uint   `json:"user_id"`
	User        User   `json:"user,omitempty"`
}
