package main

import (
	"fmt"
	"log/slog"
	"os"

	"quiz-arena/match-service/config"
)

func main() {
	cfg, err := config.LoadConfig(os.Getenv("CONFIG_PATH"))
	if err != nil {
		panic(fmt.Sprintf("ошибка загрузки конфига: %v", err))
	}

	slog.Info("match-service конфиг загружен",
		"http_port", cfg.Server.HTTPPort,
		"quiz_grpc", cfg.QuizService.GRPCAddr,
		"db", cfg.Database.DBName,
	)

	// TODO: инициализация БД, Redis, gRPC-клиента, Kafka и запуск сервера
}