package pgstorage

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pkg/errors"
)

type PGstorage struct {
	db *pgxpool.Pool
}

func NewPGStorage(connString string) (*PGstorage, error) {

	config, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка парсинга конфига")
	}

	db, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка подключения")
	}
	storage := &PGstorage{
		db: db,
	}
	err = storage.initTables()
	if err != nil {
		return nil, err
	}

	return storage, nil
}

func (s *PGstorage) initTables() error {
	postsSQL := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
			%s BIGSERIAL PRIMARY KEY,
			%s BIGINT NOT NULL,
			%s TEXT NOT NULL,
			%s TEXT NOT NULL,
			%s TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		postsTableName,
		postIDColumnName,
		postAuthorIDColumnName,
		postTitleСolumnName,
		postContentСolumnName,
		postCreatedAtColumnName,
	)

	if _, err := s.db.Exec(context.Background(), postsSQL); err != nil {
		return errors.Wrap(err, "init posts table")
	}

	commentsSQL := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
			%s BIGSERIAL PRIMARY KEY,
			%s BIGINT NOT NULL,
			%s BIGINT NOT NULL,
			%s TEXT NOT NULL,
			%s TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		commentsTableName,
		commentIDColumnName,
		commentPostIDColumnName,
		commentAuthorIDColumnName,
		commentContentColumnName,
		commentCreatedAtColumnName,
	)

	if _, err := s.db.Exec(context.Background(), commentsSQL); err != nil {
		return errors.Wrap(err, "init comments table")
	}

	return nil
}
