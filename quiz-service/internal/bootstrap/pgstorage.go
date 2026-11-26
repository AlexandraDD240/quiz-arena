package bootstrap

import (
	"fmt"
	"log"
	"quiz-arena/quiz-service/config"
	"quiz-arena/quiz-service/internal/storage/pgstorage"
)

func InitPGStorage(cfg *config.Config) *pgstorage.PGStorage {
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.Database.Username,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.DBName,
		cfg.Database.SSLMode,
	)

	storage, err := pgstorage.NewPGStorage(connStr)
	if err != nil {
		log.Panic(fmt.Sprintf("ошибка инициализации БД: %v", err))
	}
	return storage
}