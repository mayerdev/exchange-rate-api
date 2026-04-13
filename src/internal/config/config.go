package config

import (
	"errors"
	"os"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	ErAPIKey    string
	ListenAddr  string
	Mode        string
	NatsURL     string
	NatsSubject string
}

func Load() (*Config, error) {
	viper.SetDefault("APP_LISTEN", "0.0.0.0:8080")
	viper.SetDefault("APP_MODE", "HTTP")
	viper.SetDefault("APP_NATS_URL", "nats://localhost:4222")
	viper.AutomaticEnv()

	if _, err := os.Stat(".env"); err == nil {
		viper.SetConfigFile(".env")
		viper.SetConfigType("env")
		_ = viper.ReadInConfig()
	}

	key := viper.GetString("APP_ERAPI_KEY")
	if key == "" {
		return nil, errors.New("APP_ERAPI_KEY is not set")
	}

	mode := strings.ToUpper(viper.GetString("APP_MODE"))
	if mode != "HTTP" && mode != "NATS" {
		return nil, errors.New("APP_MODE must be HTTP or NATS")
	}

	subject := viper.GetString("APP_NATS_SUBJECT")
	if mode == "NATS" && subject == "" {
		return nil, errors.New("APP_NATS_SUBJECT is required in NATS mode")
	}

	return &Config{
		ErAPIKey:    key,
		ListenAddr:  viper.GetString("APP_LISTEN"),
		Mode:        mode,
		NatsURL:     viper.GetString("APP_NATS_URL"),
		NatsSubject: subject,
	}, nil
}
