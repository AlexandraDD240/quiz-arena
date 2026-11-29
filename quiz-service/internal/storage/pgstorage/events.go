package pgstorage

import (
	"context"

	"quiz-arena/quiz-service/internal/models"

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

func (s *PGStorage) HandleTeamRegistered(ctx context.Context, evId string, quizId string) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	tag, err := tx.Exec(ctx, "INSERT INTO processed_events (event_id) VALUES ($1) ON CONFLICT DO NOTHING", evId)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return nil
	}
	_, err = tx.Exec(ctx, "UPDATE quizzes SET teams_count = teams_count + 1 WHERE id = $1", quizId)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *PGStorage) HandleAnswerSubmitted(ctx context.Context, evId string, qId string, isCorrect bool) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	tag, err := tx.Exec(ctx, "INSERT INTO processed_events (event_id) VALUES ($1) ON CONFLICT DO NOTHING", evId)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return nil
	}
	addOk := 0
	if isCorrect {
		addOk = 1
	}
	_, err = tx.Exec(ctx, `
		UPDATE questions
		SET total_answers = total_answers + 1,
		    correct_answers = correct_answers + $1,
		    correct_rate = (correct_answers + $1)::double precision / (total_answers + 1)
		WHERE id = $2`, addOk, qId)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}