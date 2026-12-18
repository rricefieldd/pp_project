package redisstorage

import (
	"context"
	"github.com/redis/go-redis/v9"
	"time"
)

type Cache struct{ Client *redis.Client }

func (c Cache) Save(ctx context.Context, id string, b []byte) error {
	return c.Client.Set(ctx, "gamestate:"+id, b, 30*time.Minute).Err()
}
func (c Cache) Rank(ctx context.Context, name string, score int) error {
	return c.Client.ZAddArgs(ctx, "leaderboard", redis.ZAddArgs{GT: true, Members: []redis.Z{{Score: float64(score), Member: name}}}).Err()
}
