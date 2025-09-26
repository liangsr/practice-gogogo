package repository

import (
	"fmt"
	"smart-eye-v2/internal/model"

	"gorm.io/gorm"
)

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *userRepository {
	return &userRepository{db: db}
}

func (r *userRepository) GetUserByUsername(username string) (*model.User, error) {
	var user model.User
	if err := r.db.Table(user.TableName()).Where("username = ?", username).First(&user).Error; err != nil {
		fmt.Println(err)
		return nil, err
	}
	return &user, nil
}
