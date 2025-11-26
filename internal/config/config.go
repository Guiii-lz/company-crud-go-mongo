package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort  string
	MongoURI string
	MongoDB  string
	LogLevel string
}

func MustLoad() *Config {
	_ = godotenv.Load()
	c := &Config{
		AppPort:  getEnv("APP_PORT", "8080"),
		MongoURI: getEnv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDB:  getEnv("MONGO_DB", "companydb"),
		LogLevel: getEnv("LOG_LEVEL", "info"),
	}
	if c.AppPort == "" {
		log.Fatal("APP_PORT required")
	}
	return c
}

func getEnv(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
