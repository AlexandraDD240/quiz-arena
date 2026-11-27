package main

import (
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

	bootstrap.AppRun(cfg, qApi)
}