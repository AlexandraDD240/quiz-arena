package quizService

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"quiz-arena/quiz-service/internal/models"

	"github.com/google/uuid"
)

func (s *QuizService) CreateQuiz(ctx context.Context, title string, date string) (*models.Quiz, error) {
	if strings.TrimSpace(title) == "" {
		return nil, errors.New("название квиза не может быть пустым")
	}
	if strings.TrimSpace(date) == "" {
		return nil, errors.New("укажите дату проведения квиза")
	}

	q := &models.Quiz{
		ID:         uuid.NewString(),
		Title:      strings.TrimSpace(title),
		QuizDate:   strings.TrimSpace(date),
		Status:     "draft",
		TeamsCount: 0,
	}

	err := s.storage.CreateQuiz(ctx, q)
	if err != nil {
		return nil, err
	}

	return q, nil
}

func (s *QuizService) GetQuizzes(ctx context.Context) ([]*models.Quiz, error) {
	return s.storage.GetQuizzes(ctx)
}

func (s *QuizService) GetQuizByID(ctx context.Context, id string) (*models.Quiz, error) {
	if id == "" {
		return nil, errors.New("пустой id квиза")
	}

	q, err := s.storage.GetQuizByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if q == nil {
		return nil, errors.New("квиз не найден")
	}

	return q, nil
}

func (s *QuizService) FinishQuiz(ctx context.Context, id string) (string, string, error) {
	if id == "" {
		return "", "", errors.New("не передан id квиза")
	}

	q, err := s.storage.GetQuizByID(ctx, id)
	if err != nil {
		return "", "", err
	}
	if q == nil {
		return "", "", errors.New("квиз не найден")
	}

	evId := uuid.NewString()
	data := map[string]interface{}{
		"event_id":   evId,
		"event_type": "quiz_finished",
		"quiz_id":    q.ID,
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return "", "", err
	}

	ev := &models.OutboxEvent{
		ID:        evId,
		EventType: "quiz_finished",
		Payload:   string(raw),
		Status:    "new",
	}

	err = s.storage.FinishQuiz(ctx, q.ID, ev)
	if err != nil {
		return "", "", err
	}

	return q.ID, "finished", nil
}

func (s *QuizService) CheckQuizExists(ctx context.Context, quizId string) (bool, string, error) {
	if quizId == "" {
		return false, "", nil
	}

	q, err := s.storage.GetQuizByID(ctx, quizId)
	if err != nil {
		return false, "", err
	}
	if q == nil {
		return false, "", nil
	}

	return true, q.Status, nil
}