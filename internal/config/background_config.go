package config

import "github.com/spf13/viper"

type BackgroundConfig struct {
	EmailSender         string `mapstructure:"EMAIL_SENDER"`
	EmailSenderName     string `mapstructure:"EMAIL_SENDER_NAME"`
	EmailSenderPassword string `mapstructure:"EMAIL_SENDER_PASSWORD"`
	SMTPAddress         string `mapstructure:"EMAIL_SMTP_ADDR"`
	SMTPHost            string `mapstructure:"EMAIL_SMTP_HOST"`
	RedisAddr			string `mapstructure:"REDIS_ADDR"`
	HealthzAddr string `mapstructure:"BACKGROUND_HEALTHZ_ADDR"`
}

func LoadBackgroundConfig(path string) (config BackgroundConfig, err error) {
	viper.AddConfigPath(path)
	viper.SetConfigName("background")
	viper.SetConfigType("env")

	viper.AutomaticEnv()

	err = viper.ReadInConfig()
	if err != nil {
		return 
	}

	err = viper.Unmarshal(&config)
	return 
}