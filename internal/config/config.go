package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

type Config struct {
	DB     *DBConfig
	Server *ServerConfig
	Auth   *AuthConfig
	Logger *LoggerConfig
}

var config *Config

func loadYAMLModule(module, env string, out interface{}) error {
	v := viper.New()

	// 1) 读取基础配置（必须存在）
	base := filepath.Join("configs", "base", module+".yaml")
	if _, err := os.Stat(base); err != nil {
		return fmt.Errorf("base config missing: %s", base)
	}
	v.SetConfigFile(base)
	if err := v.ReadInConfig(); err != nil {
		return err
	}

	// 2) 合并环境覆盖（可选）
	envFile := filepath.Join("configs", env, fmt.Sprintf("%s.yaml", module))
	if _, err := os.Stat(envFile); err == nil {
		v.SetConfigFile(envFile)
		if err := v.MergeInConfig(); err != nil {
			return err
		}
	}

	return v.Unmarshal(out)
}

func Load(env string) (*Config, error) {
	var server ServerConfig
	if err := loadYAMLModule("server", env, &server); err != nil {
		return nil, err
	}

	var db DBConfig
	if err := loadYAMLModule("db", env, &db); err != nil {
		return nil, err
	}

	var auth AuthConfig
	if err := loadYAMLModule("auth", env, &auth); err != nil {
		return nil, err
	}

	var logger LoggerConfig
	if err := loadYAMLModule("logger", env, &logger); err != nil {
		return nil, err
	}

	config = &Config{
		DB:     &db,
		Server: &server,
		Auth:   &auth,
		Logger: &logger,
	}

	return config, nil
}

func GetConfig() *Config {
	return config
}
