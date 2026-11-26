package bootstrap

import (
	"fmt"
	"log"

	"quiz-arena/quiz-service/config"
	"quiz-arena/quiz-service/internal/storage/rediscache"
)

func InitRedisCache(cfg *config.Config) *rediscache.RedisCache {
	addr := fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port)

	cache, err := rediscache.NewRedisCache(addr, cfg.Redis.Password, cfg.Redis.DB)
	if err != nil {
		log.Panic(fmt.Sprintf("ошибка инициализации Redis: %v", err))
	}
	return cache
}