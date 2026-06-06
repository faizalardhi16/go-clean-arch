package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseType string
	DBHost       string
	DBPort       string
	DBUser       string
	DBPassword   string
	DBName       string
	MongoURI     string
	MongoDBName  string
	AppHost      string
	AppPort      string
}

func Load() *Config {
	godotenv.Load()

	return &Config{
		DatabaseType: getEnv("DATABASE_TYPE", "mysql"),
		DBHost:       getEnv("DB_HOST", "localhost"),
		DBPort:       getEnv("DB_PORT", "3306"),
		DBUser:       getEnv("DB_USER", "root"),
		DBPassword:   getEnv("DB_PASSWORD", "root"),
		DBName:       getEnv("DB_NAME", "app_db"),
		MongoURI:     getEnv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDBName:  getEnv("MONGO_DB_NAME", "app_db"),
		AppHost:      getEnv("APP_HOST", "0.0.0.0"),
		AppPort:      getEnv("APP_PORT", "8080"),
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
