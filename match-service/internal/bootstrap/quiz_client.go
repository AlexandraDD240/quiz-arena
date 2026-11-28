package bootstrap

import (
	"log"

	"quiz-arena/match-service/config"
	"quiz-arena/match-service/internal/clients/quizclient"
)

func InitQuizClient(cfg *config.Config) *quizclient.QuizClient {
	c, err := quizclient.NewQuizClient(cfg.QuizService.GRPCAddr)
	if err != nil {
		log.Panicf("ошибка создания gRPC-клиента quiz-service: %v", err)
	}
	return c
}