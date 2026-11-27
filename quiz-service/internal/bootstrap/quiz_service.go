package bootstrap

import (
	"quiz-arena/quiz-service/internal/services/quizService"
	"quiz-arena/quiz-service/internal/storage/pgstorage"
	"quiz-arena/quiz-service/internal/storage/rediscache"
)

func InitQuizService(storage *pgstorage.PGStorage, cache *rediscache.RedisCache) *quizService.QuizService {
	return quizService.NewQuizService(storage, cache)
}