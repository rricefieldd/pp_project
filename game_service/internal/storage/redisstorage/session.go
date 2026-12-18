package redisstorage

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/redis/go-redis/v9"
	"vzorvi/game_service/internal/models"
)

// Session returns nil for a missing or unusable mirror. The database is authoritative.
func (c Cache) Session(ctx context.Context, id string) (*models.Session, error) {
	b, err := c.Client.Get(ctx, "gamestate:"+id).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var s models.Session
	if json.Unmarshal(b, &s) != nil || s.ID != id || s.World == nil || len(s.World.Rows) == 0 || s.Seq != s.World.Tick {
		return nil, nil
	}
	return &s, nil
}
