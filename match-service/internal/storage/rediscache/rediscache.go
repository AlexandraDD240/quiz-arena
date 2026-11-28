package rediscache

import (
	"context"
	"fmt"

	"quiz-arena/match-service/internal/models"

	"github.com/pkg/errors"
	"github.com/redis/go-redis/v9"
)

type RedisCache struct {
	rdb *redis.Client
}

func NewRedisCache(addr string, password string, db int) (*RedisCache, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		return nil, errors.Wrap(err, "ошибка подключения к match-redis")
	}
	return &RedisCache{rdb: rdb}, nil
}

func (c *RedisCache) InitTeamScore(ctx context.Context, quizId string, teamId string, teamName string) error {
	lbKey := fmt.Sprintf("leaderboard:%s", quizId)
	namesKey := fmt.Sprintf("team_names:%s", quizId)
	if err := c.rdb.ZAdd(ctx, lbKey, redis.Z{Score: 0, Member: teamId}).Err(); err != nil {
		return err
	}
	return c.rdb.HSet(ctx, namesKey, teamId, teamName).Err()
}

func (c *RedisCache) AddScore(ctx context.Context, quizId string, teamId string, pts int32) error {
	lbKey := fmt.Sprintf("leaderboard:%s", quizId)
	return c.rdb.ZIncrBy(ctx, lbKey, float64(pts), teamId).Err()
}

func (c *RedisCache) GetLeaderboard(ctx context.Context, quizId string) ([]*models.LeaderItem, error) {
	lbKey := fmt.Sprintf("leaderboard:%s", quizId)
	namesKey := fmt.Sprintf("team_names:%s", quizId)
	zs, err := c.rdb.ZRevRangeWithScores(ctx, lbKey, 0, -1).Result()
	if err != nil {
		return nil, err
	}
	if len(zs) == 0 {
		return nil, nil
	}
	names, err := c.rdb.HGetAll(ctx, namesKey).Result()
	if err != nil {
		names = map[string]string{}
	}
	var list []*models.LeaderItem
	for i, z := range zs {
		tId := fmt.Sprintf("%v", z.Member)
		list = append(list, &models.LeaderItem{
			Place:    int32(i + 1),
			TeamID:   tId,
			TeamName: names[tId],
			Score:    int32(z.Score)})
	}
	return list, nil
}

func (c *RedisCache) SaveLeaderboard(ctx context.Context, quizId string, items []*models.LeaderItem) error {
	lbKey := fmt.Sprintf("leaderboard:%s", quizId)
	namesKey := fmt.Sprintf("team_names:%s", quizId)
	for _, item := range items {
		_ = c.rdb.ZAdd(ctx, lbKey, redis.Z{Score: float64(item.Score), Member: item.TeamID}).Err()
		_ = c.rdb.HSet(ctx, namesKey, item.TeamID, item.TeamName).Err()
	}
	return nil
}