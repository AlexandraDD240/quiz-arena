package quiz_service_api

import (
	"context"

	"quiz-arena/quiz-service/internal/models"
	"quiz-arena/quiz-service/internal/pb/quiz_api"
)

type quizService interface {
	CreateQuiz(ctx context.Context, title string, date string) (*models.Quiz, error)
	GetQuizzes(ctx context.Context) ([]*models.Quiz, error)
	GetQuizByID(ctx context.Context, id string) (*models.Quiz, error)
	FinishQuiz(ctx context.Context, id string) (string, string, error)
	CheckQuizExists(ctx context.Context, quizId string) (bool, string, error)
	AddRound(ctx context.Context, quizId string, title string, num int32, qs []*models.Question) (string, error)
	UpdateRoundStatus(ctx context.Context, roundId string, st string) (string, string, error)
	VerifyAnswer(ctx context.Context, quizId string, roundId string, qId string, ans string) (bool, int32, string, error)
}

type QuizServiceAPI struct {
	quiz_api.UnimplementedQuizServiceServer
	service quizService
}

func NewQuizServiceAPI(s quizService) *QuizServiceAPI {
	return &QuizServiceAPI{
		service: s,
	}
}