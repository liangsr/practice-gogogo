package model

import (
	"time"
)

type User struct {
	ID             uint      `json:"id" gorm:"column:id;primaryKey;autoIncrement"`
	Username       string    `json:"username" gorm:"column:username"`
	Password       string    `json:"password" gorm:"column:password"`
	RealName       string    `json:"truename" gorm:"column:truename"`
	Avatar         string    `json:"avatar" gorm:"column:avatar"`
	OrgId          uint      `json:"org_id" gorm:"column:org_id"`
	Phone          string    `json:"phone" gorm:"column:phone"`
	Email          string    `json:"email" gorm:"column:email"`
	Status         string    `json:"status" gorm:"column:status"`
	CreatedAt      time.Time `gorm:"column:create_time"`
	UpdatedAt      time.Time `gorm:"column:update_time"`
	IsDeleted      string    `gorm:"column:del_flag"`
	RegistrationId string    `json:"registration_id" gorm:"column:registration_id"`
}

func (User) TableName() string {
	return "sys_user"
}
