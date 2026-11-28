package matchService

import (
	"context"

	"quiz-arena/match-service/internal/models"
)

type MatchStorage interface {
	CreateTeam(ctx context.Context, t *models.Team, ev *models.OutboxEvent) error
	GetTeamsByQuizID(ctx context.Context, quizId string) ([]*models.Team, error)
	GetTeamByID(ctx context.Context, teamId string) (*models.Team, error)
	CheckTeamNameExists(ctx context.Context, quizId string, name string) (bool, error)
	HasSubmission(ctx context.Context, teamId string, qId string) (bool, error)
	SaveSubmission(ctx context.Context, sub *models.Submission, ev *models.OutboxEvent) error
	GetLeaderboardFromDB(ctx context.Context, quizId string) ([]*models.LeaderItem, error)
}

type MatchCache interface {
	InitTeamScore(ctx context.Context, quizId string, teamId string, teamName string) error
	AddScore(ctx context.Context, quizId string, teamId string, pts int32) error
	GetLeaderboard(ctx context.Context, quizId string) ([]*models.LeaderItem, error)
	SaveLeaderboard(ctx context.Context, quizId string, items []*models.LeaderItem) error
}

type QuizClient interface {
	CheckQuizExists(ctx context.Context, quizId string) (bool, string, error)
	VerifyAnswer(ctx context.Context, quizId string, roundId string, qId string, ans string) (bool, int32, string, error)
}

type MatchService struct {
	storage    MatchStorage
	cache      MatchCache
	quizClient QuizClient
}

func NewMatchService(storage MatchStorage, cache MatchCache, qc QuizClient) *MatchService {
	return &MatchService{
		storage:    storage,
		cache:      cache,
		quizClient: qc}
}