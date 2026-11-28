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

func (s *MatchService) RegisterTeam(ctx context.Context, quizId string, name string) (*models.Team, error) {
	if strings.TrimSpace(quizId) == "" {
		return nil, errors.New("не указан id квиза")
	}
	cleanName := strings.TrimSpace(name)
	if cleanName == "" {
		return nil, errors.New("название команды не может быть пустым")
	}
	ok, st, err := s.quizClient.CheckQuizExists(ctx, quizId)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errors.New("квиз не найден")
	}
	if st == "finished" {
		return nil, errors.New("квиз уже завершен, регистрация закрыта")
	}
	dup, err := s.storage.CheckTeamNameExists(ctx, quizId, cleanName)
	if err != nil {
		return nil, err
	}
	if dup {
		return nil, errors.New("команда с таким названием уже зарегистрирована")
	}
	t := &models.Team{
		ID:         uuid.NewString(),
		QuizID:     quizId,
		Name:       cleanName,
		TotalScore: 0}
	evId := uuid.NewString()
	raw, err := json.Marshal(map[string]interface{}{
		"event_id":   evId,
		"event_type": "team_registered",
		"quiz_id":    quizId,
		"team_id":    t.ID,
		"team_name":  t.Name})
	if err != nil {
		return nil, err
	}
	ev := &models.OutboxEvent{
		ID:        evId,
		EventType: "team_registered",
		Payload:   string(raw),
		Status:    "new"}
	err = s.storage.CreateTeam(ctx, t, ev)
	if err != nil {
		return nil, err
	}
	if s.cache != nil {
		if err := s.cache.InitTeamScore(ctx, quizId, t.ID, t.Name); err != nil {
			log.Printf("не удалось добавить команду в redis: %v", err)
		}
	}
	return t, nil
}

func (s *MatchService) GetTeams(ctx context.Context, quizId string) ([]*models.Team, error) {
	if strings.TrimSpace(quizId) == "" {
		return nil, errors.New("пустой id квиза")
	}
	return s.storage.GetTeamsByQuizID(ctx, quizId)
}