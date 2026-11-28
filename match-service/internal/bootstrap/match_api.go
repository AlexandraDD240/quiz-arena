package bootstrap

import (
	"quiz-arena/match-service/internal/api/match_service_api"
	"quiz-arena/match-service/internal/services/matchService"
)

func InitMatchServiceAPI(s *matchService.MatchService) *match_service_api.MatchServiceAPI {
	return match_service_api.NewMatchServiceAPI(s)
}