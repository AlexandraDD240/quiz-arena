package bootstrap

import (
	"fmt"
	"log"

	"quiz-arena/match-service/config"
	"quiz-arena/match-service/internal/storage/pgstorage"
)

func InitPGStorage(cfg *config.Config) *pgstorage.PGStorage {
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.Database.Username,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.DBName,
		cfg.Database.SSLMode)
	s, err := pgstorage.NewPGStorage(connStr)
	if err != nil {
		log.Panicf("ошибка подключения к БД: %v", err)
	}
	return s
}