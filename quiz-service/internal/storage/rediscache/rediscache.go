package rediscache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"quiz-arena/quiz-service/internal/models"

	"github.com/pkg/errors"
	"github.com/redis/go-redis/v9"
)

type RedisCache struct {
	client *redis.Client
}

func NewRedisCache(addr string, password string, db int) (*RedisCache, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	if err := rdb.Ping(context.Background()).Err(); err != nil {
		return nil, errors.Wrap(err, "ошибка подключения к redis")
	}

	return &RedisCache{
		client: rdb,
	}, nil
}

func (c *RedisCache) SetQuestion(ctx context.Context, item *models.QuestionCache) error {
	key := fmt.Sprintf("question:%s", item.QuestionID)

	data, err := json.Marshal(item)
	if err != nil {
		return errors.Wrap(err, "ошибка marshal вопроса для redis")
	}

	return c.client.Set(ctx, key, data, 2*time.Hour).Err()
}

func (c *RedisCache) GetQuestion(ctx context.Context, questionID string) (*models.QuestionCache, error) {
	key := fmt.Sprintf("question:%s", questionID)

	val, err := c.client.Get(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}
		return nil, errors.Wrap(err, "ошибка чтения вопроса из redis")
	}

	var res models.QuestionCache
	if err := json.Unmarshal([]byte(val), &res); err != nil {
		return nil, errors.Wrap(err, "ошибка unmarshal вопроса из redis")
	}

	return &res, nil
}

func (c *RedisCache) SetRoundStatus(ctx context.Context, roundID string, status string) error {
	key := fmt.Sprintf("round_status:%s", roundID)
	return c.client.Set(ctx, key, status, 2*time.Hour).Err()
}

func (c *RedisCache) GetRoundStatus(ctx context.Context, roundID string) (string, error) {
	key := fmt.Sprintf("round_status:%s", roundID)

	val, err := c.client.Get(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return "", nil
		}
		return "", errors.Wrap(err, "ошибка чтения статуса раунда из redis")
	}

	return val, nil
}