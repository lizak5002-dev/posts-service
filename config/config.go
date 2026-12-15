package config

import (
	"fmt"
	"os"

	"go.yaml.in/yaml/v4"
)

type Config struct {
	Database                    DatabaseConfig              `yaml:"database"`
	Kafka                       KafkaConfig                 `yaml:"kafka"`
	PostServiceSettings         PostServiceSettings         `yaml:"PostServiceSettings"`
	NotificationServiceSettings NotificationServiceSettings `yaml:"NotificationServiceSettings"`
	Redis                       RedisConfig                 `yaml:"redis"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	DBName   string `yaml:"name"`
	SSLMode  string `yaml:"ssl_mode"`
}

type KafkaConfig struct {
	Host                       string `yaml:"host"`
	Port                       int    `yaml:"port"`
	CommentCreatedTopicName    string `yaml:"comment_created_topic_name"`
	CommentCreatedPartitionKey string `yaml:"comment_created_partition_key"`
}

type RedisConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

type PostServiceSettings struct {
	MinTitleLen   int `yaml:"minTitleLen"`
	MaxTitleLen   int `yaml:"maxTitleLen"`
	MinCommentLen int `yaml:"minCommentLen"`
	MaxCommentLen int `yaml:"maxCommentLen"`
}

type NotificationServiceSettings struct {
	HttpAddr      string `yaml:"httpAddr"`
	MaxMessageLen int    `yaml:"maxMessageLen"`
}

func LoadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal YAML: %w", err)
	}

	return &config, nil
}
