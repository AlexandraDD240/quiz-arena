package pgstorage

import (
	"context"

	"quiz-arena/quiz-service/internal/models"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/pkg/errors"
)

func (s *PGStorage) CreateQuiz(ctx context.Context, quiz *models.Quiz) error {
	q := squirrel.Insert(quizzesTable).
		Columns("id", "title", "quiz_date", "status", "teams_count").
		Values(quiz.ID, quiz.Title, quiz.QuizDate, quiz.Status, quiz.TeamsCount).
		PlaceholderFormat(squirrel.Dollar)

	sqlText, args, err := q.ToSql()
	if err != nil {
		return errors.Wrap(err, "generate insert quiz query")
	}

	_, err = s.db.Exec(ctx, sqlText, args...)
	if err != nil {
		return errors.Wrap(err, "ошибка сохранения квиза")
	}
	return nil
}

func (s *PGStorage) GetQuizzes(ctx context.Context) ([]*models.Quiz, error) {
	q := squirrel.Select("id", "title", "quiz_date", "status", "teams_count").
		From(quizzesTable).
		OrderBy("created_at DESC").
		PlaceholderFormat(squirrel.Dollar)

	sqlText, args, err := q.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "generate select quizzes query")
	}

	rows, err := s.db.Query(ctx, sqlText, args...)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка получения списка квизов")
	}
	defer rows.Close()

	var list []*models.Quiz
	for rows.Next() {
		var item models.Quiz
		err = rows.Scan(&item.ID, &item.Title, &item.QuizDate, &item.Status, &item.TeamsCount)
		if err != nil {
			return nil, errors.Wrap(err, "ошибка сканирования квиза")
		}
		list = append(list, &item)
	}

	return list, nil
}

func (s *PGStorage) GetQuizByID(ctx context.Context, quizID string) (*models.Quiz, error) {
	q := squirrel.Select("id", "title", "quiz_date", "status", "teams_count").
		From(quizzesTable).
		Where(squirrel.Eq{"id": quizID}).
		PlaceholderFormat(squirrel.Dollar)

	sqlText, args, err := q.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "generate select quiz query")
	}

	var quiz models.Quiz
	err = s.db.QueryRow(ctx, sqlText, args...).Scan(
		&quiz.ID, &quiz.Title, &quiz.QuizDate, &quiz.Status, &quiz.TeamsCount,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, errors.Wrap(err, "ошибка поиска квиза")
	}

	rounds, err := s.getRoundsByQuizID(ctx, quiz.ID)
	if err != nil {
		return nil, err
	}
	quiz.Rounds = rounds

	return &quiz, nil
}

func (s *PGStorage) FinishQuiz(ctx context.Context, quizID string, event *models.OutboxEvent) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return errors.Wrap(err, "не удалось начать транзакцию")
	}
	defer tx.Rollback(ctx)

	q := squirrel.Update(quizzesTable).
		Set("status", "finished").
		Where(squirrel.Eq{"id": quizID}).
		PlaceholderFormat(squirrel.Dollar)

	sqlText, args, err := q.ToSql()
	if err != nil {
		return errors.Wrap(err, "generate finish quiz query")
	}

	_, err = tx.Exec(ctx, sqlText, args...)
	if err != nil {
		return errors.Wrap(err, "ошибка обновления статуса квиза")
	}

	// если передали событие для outbox, пишем его в этой же транзакции
	if event != nil {
		err = s.insertOutboxTx(ctx, tx, event)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (s *PGStorage) insertOutboxTx(ctx context.Context, tx pgx.Tx, event *models.OutboxEvent) error {
	q := squirrel.Insert(outboxEventsTable).
		Columns("id", "event_type", "payload", "status").
		Values(event.ID, event.EventType, event.Payload, "new").
		PlaceholderFormat(squirrel.Dollar)

	sqlText, args, err := q.ToSql()
	if err != nil {
		return errors.Wrap(err, "generate outbox insert query")
	}

	_, err = tx.Exec(ctx, sqlText, args...)
	if err != nil {
		return errors.Wrap(err, "ошибка записи в outbox_events")
	}
	return nil
}