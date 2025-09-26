package repository

import (
	"fmt"
	"smart-eye-v2/internal/model"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type userTokenRepository struct {
	db *gorm.DB
}

func NewUserTokenRepository(db *gorm.DB) *userTokenRepository {
	return &userTokenRepository{db: db}
}

func (r *userTokenRepository) SaveUserToken(uid uint, platform string, token string) error {
	var userToken = model.UserToken{
		UserID:    uid,
		Platform:  platform,
		Token:     token,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "platform"}},
		DoUpdates: clause.AssignmentColumns([]string{"token", "update_time"}),
	}).Create(&userToken).Error; err != nil {
		fmt.Println(err)
		return err
	}
	return nil
}
