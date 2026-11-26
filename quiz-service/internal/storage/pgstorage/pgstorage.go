package pgstorage

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pkg/errors"
)

type PGStorage struct {
	db *pgxpool.Pool
}

func NewPGStorage(connStr string) (*PGStorage, error) {
	poolCfg, err := pgxpool.ParseConfig(connStr)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка парсинга строки подключения")
	}

	db, err := pgxpool.NewWithConfig(context.Background(), poolCfg)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка подключения к postgres")
	}

	if err := db.Ping(context.Background()); err != nil {
		return nil, errors.Wrap(err, "база данных не отвечает на ping")
	}

	storage := &PGStorage{
		db: db,
	}

	err = storage.initTables()
	if err != nil {
		return nil, err
	}

	return storage, nil
}

func (s *PGStorage) initTables() error {
	sqlText := `
	CREATE TABLE IF NOT EXISTS quizzes (
		id VARCHAR(64) PRIMARY KEY,
		title VARCHAR(255) NOT NULL,
		quiz_date VARCHAR(50) NOT NULL,
		status VARCHAR(30) NOT NULL DEFAULT 'draft',
		teams_count INT NOT NULL DEFAULT 0,
		created_at TIMESTAMP DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS rounds (
		id VARCHAR(64) PRIMARY KEY,
		quiz_id VARCHAR(64) NOT NULL REFERENCES quizzes(id) ON DELETE CASCADE,
		title VARCHAR(255) NOT NULL,
		round_num INT NOT NULL,
		status VARCHAR(30) NOT NULL DEFAULT 'pending'
	);

	CREATE TABLE IF NOT EXISTS questions (
		id VARCHAR(64) PRIMARY KEY,
		round_id VARCHAR(64) NOT NULL REFERENCES rounds(id) ON DELETE CASCADE,
		text TEXT NOT NULL,
		correct_answer VARCHAR(255) NOT NULL,
		points INT NOT NULL DEFAULT 1,
		total_answers INT NOT NULL DEFAULT 0,
		correct_answers INT NOT NULL DEFAULT 0,
		correct_rate DOUBLE PRECISION NOT NULL DEFAULT 0
	);

	CREATE TABLE IF NOT EXISTS outbox_events (
		id VARCHAR(64) PRIMARY KEY,
		event_type VARCHAR(100) NOT NULL,
		payload TEXT NOT NULL,
		status VARCHAR(30) NOT NULL DEFAULT 'new',
		created_at TIMESTAMP DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS processed_events (
		event_id VARCHAR(64) PRIMARY KEY,
		processed_at TIMESTAMP DEFAULT NOW()
	);`

	_, err := s.db.Exec(context.Background(), sqlText)
	if err != nil {
		return errors.Wrap(err, "ошибка создания таблиц")
	}
	return nil
}