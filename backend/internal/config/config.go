package config

import (
	"fmt"
	"os"
	"github.com/joho/godotenv"
)

type Config struct {
	AppPort           string
	AppEnv            string
	DBHost            string
	DBPort            string
	DBUser            string
	DBPass            string
	DBName            string
	JWTSecret         string
	JWTExpire         string
	MidtransServerKey string
	MidtransClientKey string
}

var App *Config

func Load() {
	godotenv.Load()
	App = &Config{
		AppPort:           getEnv("APP_PORT", "8080"),
		AppEnv:            getEnv("APP_ENV", "development"),
		DBHost:            getEnv("DB_HOST", "127.0.0.1"),
		DBPort:            getEnv("DB_PORT", "3306"),
		DBUser:            getEnv("DB_USER", "root"),
		DBPass:            getEnv("DB_PASS", "@Ari37124693"),
		DBName:            getEnv("DB_NAME", "ecommerce_db"),
		JWTSecret:         getEnv("JWT_SECRET", "secret"),
		JWTExpire:         getEnv("JWT_EXPIRE", "24h"),
		MidtransServerKey: getEnv("MIDTRANS_SERVER_KEY", ""),
		MidtransClientKey: getEnv("MIDTRANS_CLIENT_KEY", ""),
	}
}

func (c *Config) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		c.DBUser, c.DBPass, c.DBHost, c.DBPort, c.DBName)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}