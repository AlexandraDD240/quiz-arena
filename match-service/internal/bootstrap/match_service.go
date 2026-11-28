package bootstrap

import (
	"quiz-arena/match-service/internal/clients/quizclient"
	"quiz-arena/match-service/internal/services/matchService"
	"quiz-arena/match-service/internal/storage/pgstorage"
	"quiz-arena/match-service/internal/storage/rediscache"
)

func InitMatchService(s *pgstorage.PGStorage, c *rediscache.RedisCache, qc *quizclient.QuizClient) *matchService.MatchService {
	return matchService.NewMatchService(s, c, qc)
}