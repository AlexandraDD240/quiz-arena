package pgstorage

import (
	"context"

	"quiz-arena/match-service/internal/models"

	"github.com/pkg/errors"
)

func (s *PGStorage) GetNewOutboxEvents(ctx context.Context, limit int) ([]*models.OutboxEvent, error) {
	rows, err := s.db.Query(ctx, "SELECT id, event_type, payload, status FROM outbox_events WHERE status = 'new' ORDER BY created_at ASC LIMIT $1", limit)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка чтения outbox_events")
	}
	defer rows.Close()
	var list []*models.OutboxEvent
	for rows.Next() {
		var ev models.OutboxEvent
		if err := rows.Scan(&ev.ID, &ev.EventType, &ev.Payload, &ev.Status); err != nil {
			return nil, err
		}
		list = append(list, &ev)
	}
	return list, nil
}

func (s *PGStorage) MarkOutboxSent(ctx context.Context, id string) error {
	_, err := s.db.Exec(ctx, "UPDATE outbox_events SET status = 'sent' WHERE id = $1", id)
	return err
}

func (s *PGStorage) MarkEventProcessed(ctx context.Context, evId string) (bool, error) {
	tag, err := s.db.Exec(ctx, "INSERT INTO processed_events (event_id) VALUES ($1) ON CONFLICT DO NOTHING", evId)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}