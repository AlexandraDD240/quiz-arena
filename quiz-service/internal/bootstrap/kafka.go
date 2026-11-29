package bootstrap

import (
	"fmt"

	"quiz-arena/quiz-service/config"
	"quiz-arena/quiz-service/internal/kafka"
	"quiz-arena/quiz-service/internal/storage/pgstorage"
)

func InitOutboxWorker(cfg *config.Config, pg *pgstorage.PGStorage) *kafka.OutboxWorker {
	addr := fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)
	return kafka.NewOutboxWorker(addr, cfg.Kafka.QuizEventsTopic, pg)
}

func InitMatchConsumer(cfg *config.Config, pg *pgstorage.PGStorage) *kafka.MatchConsumer {
	addr := fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)
	return kafka.NewMatchConsumer(addr, cfg.Kafka.MatchEventsTopic, pg)
}