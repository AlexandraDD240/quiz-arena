package pgstorage

import (
	"context"

	"quiz-arena/quiz-service/internal/models"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/pkg/errors"
)

func (s *PGStorage) AddRound(ctx context.Context, round *models.Round) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return errors.Wrap(err, "не удалось открыть транзакцию")
	}
	defer tx.Rollback(ctx)

	q := squirrel.Insert(roundsTable).
		Columns("id", "quiz_id", "title", "round_num", "status").
		Values(round.ID, round.QuizID, round.Title, round.RoundNum, round.Status).
		PlaceholderFormat(squirrel.Dollar)

	sqlText, args, err := q.ToSql()
	if err != nil {
		return errors.Wrap(err, "generate insert round query")
	}

	_, err = tx.Exec(ctx, sqlText, args...)
	if err != nil {
		return errors.Wrap(err, "ошибка добавления раунда")
	}

	for _, question := range round.Questions {
		qq := squirrel.Insert(questionsTable).
			Columns("id", "round_id", "text", "correct_answer", "points").
			Values(question.ID, round.ID, question.Text, question.CorrectAnswer, question.Points).
			PlaceholderFormat(squirrel.Dollar)

		qSql, qArgs, err := qq.ToSql()
		if err != nil {
			return errors.Wrap(err, "generate insert question query")
		}

		_, err = tx.Exec(ctx, qSql, qArgs...)
		if err != nil {
			return errors.Wrap(err, "ошибка добавления вопроса")
		}
	}

	return tx.Commit(ctx)
}

func (s *PGStorage) GetRoundByID(ctx context.Context, roundID string) (*models.Round, error) {
	q := squirrel.Select("id", "quiz_id", "title", "round_num", "status").
		From(roundsTable).
		Where(squirrel.Eq{"id": roundID}).
		PlaceholderFormat(squirrel.Dollar)

	sqlText, args, err := q.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "generate select round query")
	}

	var r models.Round
	err = s.db.QueryRow(ctx, sqlText, args...).Scan(&r.ID, &r.QuizID, &r.Title, &r.RoundNum, &r.Status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, errors.Wrap(err, "ошибка поиска раунда")
	}

	return &r, nil
}

func (s *PGStorage) UpdateRoundStatus(ctx context.Context, roundID string, quizID string, status string, event *models.OutboxEvent) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return errors.Wrap(err, "не удалось начать транзакцию")
	}
	defer tx.Rollback(ctx)

	q := squirrel.Update(roundsTable).
		Set("status", status).
		Where(squirrel.Eq{"id": roundID}).
		PlaceholderFormat(squirrel.Dollar)

	sqlText, args, err := q.ToSql()
	if err != nil {
		return errors.Wrap(err, "generate update round status")
	}

	_, err = tx.Exec(ctx, sqlText, args...)
	if err != nil {
		return errors.Wrap(err, "ошибка обновления статуса раунда")
	}

	if status == "active" && quizID != "" {
		qQuiz := squirrel.Update(quizzesTable).
			Set("status", "active").
			Where(squirrel.Eq{"id": quizID}).
			PlaceholderFormat(squirrel.Dollar)

		quizSql, quizArgs, err := qQuiz.ToSql()
		if err != nil {
			return errors.Wrap(err, "generate update quiz active")
		}

		_, err = tx.Exec(ctx, quizSql, quizArgs...)
		if err != nil {
			return errors.Wrap(err, "ошибка активации квиза")
		}
	}

	if event != nil {
		err = s.insertOutboxTx(ctx, tx, event)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (s *PGStorage) GetQuestionForVerify(ctx context.Context, questionID string) (*models.QuestionCache, error) {
	sqlText := `
		SELECT q.id, q.round_id, r.quiz_id, q.correct_answer, q.points, r.status, qz.status
		FROM questions q
		JOIN rounds r ON r.id = q.round_id
		JOIN quizzes qz ON qz.id = r.quiz_id
		WHERE q.id = $1
	`

	var res models.QuestionCache
	err := s.db.QueryRow(ctx, sqlText, questionID).Scan(
		&res.QuestionID,
		&res.RoundID,
		&res.QuizID,
		&res.CorrectAnswer,
		&res.Points,
		&res.RoundStatus,
		&res.QuizStatus,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, errors.Wrap(err, "ошибка получения вопроса для проверки")
	}

	return &res, nil
}

func (s *PGStorage) getRoundsByQuizID(ctx context.Context, quizID string) ([]*models.Round, error) {
	q := squirrel.Select("id", "quiz_id", "title", "round_num", "status").
		From(roundsTable).
		Where(squirrel.Eq{"quiz_id": quizID}).
		OrderBy("round_num ASC").
		PlaceholderFormat(squirrel.Dollar)

	sqlText, args, err := q.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "generate select rounds query")
	}

	rows, err := s.db.Query(ctx, sqlText, args...)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка загрузки раундов")
	}
	defer rows.Close()

	var rounds []*models.Round
	for rows.Next() {
		var r models.Round
		if err := rows.Scan(&r.ID, &r.QuizID, &r.Title, &r.RoundNum, &r.Status); err != nil {
			return nil, errors.Wrap(err, "ошибка сканирования раунда")
		}
		rounds = append(rounds, &r)
	}

	for _, r := range rounds {
		questions, err := s.getQuestionsByRoundID(ctx, r.ID)
		if err != nil {
			return nil, err
		}
		r.Questions = questions
	}

	return rounds, nil
}

func (s *PGStorage) getQuestionsByRoundID(ctx context.Context, roundID string) ([]*models.Question, error) {
	q := squirrel.Select("id", "round_id", "text", "correct_answer", "points", "correct_rate").
		From(questionsTable).
		Where(squirrel.Eq{"round_id": roundID}).
		PlaceholderFormat(squirrel.Dollar)

	sqlText, args, err := q.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "generate select questions query")
	}

	rows, err := s.db.Query(ctx, sqlText, args...)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка загрузки вопросов")
	}
	defer rows.Close()

	var list []*models.Question
	for rows.Next() {
		var item models.Question
		err = rows.Scan(&item.ID, &item.RoundID, &item.Text, &item.CorrectAnswer, &item.Points, &item.CorrectRate)
		if err != nil {
			return nil, errors.Wrap(err, "ошибка сканирования вопроса")
		}
		list = append(list, &item)
	}

	return list, nil
}