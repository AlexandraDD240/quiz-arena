package quiz_service_api

import (
	"context"
	"log"

	"quiz-arena/quiz-service/internal/models"
	"quiz-arena/quiz-service/internal/pb/quiz_api"
)

func (a *QuizServiceAPI) CreateQuiz(ctx context.Context, req *quiz_api.CreateQuizReq) (*quiz_api.CreateQuizResp, error) {
	log.Printf("CreateQuiz: title=%s", req.Title)

	q, err := a.service.CreateQuiz(ctx, req.Title, req.QuizDate)
	if err != nil {
		return nil, err
	}

	return &quiz_api.CreateQuizResp{
		Id:     q.ID,
		Status: q.Status,
	}, nil
}

func (a *QuizServiceAPI) GetQuizzes(ctx context.Context, req *quiz_api.GetQuizzesReq) (*quiz_api.GetQuizzesResp, error) {
	list, err := a.service.GetQuizzes(ctx)
	if err != nil {
		return nil, err
	}

	var respList []*quiz_api.QuizInfo
	for _, q := range list {
		respList = append(respList, &quiz_api.QuizInfo{
			Id:         q.ID,
			Title:      q.Title,
			QuizDate:   q.QuizDate,
			Status:     q.Status,
			TeamsCount: q.TeamsCount,
		})
	}

	return &quiz_api.GetQuizzesResp{
		Quizzes: respList,
	}, nil
}

func (a *QuizServiceAPI) GetQuizById(ctx context.Context, req *quiz_api.GetQuizByIdReq) (*quiz_api.GetQuizByIdResp, error) {
	q, err := a.service.GetQuizByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return &quiz_api.GetQuizByIdResp{
		Quiz: mapQuizToProto(q),
	}, nil
}

func (a *QuizServiceAPI) FinishQuiz(ctx context.Context, req *quiz_api.FinishQuizReq) (*quiz_api.FinishQuizResp, error) {
	log.Printf("FinishQuiz: id=%s", req.Id)

	id, st, err := a.service.FinishQuiz(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return &quiz_api.FinishQuizResp{
		Id:     id,
		Status: st,
	}, nil
}

func (a *QuizServiceAPI) CheckQuizExists(ctx context.Context, req *quiz_api.CheckQuizExistsReq) (*quiz_api.CheckQuizExistsResp, error) {
	ok, st, err := a.service.CheckQuizExists(ctx, req.QuizId)
	if err != nil {
		return nil, err
	}

	return &quiz_api.CheckQuizExistsResp{
		Exists: ok,
		Status: st,
	}, nil
}

func mapQuizToProto(q *models.Quiz) *quiz_api.QuizInfo {
	res := &quiz_api.QuizInfo{
		Id:         q.ID,
		Title:      q.Title,
		QuizDate:   q.QuizDate,
		Status:     q.Status,
		TeamsCount: q.TeamsCount,
	}

	for _, r := range q.Rounds {
		pr := &quiz_api.RoundInfo{
			Id:       r.ID,
			QuizId:   r.QuizID,
			Title:    r.Title,
			RoundNum: r.RoundNum,
			Status:   r.Status,
		}
		for _, item := range r.Questions {
			pr.Questions = append(pr.Questions, &quiz_api.QuestionInfo{
				Id:            item.ID,
				Text:          item.Text,
				CorrectAnswer: item.CorrectAnswer,
				Points:        item.Points,
				CorrectRate:   item.CorrectRate,
			})
		}
		res.Rounds = append(res.Rounds, pr)
	}

	return res
}