package main

import (
	"fmt"
	"log/slog"
	"os"

	"quiz-arena/quiz-service/config"
)

func main() {
	cfg, err := config.LoadConfig(os.Getenv("CONFIG_PATH"))
	if err != nil {
		panic(fmt.Sprintf("ошибка загрузки конфига: %v", err))
	}

	slog.Info("quiz-service конфиг загружен",
		"http_port", cfg.Server.HTTPPort,
		"grpc_port", cfg.Server.GRPCPort,
		"db", cfg.Database.DBName,
	)

	
}