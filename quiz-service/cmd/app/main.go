package main

import (
	"context"
	"fmt"
	"os"

	"quiz-arena/quiz-service/config"
	"quiz-arena/quiz-service/internal/bootstrap"
)

func main() {
	cfg, err := config.LoadConfig(os.Getenv("CONFIG_PATH"))
	if err != nil {
		panic(fmt.Sprintf("ошибка загрузки конфига: %v", err))
	}
	pgStorage := bootstrap.InitPGStorage(cfg)
	redisCache := bootstrap.InitRedisCache(cfg)
	qService := bootstrap.InitQuizService(pgStorage, redisCache)
	qApi := bootstrap.InitQuizServiceAPI(qService)
	worker := bootstrap.InitOutboxWorker(cfg, pgStorage)
	consumer := bootstrap.InitMatchConsumer(cfg, pgStorage)
	ctx := context.Background()
	go worker.Start(ctx)
	go consumer.Start(ctx)
	bootstrap.AppRun(cfg, qApi)
}