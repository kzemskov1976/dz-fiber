package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port uint16
	Dsn  string
}

func NewConfig() *Config {
	return &Config{
		Port: uint16(getUint("PORT", 3000)),
		Dsn:  getString("DSN", ""),
	}
}

type LoggerConfig struct {
	Level  string
	Format string
}

func NewLoggerConfig() *LoggerConfig {
	return &LoggerConfig{
		Level:  getString("LOG_LEVEL", "info"),
		Format: getString("LOG_FORMAT", "json"),
	}
}

func getString(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func getInt(key string, defaultValue int) int {
	value, err := strconv.Atoi(os.Getenv(key))
	if err != nil {
		return defaultValue
	}
	return value
}

func getUint(key string, defaultValue uint) uint {
	value, err := strconv.ParseUint(os.Getenv(key), 10, 32)
	if err != nil {
		return defaultValue
	}
	return uint(value)
}

func Init() {
	if err := godotenv.Load(); err != nil {
		fmt.Println("error loading .env")
	}
}
