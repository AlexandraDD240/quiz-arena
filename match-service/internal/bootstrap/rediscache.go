package bootstrap

import (
	"fmt"
	"log"

	"quiz-arena/match-service/config"
	"quiz-arena/match-service/internal/storage/rediscache"
)

func InitRedisCache(cfg *config.Config) *rediscache.RedisCache {
	addr := fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port)
	c, err := rediscache.NewRedisCache(addr, cfg.Redis.Password, cfg.Redis.DB)
	if err != nil {
		log.Panicf("ошибка подключения к Redis: %v", err)
	}
	return c
}