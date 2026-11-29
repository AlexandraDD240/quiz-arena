package main

import (
	"context"
	"fmt"
	"os"

	"quiz-arena/match-service/config"
	"quiz-arena/match-service/internal/bootstrap"
)

func main() {
	cfg, err := config.LoadConfig(os.Getenv("CONFIG_PATH"))
	if err != nil {
		panic(fmt.Sprintf("ошибка загрузки конфига: %v", err))
	}
	pg := bootstrap.InitPGStorage(cfg)
	redis := bootstrap.InitRedisCache(cfg)
	qc := bootstrap.InitQuizClient(cfg)
	ms := bootstrap.InitMatchService(pg, redis, qc)
	api := bootstrap.InitMatchServiceAPI(ms)
	worker := bootstrap.InitOutboxWorker(cfg, pg)
	consumer := bootstrap.InitQuizConsumer(cfg, pg)
	ctx := context.Background()
	go worker.Start(ctx)
	go consumer.Start(ctx)
	bootstrap.AppRun(cfg, api)
}