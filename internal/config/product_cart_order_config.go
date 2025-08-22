package config

import (
	"time"

	"github.com/spf13/viper"
)

type ProductCartOrderConfig struct {
	DSN               string 		`mapstructure:"DSN"`
	SecretKey         string 		`mapstructure:"SECRET_KEY"`
	HttpServerAddress string		`mapstructure:"HTTP_SERVER_ADDRESS"`
	TokenDuration     time.Duration `mapstructure:"TOKEN_DURATION"`
}

func LoadProductCartOrderConfig(path string) (config ProductCartOrderConfig, err error) {
	viper.AddConfigPath(path)
	viper.SetConfigName("product_cart_order")
	viper.SetConfigType("env")

	viper.AutomaticEnv()

	err = viper.ReadInConfig()
	if err != nil {
		return
	}

	err = viper.Unmarshal(&config)
	return
}