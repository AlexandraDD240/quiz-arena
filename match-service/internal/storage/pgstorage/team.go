package pgstorage

import (
	"context"

	"quiz-arena/match-service/internal/models"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/pkg/errors"
)

func (s *PGStorage) CreateTeam(ctx context.Context, t *models.Team, ev *models.OutboxEvent) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return errors.Wrap(err, "не удалось начать транзакцию")
	}
	defer tx.Rollback(ctx)
	q := squirrel.Insert(teamsTable).
		Columns("id", "quiz_id", "name", "total_score").
		Values(t.ID, t.QuizID, t.Name, t.TotalScore).
		PlaceholderFormat(squirrel.Dollar)
	sqlText, args, err := q.ToSql()
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, sqlText, args...)
	if err != nil {
		return errors.Wrap(err, "ошибка сохранения команды")
	}
	if ev != nil {
		if err := s.insertOutboxTx(ctx, tx, ev); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *PGStorage) GetTeamsByQuizID(ctx context.Context, quizId string) ([]*models.Team, error) {
	q := squirrel.Select("id", "quiz_id", "name", "total_score").
		From(teamsTable).
		Where(squirrel.Eq{"quiz_id": quizId}).
		OrderBy("total_score DESC", "created_at ASC").
		PlaceholderFormat(squirrel.Dollar)
	sqlText, args, err := q.ToSql()
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Query(ctx, sqlText, args...)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка получения команд")
	}
	defer rows.Close()
	var list []*models.Team
	for rows.Next() {
		var t models.Team
		err = rows.Scan(&t.ID, &t.QuizID, &t.Name, &t.TotalScore)
		if err != nil {
			return nil, err
		}
		list = append(list, &t)
	}
	return list, nil
}

func (s *PGStorage) GetTeamByID(ctx context.Context, teamId string) (*models.Team, error) {
	q := squirrel.Select("id", "quiz_id", "name", "total_score").
		From(teamsTable).
		Where(squirrel.Eq{"id": teamId}).
		PlaceholderFormat(squirrel.Dollar)
	sqlText, args, err := q.ToSql()
	if err != nil {
		return nil, err
	}
	var t models.Team
	err = s.db.QueryRow(ctx, sqlText, args...).Scan(
		&t.ID, &t.QuizID, &t.Name, &t.TotalScore)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &t, nil
}

func (s *PGStorage) CheckTeamNameExists(ctx context.Context, quizId string, name string) (bool, error) {
	var cnt int
	err := s.db.QueryRow(ctx, "SELECT COUNT(*) FROM teams WHERE quiz_id = $1 AND LOWER(name) = LOWER($2)", quizId, name).Scan(&cnt)
	if err != nil {
		return false, err
	}
	return cnt > 0, nil
}