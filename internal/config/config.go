package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	Port       string
	Host       string
}

var AppConfig *Config

func LoadConfig() error {
	// Load .env file
	err := godotenv.Load()
	if err != nil {
		// Don't fail if .env is not found in production
		fmt.Println("Warning: .env file not found")
	}

	AppConfig = &Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBUser:     getEnv("DB_USER", "root"),
		DBPassword: getEnv("DB_PASSWORD", ""),
		DBName:     getEnv("DB_NAME", "eventplanner"),
		Port:       getEnv("PORT", "8080"),
		Host:       getEnv("HOST", "localhost"),
	}

	return nil
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

