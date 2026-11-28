package pgstorage

import (
	"context"

	"quiz-arena/match-service/internal/models"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pkg/errors"
)

const (
	teamsTable       = "teams"
	submissionsTable = "submissions"
	outboxTable      = "outbox_events"
	processedTable   = "processed_events"
)

type PGStorage struct {
	db *pgxpool.Pool
}

func NewPGStorage(connStr string) (*PGStorage, error) {
	cfg, err := pgxpool.ParseConfig(connStr)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка парсинга строки подключения")
	}
	db, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка подключения к postgres")
	}
	if err := db.Ping(context.Background()); err != nil {
		return nil, errors.Wrap(err, "match-db не отвечает")
	}
	s := &PGStorage{db: db}
	if err := s.initTables(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *PGStorage) initTables() error {
	sqlText := `
	CREATE TABLE IF NOT EXISTS teams (
		id VARCHAR(64) PRIMARY KEY,
		quiz_id VARCHAR(64) NOT NULL,
		name VARCHAR(255) NOT NULL,
		total_score INT NOT NULL DEFAULT 0,
		created_at TIMESTAMP DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS submissions (
		id VARCHAR(64) PRIMARY KEY,
		quiz_id VARCHAR(64) NOT NULL,
		team_id VARCHAR(64) NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
		round_id VARCHAR(64) NOT NULL,
		question_id VARCHAR(64) NOT NULL,
		answer TEXT NOT NULL,
		is_correct BOOLEAN NOT NULL DEFAULT FALSE,
		points INT NOT NULL DEFAULT 0,
		created_at TIMESTAMP DEFAULT NOW()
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
		return errors.Wrap(err, "ошибка создания таблиц match_db")
	}
	return nil
}

func (s *PGStorage) insertOutboxTx(ctx context.Context, tx pgx.Tx, ev *models.OutboxEvent) error {
	q := squirrel.Insert(outboxTable).
		Columns("id", "event_type", "payload", "status").
		Values(ev.ID, ev.EventType, ev.Payload, "new").
		PlaceholderFormat(squirrel.Dollar)
	sqlText, args, err := q.ToSql()
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, sqlText, args...)
	if err != nil {
		return errors.Wrap(err, "ошибка записи в outbox_events")
	}
	return nil
}