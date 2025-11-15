package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type AppConfig struct {
	RedisHost     string
	RedisPort     string
	RedisPassword string
}

func SetUpEnv() (*AppConfig, error) {
	if os.Getenv("ENV") != "docker" {
		if err := godotenv.Load(".env"); err != nil {
			log.Println(".env file not found")
			return nil, err
		}
	}

	config := &AppConfig{
		RedisHost:     os.Getenv("REDIS_HOST"),
		RedisPort:     os.Getenv("REDIS_PORT"),
		RedisPassword: os.Getenv("REDIS_PASSWORD"),
	}

	return config, nil
}
