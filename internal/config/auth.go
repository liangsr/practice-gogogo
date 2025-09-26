package config

type AuthConfig struct {
	Auths      []Auth   `mapstructure:"auths"`
	Platform   Platform `mapstructure:"platform"`
	Header     string   `mapstructure:"header"`
	Key        string   `mapstructure:"key"`
	Expired    string   `mapstructure:"expired"`
	SessionKey string   `mapstructure:"sessionKey"`
}

type Auth struct {
	Name      string `json:"name"`
	Key       string `json:"key"`
	SecretKey string `json:"secretKey"`
}

type Platform struct {
	MOBILE_APP string `json:"MOBILE_APP"`
	PC_WEB     string `json:"PC_WEB"`
}
