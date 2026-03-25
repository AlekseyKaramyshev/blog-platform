package config

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	SSLMode    string

	ServerPort string
	jwtSecret  string
	JWTExpiry  time.Duration

	SchedulerInterval time.Duration
	WorkerCount       int
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	jwtExpiry, _ := strconv.Atoi(getEnv("JWT_EXPIRY_HOURS", "24"))
	schedulerInterval, _ := strconv.Atoi(getEnv("SCHEDULER_INTERVAL_SECONDS", "10"))
	workerCount, _ := strconv.Atoi(getEnv("WORKER_COUNT", "5"))

	return &Config{
		DBHost:            getEnv("DB_HOST", "localhost"),
		DBPort:            getEnv("DB_PORT", "5432"),
		DBUser:            getEnv("DB_USER", "postgres"),
		DBPassword:        getEnv("DB_PASSWORD", "postgres"),
		DBName:            getEnv("DB_NAME", "blog_platform"),
		SSLMode:           getEnv("SSL_MODE", "disable"),
		ServerPort:        getEnv("SERVER_PORT", "8080"),
		jwtSecret:         getEnv("JWT_SECRET", "your-secret-key"),
		JWTExpiry:         time.Duration(jwtExpiry) * time.Hour,
		SchedulerInterval: time.Duration(schedulerInterval) * time.Second,
		WorkerCount:       workerCount,
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func (c *Config) GetJWTSecret() string {
	return c.jwtSecret
}
