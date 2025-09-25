package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Dsn string
}

func NewConfig() *Config {
	return &Config{
		Dsn: getString("DSN", ""),
	}
}

func getString(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func AppInit() {
	if err := godotenv.Load(); err != nil {
		fmt.Println("error loading .env")
	}
}
