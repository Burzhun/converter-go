package config

import (
	"log"
	"os"
)

type Config struct {
	Port                 string
	S3AccessKey          string
	S3SecretKey          string
	S3Region             string
	S3BucketName         string
	S3Endpoint           string
	PdfaValidatorBaseURL string
}

func Load() *Config {
	return &Config{
		Port:                 getEnv("PORT", "3001"),
		S3AccessKey:          mustEnv("S3_ACCESS_KEY"),
		S3SecretKey:          mustEnv("S3_SECRET_ACCESS_KEY"),
		S3Region:             mustEnv("S3_REGION"),
		S3BucketName:         mustEnv("S3_BUCKET_NAME"),
		S3Endpoint:           getEnv("S3_ENDPOINT", "https://storage.yandexcloud.net/"),
		PdfaValidatorBaseURL: mustEnv("PDFA_VALIDATOR_SERVICE_BASE_URL"),
	}
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("required environment variable %s is not set", key)
	}
	return v
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
