package pgstorage

import (
	"context"

	"quiz-arena/match-service/internal/models"

	"github.com/Masterminds/squirrel"
	"github.com/pkg/errors"
)

func (s *PGStorage) HasSubmission(ctx context.Context, teamId string, qId string) (bool, error) {
	var cnt int
	err := s.db.QueryRow(ctx, "SELECT COUNT(*) FROM submissions WHERE team_id = $1 AND question_id = $2", teamId, qId).Scan(&cnt)
	if err != nil {
		return false, err
	}
	return cnt > 0, nil
}

func (s *PGStorage) SaveSubmission(ctx context.Context, sub *models.Submission, ev *models.OutboxEvent) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return errors.Wrap(err, "не удалось открыть транзакцию")
	}
	defer tx.Rollback(ctx)
	q := squirrel.Insert(submissionsTable).
		Columns("id", "quiz_id", "team_id", "round_id", "question_id", "answer", "is_correct", "points").
		Values(sub.ID, sub.QuizID, sub.TeamID, sub.RoundID, sub.QuestionID, sub.Answer, sub.IsCorrect, sub.Points).
		PlaceholderFormat(squirrel.Dollar)
	sqlText, args, err := q.ToSql()
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, sqlText, args...)
	if err != nil {
		return errors.Wrap(err, "ошибка сохранения ответа")
	}
	if sub.Points > 0 {
		_, err = tx.Exec(ctx, "UPDATE teams SET total_score = total_score + $1 WHERE id = $2", sub.Points, sub.TeamID)
		if err != nil {
			return errors.Wrap(err, "ошибка обновления баллов команды")
		}
	}
	if ev != nil {
		if err := s.insertOutboxTx(ctx, tx, ev); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *PGStorage) GetLeaderboardFromDB(ctx context.Context, quizId string) ([]*models.LeaderItem, error) {
	rows, err := s.db.Query(ctx, "SELECT id, name, total_score FROM teams WHERE quiz_id = $1 ORDER BY total_score DESC, name ASC", quizId)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка получения лидерборда из бд")
	}
	defer rows.Close()
	var list []*models.LeaderItem
	var place int32 = 1
	for rows.Next() {
		var item models.LeaderItem
		err = rows.Scan(&item.TeamID, &item.TeamName, &item.Score)
		if err != nil {
			return nil, err
		}
		item.Place = place
		place++
		list = append(list, &item)
	}
	return list, nil
}