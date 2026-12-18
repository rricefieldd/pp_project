package redisstorage

import (
	"context"
	"github.com/redis/go-redis/v9"
	"vzorvi/game_service/internal/models"
)

type Cache struct{ Client *redis.Client }

func (c Cache) Top(ctx context.Context) ([]models.Rank, error) {
	list, err := c.Client.ZRevRangeWithScores(ctx, "leaderboard", 0, 9).Result()
	if err != nil {
		return nil, err
	}
	out := make([]models.Rank, len(list))
	for i, r := range list {
		out[i] = models.Rank{Member: r.Member.(string), Score: r.Score}
	}
	return out, nil
}

// A newer score may arrive from Kafka while the query is running.
func (c Cache) Restore(ctx context.Context, ranks []models.Rank) error {
	members := make([]redis.Z, len(ranks))
	for i, r := range ranks {
		members[i] = redis.Z{Member: r.Member, Score: r.Score}
	}
	return c.Client.ZAddArgs(ctx, "leaderboard", redis.ZAddArgs{GT: true, Members: members}).Err()
}
