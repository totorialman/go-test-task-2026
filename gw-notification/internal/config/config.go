package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	MongoURI        string
	MongoDB         string
	MongoCollection string

	KafkaBrokers  string
	KafkaTopic    string
	KafkaGroupID  string

	AppName   string
	LogLevel  string
}

func NewConfig() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		if _, ok := err.(*os.PathError); !ok {
			return nil, fmt.Errorf("load .env file: %w", err)
		}
	}

	cfg := &Config{
		MongoURI:        getEnv("MONGO_URI", DefaultMongoURI),
		MongoDB:         getEnv("MONGO_DB", DefaultMongoDB),
		MongoCollection: getEnv("MONGO_COLLECTION", DefaultMongoCollection),
		KafkaBrokers:    getEnv("KAFKA_BROKERS", DefaultKafkaBrokers),
		KafkaTopic:      getEnv("KAFKA_TOPIC", DefaultKafkaTopic),
		KafkaGroupID:    getEnv("KAFKA_GROUP_ID", DefaultKafkaGroupID),
		AppName:         getEnv("APP_NAME", DefaultAppName),
		LogLevel:        getEnv("LOG_LEVEL", DefaultLogLevel),
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) validate() error {
	if c.MongoURI == "" {
		return fmt.Errorf("MONGO_URI is required")
	}
	if c.KafkaBrokers == "" {
		return fmt.Errorf("KAFKA_BROKERS is required")
	}
	if c.KafkaTopic == "" {
		return fmt.Errorf("KAFKA_TOPIC is required")
	}
	return nil
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}