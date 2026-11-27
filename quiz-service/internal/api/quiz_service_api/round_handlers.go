package quiz_service_api

import (
	"context"
	"log"

	"quiz-arena/quiz-service/internal/models"
	"quiz-arena/quiz-service/internal/pb/quiz_api"
)

func (a *QuizServiceAPI) AddRound(ctx context.Context, req *quiz_api.AddRoundReq) (*quiz_api.AddRoundResp, error) {
	log.Printf("AddRound: quiz_id=%s title=%s", req.Id, req.Title)

	var qs []*models.Question
	for _, item := range req.Questions {
		qs = append(qs, &models.Question{
			Text:          item.Text,
			CorrectAnswer: item.CorrectAnswer,
			Points:        item.Points,
		})
	}

	rId, err := a.service.AddRound(ctx, req.Id, req.Title, req.RoundNum, qs)
	if err != nil {
		return nil, err
	}

	return &quiz_api.AddRoundResp{
		RoundId: rId,
	}, nil
}

func (a *QuizServiceAPI) UpdateRoundStatus(ctx context.Context, req *quiz_api.UpdateRoundStatusReq) (*quiz_api.UpdateRoundStatusResp, error) {
	log.Printf("UpdateRoundStatus: round_id=%s status=%s", req.Id, req.Status)

	id, st, err := a.service.UpdateRoundStatus(ctx, req.Id, req.Status)
	if err != nil {
		return nil, err
	}

	return &quiz_api.UpdateRoundStatusResp{
		Id:     id,
		Status: st,
	}, nil
}

func (a *QuizServiceAPI) VerifyAnswer(ctx context.Context, req *quiz_api.VerifyAnswerReq) (*quiz_api.VerifyAnswerResp, error) {
	ok, pts, msg, err := a.service.VerifyAnswer(ctx, req.QuizId, req.RoundId, req.QuestionId, req.Answer)
	if err != nil {
		return nil, err
	}

	return &quiz_api.VerifyAnswerResp{
		IsCorrect: ok,
		Points:    pts,
		Msg:       msg,
	}, nil
}