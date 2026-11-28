package matchService

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"strings"

	"quiz-arena/match-service/internal/models"

	"github.com/google/uuid"
)

func (s *MatchService) SubmitAnswer(ctx context.Context, quizId string, tId string, rId string, qId string, ans string) (*models.Submission, string, error) {
	if quizId == "" || tId == "" || rId == "" || qId == "" {
		return nil, "", errors.New("заполните quiz_id, team_id, round_id и question_id")
	}
	if strings.TrimSpace(ans) == "" {
		return nil, "", errors.New("ответ не может быть пустым")
	}
	t, err := s.storage.GetTeamByID(ctx, tId)
	if err != nil {
		return nil, "", err
	}
	if t == nil || t.QuizID != quizId {
		return nil, "", errors.New("команда не найдена в этом квизе")
	}
	already, err := s.storage.HasSubmission(ctx, tId, qId)
	if err != nil {
		return nil, "", err
	}
	if already {
		return nil, "", errors.New("команда уже отвечала на этот вопрос")
	}
	ok, pts, msg, err := s.quizClient.VerifyAnswer(ctx, quizId, rId, qId, ans)
	if err != nil {
		return nil, "", err
	}
	if !ok && msg != "неверный ответ" {
		return nil, "", errors.New(msg)
	}
	sub := &models.Submission{
		ID:         uuid.NewString(),
		QuizID:     quizId,
		TeamID:     tId,
		RoundID:    rId,
		QuestionID: qId,
		Answer:     strings.TrimSpace(ans),
		IsCorrect:  ok,
		Points:     pts}
	evId := uuid.NewString()
	raw, err := json.Marshal(map[string]interface{}{
		"event_id":    evId,
		"event_type":  "answer_submitted",
		"quiz_id":     quizId,
		"team_id":     tId,
		"round_id":    rId,
		"question_id": qId,
		"is_correct":  ok,
		"points":      pts})
	if err != nil {
		return nil, "", err
	}
	ev := &models.OutboxEvent{
		ID:        evId,
		EventType: "answer_submitted",
		Payload:   string(raw),
		Status:    "new"}
	err = s.storage.SaveSubmission(ctx, sub, ev)
	if err != nil {
		return nil, "", err
	}
	if pts > 0 && s.cache != nil {
		if err := s.cache.AddScore(ctx, quizId, tId, pts); err != nil {
			log.Printf("ошибка обновления баллов в redis: %v", err)
		}
	}
	return sub, msg, nil
}

func (s *MatchService) GetLeaderboard(ctx context.Context, quizId string) ([]*models.LeaderItem, error) {
	if strings.TrimSpace(quizId) == "" {
		return nil, errors.New("не указан id квиза")
	}
	if s.cache != nil {
		lb, err := s.cache.GetLeaderboard(ctx, quizId)
		if err != nil {
			log.Printf("ошибка чтения лидерборда из redis: %v", err)
		} else if len(lb) > 0 {
			return lb, nil
		}
	}
	lb, err := s.storage.GetLeaderboardFromDB(ctx, quizId)
	if err != nil {
		return nil, err
	}
	if s.cache != nil && len(lb) > 0 {
		_ = s.cache.SaveLeaderboard(ctx, quizId, lb)
	}
	return lb, nil
}