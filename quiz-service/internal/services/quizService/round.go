package quizService

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"

	"quiz-arena/quiz-service/internal/models"

	"github.com/google/uuid"
)

func (s *QuizService) AddRound(ctx context.Context, quizId string, title string, num int32, qs []*models.Question) (string, error) {
	if quizId == "" {
		return "", errors.New("не указан id квиза")
	}
	if strings.TrimSpace(title) == "" {
		return "", errors.New("пустое название раунда")
	}
	if num <= 0 {
		return "", errors.New("номер раунда должен быть больше 0")
	}
	if len(qs) == 0 {
		return "", errors.New("нужно добавить хотя бы один вопрос")
	}

	q, err := s.storage.GetQuizByID(ctx, quizId)
	if err != nil {
		return "", err
	}
	if q == nil {
		return "", errors.New("квиз не найден")
	}
	if q.Status == "finished" {
		return "", errors.New("нельзя добавить раунд в завершенный квиз")
	}

	roundId := uuid.NewString()
	var list []*models.Question
	for _, item := range qs {
		if strings.TrimSpace(item.Text) == "" || strings.TrimSpace(item.CorrectAnswer) == "" {
			return "", errors.New("текст вопроса и правильный ответ не могут быть пустыми")
		}
		pts := item.Points
		if pts <= 0 {
			pts = 1
		}
		list = append(list, &models.Question{
			ID:            uuid.NewString(),
			RoundID:       roundId,
			Text:          strings.TrimSpace(item.Text),
			CorrectAnswer: strings.TrimSpace(item.CorrectAnswer),
			Points:        pts,
		})
	}

	r := &models.Round{
		ID:        roundId,
		QuizID:    quizId,
		Title:     strings.TrimSpace(title),
		RoundNum:  num,
		Status:    "pending",
		Questions: list,
	}

	err = s.storage.AddRound(ctx, r)
	if err != nil {
		return "", err
	}

	return roundId, nil
}

func (s *QuizService) UpdateRoundStatus(ctx context.Context, roundId string, st string) (string, string, error) {
	if roundId == "" {
		return "", "", errors.New("пустой id раунда")
	}
	if st != "pending" && st != "active" && st != "finished" {
		return "", "", fmt.Errorf("неизвестный статус раунда: %s", st)
	}

	r, err := s.storage.GetRoundByID(ctx, roundId)
	if err != nil {
		return "", "", err
	}
	if r == nil {
		return "", "", errors.New("раунд не найден")
	}

	var ev *models.OutboxEvent
	if st == "active" || st == "finished" {
		evType := "round_started"
		if st == "finished" {
			evType = "round_finished"
		}
		evId := uuid.NewString()
		body := map[string]interface{}{
			"event_id":   evId,
			"event_type": evType,
			"quiz_id":    r.QuizID,
			"round_id":   r.ID,
			"round_num":  r.RoundNum,
		}
		raw, err := json.Marshal(body)
		if err != nil {
			return "", "", err
		}
		ev = &models.OutboxEvent{
			ID:        evId,
			EventType: evType,
			Payload:   string(raw),
			Status:    "new",
		}
	}

	err = s.storage.UpdateRoundStatus(ctx, r.ID, r.QuizID, st, ev)
	if err != nil {
		return "", "", err
	}

	if s.cache != nil {
		err = s.cache.SetRoundStatus(ctx, r.ID, st)
		if err != nil {
			log.Printf("не удалось обновить статус раунда в redis: %v", err)
		}
	}

	return r.ID, st, nil
}

func (s *QuizService) VerifyAnswer(ctx context.Context, quizId string, roundId string, qId string, ans string) (bool, int32, string, error) {
	var qInfo *models.QuestionCache
	var err error

	if s.cache != nil {
		qInfo, err = s.cache.GetQuestion(ctx, qId)
		if err != nil {
			log.Printf("ошибка чтения вопроса из redis: %v", err)
		}
	}

	if qInfo == nil {
		qInfo, err = s.storage.GetQuestionForVerify(ctx, qId)
		if err != nil {
			return false, 0, "", err
		}
		if qInfo == nil {
			return false, 0, "вопрос не найден", nil
		}
		if s.cache != nil && qInfo.RoundStatus == "active" {
			_ = s.cache.SetQuestion(ctx, qInfo)
		}
	}

	if s.cache != nil {
		st, err := s.cache.GetRoundStatus(ctx, roundId)
		if err == nil && st != "" {
			qInfo.RoundStatus = st
		}
	}

	if qInfo.QuizID != quizId || qInfo.RoundID != roundId {
		return false, 0, "вопрос не относится к этому квизу или раунду", nil
	}
	if qInfo.QuizStatus == "finished" {
		return false, 0, "квиз уже завершен", nil
	}
	if qInfo.RoundStatus != "active" {
		return false, 0, "раунд сейчас не активен", nil
	}

	userAns := strings.TrimSpace(ans)
	rightAns := strings.TrimSpace(qInfo.CorrectAnswer)
	if strings.EqualFold(userAns, rightAns) {
		return true, qInfo.Points, "верный ответ", nil
	}

	return false, 0, "неверный ответ", nil
}