package main

import (
	"fmt"
	"log/slog"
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

	slog.Info("quiz-service подключился к БД и Redis",
		"db", cfg.Database.DBName,
		"redis_port", cfg.Redis.Port,
		"pg_ready", pgStorage != nil,
		"redis_ready", redisCache != nil,
	)

}