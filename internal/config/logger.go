package config

import "smart-eye-v2/pkg/logger"

type LoggerConfig struct {
	Options    logger.Options        `mapstructure:"options"`
	Categories []logger.LoggerConfig `mapstructure:"categories"`
}
