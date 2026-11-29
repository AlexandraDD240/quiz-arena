package bootstrap

import (
	"fmt"

	"quiz-arena/match-service/config"
	"quiz-arena/match-service/internal/kafka"
	"quiz-arena/match-service/internal/storage/pgstorage"
)

func InitOutboxWorker(cfg *config.Config, pg *pgstorage.PGStorage) *kafka.OutboxWorker {
	addr := fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)
	return kafka.NewOutboxWorker(addr, cfg.Kafka.MatchEventsTopic, pg)
}

func InitQuizConsumer(cfg *config.Config, pg *pgstorage.PGStorage) *kafka.QuizConsumer {
	addr := fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)
	return kafka.NewQuizConsumer(addr, cfg.Kafka.QuizEventsTopic, pg)
}