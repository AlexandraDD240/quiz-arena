package quizService

import (
	"context"

	"quiz-arena/quiz-service/internal/models"
)

type QuizStorage interface {
	CreateQuiz(ctx context.Context, quiz *models.Quiz) error
	GetQuizzes(ctx context.Context) ([]*models.Quiz, error)
	GetQuizByID(ctx context.Context, quizID string) (*models.Quiz, error)
	FinishQuiz(ctx context.Context, quizID string, event *models.OutboxEvent) error
	AddRound(ctx context.Context, round *models.Round) error
	GetRoundByID(ctx context.Context, roundID string) (*models.Round, error)
	UpdateRoundStatus(ctx context.Context, roundID string, quizID string, status string, event *models.OutboxEvent) error
	GetQuestionForVerify(ctx context.Context, questionID string) (*models.QuestionCache, error)
}

type QuizCache interface {
	SetQuestion(ctx context.Context, item *models.QuestionCache) error
	GetQuestion(ctx context.Context, questionID string) (*models.QuestionCache, error)
	SetRoundStatus(ctx context.Context, roundID string, status string) error
	GetRoundStatus(ctx context.Context, roundID string) (string, error)
}

type QuizService struct {
	storage QuizStorage
	cache   QuizCache
}

func NewQuizService(storage QuizStorage, cache QuizCache) *QuizService {
	return &QuizService{
		storage: storage,
		cache:   cache,
	}
}