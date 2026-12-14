package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoadConfigSuccess(t *testing.T) {
	content := `
database:
  host: "localhost"
  port: 5433
  username: "admin"
  password: "pass"
  name: "notes"
  ssl_mode: "disable"
kafka:
  host: "localhost"
  port: 9092
  comment_created_topic_name: "comment.created"
  comment_created_partition_key: "post_id"
PostServiceSettings:
  minTitleLen: 1
  maxTitleLen: 100
  minCommentLen: 1
  maxCommentLen: 2000
NotificationServiceSettings:
  httpAddr: "localhost:8082"
  maxMessageLen: 500
`
	tmpFile, err := os.CreateTemp("", "config-*.yaml")
	assert.NoError(t, err)
	defer os.Remove(tmpFile.Name())

	_, err = tmpFile.WriteString(content)
	assert.NoError(t, err)
	tmpFile.Close()

	cfg, err := LoadConfig(tmpFile.Name())
	assert.NoError(t, err)
	assert.Equal(t, "localhost", cfg.Database.Host)
	assert.Equal(t, 5433, cfg.Database.Port)
	assert.Equal(t, "comment.created", cfg.Kafka.CommentCreatedTopicName)
	assert.Equal(t, 1, cfg.PostServiceSettings.MinTitleLen)
	assert.Equal(t, 100, cfg.PostServiceSettings.MaxTitleLen)
}

func TestLoadConfigNotFound(t *testing.T) {
	_, err := LoadConfig("/nonexistent/config.yaml")
	assert.Error(t, err)
}
