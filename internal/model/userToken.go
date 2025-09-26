package model

import (
	"time"
)

type UserToken struct {
	ID        uint      `json:"id" gorm:"column:id;primaryKey;autoIncrement"`
	UserID    uint      `json:"user_id" gorm:"column:user_id;not null"`
	Platform  string    `json:"platform" gorm:"column:platform"`
	Token     string    `json:"token" gorm:"column:token"`
	CreatedAt time.Time `json:"create_time" gorm:"column:create_time"`
	UpdatedAt time.Time `json:"update_time" gorm:"column:update_time"`
}

func (UserToken) TableName() string {
	return "sys_user_token"
}
