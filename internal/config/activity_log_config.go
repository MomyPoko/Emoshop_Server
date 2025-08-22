package config

import "github.com/spf13/viper"

type ActivityLogConfig struct {
	DSN               string `mapstructure:"DSN"`
	HttpServerAddress string `mapstructure:"HTTP_SERVER_ADDRESS"`
}

func LoadActivityLogConfig(path string) (config ActivityLogConfig, err error) {
	viper.AddConfigPath(path)
	viper.SetConfigName("activitylog")
	viper.SetConfigType("env")

	viper.AutomaticEnv()

	err = viper.ReadInConfig()
	if err != nil {
		return
	}

	err = viper.Unmarshal(&config)
	return
}