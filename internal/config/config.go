package config

import (
	"fmt"
	"os"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type ServerConfig struct {
	Port string `env:"ASSET_SERVER_PORT" envDefault:"8083"`
}

type Logger struct {
	Level int `env:"LOG_LEVEL" envDefault:"0"`
}

type S3Config struct {
	Endpoint        string        `env:"S3_ENDPOINT"`
	PublicEndpoint  string        `env:"S3_PUBLIC_ENDPOINT"`
	Region          string        `env:"S3_REGION"           envDefault:"us-east-1"`
	Bucket          string        `env:"S3_BUCKET"           envDefault:"mapps-assets"`
	AccessKeyID     string        `env:"S3_ACCESS_KEY_ID"`
	SecretAccessKey string        `env:"S3_SECRET_ACCESS_KEY"`
	PresignTTL      time.Duration `env:"S3_PRESIGN_TTL"      envDefault:"15m"`
}

type Config struct {
	Server ServerConfig
	Logger Logger
	S3     S3Config
}

func LoadAndGetConfig() (*Config, error) {
	err := godotenv.Load(os.Getenv("ENV_FILE"))
	if err != nil {
		fmt.Printf(
			"Error loading env file: %v \n"+
				"Trying to read environment variables\n", err,
		)
	}

	config := &Config{}

	err = env.Parse(config)
	if err != nil {
		fmt.Println("Failed to parse env variables")
		return nil, err
	}

	return config, nil
}
