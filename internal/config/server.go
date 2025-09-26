package config

type ServerConfig struct {
	Port    string `mapstructure:"port"`
	SiteUrl string `mapstructure:"site_url"`
	WsUrl   string `mapstructure:"ws_url"`
}
