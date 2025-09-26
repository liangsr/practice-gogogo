package repository

import (
	"fmt"
	"time"

	"smart-eye-v2/internal/config"
	"smart-eye-v2/internal/constants"

	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Database interface {
	GetDB() *gorm.DB
	GetUserRepository() *userRepository
}

var db *gorm.DB

func InitDatabase(cfg *config.DBConfig) {
	var dsn string
	var err error
	switch cfg.Type {
	case constants.DBTypeMySQL:
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
			cfg.Username, cfg.Password, cfg.Host, cfg.Port, cfg.Database, cfg.Charset)
		db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	case constants.DBTypePostgres:
		dsn = fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable TimeZone=Asia/Shanghai",
			cfg.Host, cfg.Port, cfg.Username, cfg.Password, cfg.Database)
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	default:
		panic(fmt.Sprintf("unsupported database type: %s", cfg.Type))
	}

	if err != nil {
		panic(err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		panic(err)
	}

	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	connMaxLifetime, err := time.ParseDuration(cfg.ConnMaxLifetime)
	if err != nil {
		connMaxLifetime = 15 * time.Minute
	}
	sqlDB.SetConnMaxLifetime(connMaxLifetime)
}

func GetDB() *gorm.DB {
	return db
}

func GetUserRepository() *userRepository {
	return NewUserRepository(db)
}

func GetUserTokenRepository() *userTokenRepository {
	return NewUserTokenRepository(db)
}
