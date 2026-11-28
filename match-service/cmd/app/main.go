package main

import (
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
	bootstrap.AppRun(cfg, api)
}