package match_service_api

import (
	"context"

	"quiz-arena/match-service/internal/models"
	"quiz-arena/match-service/internal/pb/match_api"
)

type matchService interface {
	RegisterTeam(ctx context.Context, quizId string, name string) (*models.Team, error)
	GetTeams(ctx context.Context, quizId string) ([]*models.Team, error)
	SubmitAnswer(ctx context.Context, quizId string, tId string, rId string, qId string, ans string) (*models.Submission, string, error)
	GetLeaderboard(ctx context.Context, quizId string) ([]*models.LeaderItem, error)
}

type MatchServiceAPI struct {
	match_api.UnimplementedMatchServiceServer
	service matchService
}

func NewMatchServiceAPI(s matchService) *MatchServiceAPI {
	return &MatchServiceAPI{service: s}
}