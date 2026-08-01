package config

import "os"

type Config struct {
	PostgresURL string
	RedisURL    string
	KafkaBroker string
}

func LoadConfig() *Config {
	return &Config{
		// In production, we read from os.Getenv(), but we hardcode local Docker defaults here
		PostgresURL: getEnv("DATABASE_URL", "postgres://lumi_user:lumi_password@localhost:5432/lumi_db?sslmode=disable"),
		RedisURL:    getEnv("REDIS_URL", "localhost:6379"),
		KafkaBroker: getEnv("KAFKA_BROKER", "localhost:9092"),
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
