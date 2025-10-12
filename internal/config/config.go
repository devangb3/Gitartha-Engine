package config

import (
	"log"
	"sync"

	"github.com/spf13/viper"
)

type Config struct {
	Environment  string `mapstructure:"ENV"`
	Port         string `mapstructure:"PORT"`
	DatabaseURL  string `mapstructure:"DATABASE_URL"`
	LogLevel     string `mapstructure:"LOG_LEVEL"`
	MLServiceURL string `mapstructure:"ML_SERVICE_URL"`
}

var (
	cfg  Config
	once sync.Once
)

func Load() Config {
	once.Do(func() {
		viper.SetConfigFile(".env")
		viper.SetConfigType("env")
		viper.AutomaticEnv()

		if err := viper.ReadInConfig(); err != nil {
			log.Printf("config: proceeding without .env file: %v", err)
		}

		viper.SetDefault("ENV", "development")
		viper.SetDefault("PORT", "8186")
		viper.SetDefault("LOG_LEVEL", "info")
		viper.SetDefault("ML_SERVICE_URL", "http://localhost:5961")

		if err := viper.Unmarshal(&cfg); err != nil {
			log.Fatalf("config: unable to decode into struct: %v", err)
		}
	})

	return cfg
}
