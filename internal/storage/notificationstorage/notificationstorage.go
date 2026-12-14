package notificationstorage

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pkg/errors"
)

type NotificationStorage struct {
	db *pgxpool.Pool
}

func NewNotificationStorage(connString string) (*NotificationStorage, error) {
	config, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка парсинга конфига")
	}

	db, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка подключения")
	}

	storage := &NotificationStorage{db: db}
	if err := storage.initTables(); err != nil {
		return nil, err
	}
	return storage, nil
}

func (s *NotificationStorage) initTables() error {
	sql := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS notifications (
			id BIGSERIAL PRIMARY KEY,
			user_id BIGINT NOT NULL,
			post_id BIGINT NOT NULL,
			comment_id BIGINT NOT NULL UNIQUE,
			message TEXT NOT NULL,
			is_read BOOLEAN DEFAULT FALSE,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`)
	if _, err := s.db.Exec(context.Background(), sql); err != nil {
		return errors.Wrap(err, "init notifications table")
	}
	return nil
}

func (s *NotificationStorage) CreateNotification(ctx context.Context, userID, postID, commentID uint64, message string) error {
	sql := `INSERT INTO notifications (user_id, post_id, comment_id, message) VALUES ($1, $2, $3, $4) ON CONFLICT (comment_id) DO NOTHING`
	_, err := s.db.Exec(ctx, sql, userID, postID, commentID, message)
	if err != nil {
		return errors.Wrap(err, "create notification")
	}
	return nil
}
