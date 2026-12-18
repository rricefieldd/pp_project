package levelService

import (
	"context"
	"log"
	"time"
	"vzorvi/level_service/internal/models"
)

type Storage interface {
	Get(context.Context, string) (models.Level, error)
	List(context.Context) ([]models.Level, error)
	Insert(context.Context, models.Level) error
}
type Cache interface {
	Read(context.Context, string, any) (bool, error)
	Write(context.Context, string, any, time.Duration) error
}
type Service struct {
	Store Storage
	Cache Cache
}

const CatalogKey = "levels:list"
const LevelPrefix = "levels:id:"
const TTL = 5 * time.Minute

func (s Service) Seed(ctx context.Context) error {
	for _, a := range models.Catalog() {
		if err := s.Store.Insert(ctx, a); err != nil {
			return err
		}
	}
	return nil
}

// An unavailable Redis must not make the PostgreSQL catalog unavailable.
func cached[T any](ctx context.Context, cache Cache, key string, valid func(T) bool, load func(context.Context) (T, error)) (T, string, error) {
	var item T
	status := "BYPASS"
	if cache != nil {
		hit, err := cache.Read(ctx, key, &item)
		if err == nil {
			if hit && valid(item) {
				return item, "HIT", nil
			}
			status = "MISS"
		} else {
			log.Printf("cache read %s: %v", key, err)
		}
	}
	value, err := load(ctx)
	if err == nil && status == "MISS" && valid(value) {
		if e := cache.Write(ctx, key, value, TTL); e != nil {
			log.Printf("cache write %s: %v", key, e)
		}
	}
	return value, status, err
}

func validLevel(a models.Level) bool {
	if a.ID == "" || a.Title == "" || len(a.Rows) == 0 {
		return false
	}
	for _, row := range a.Rows {
		if len(row) == 0 || len(row) != len(a.Rows[0]) {
			return false
		}
	}
	return true
}
func (s Service) List(ctx context.Context) ([]models.Level, string, error) {
	return cached(ctx, s.Cache, CatalogKey, func(all []models.Level) bool {
		for _, a := range all {
			if !validLevel(a) {
				return false
			}
		}
		return len(all) > 0
	}, s.Store.List)
}
func (s Service) Get(ctx context.Context, id string) (models.Level, error) {
	level, _, err := cached(ctx, s.Cache, LevelPrefix+id, func(a models.Level) bool {
		return a.ID == id && validLevel(a)
	}, func(ctx context.Context) (models.Level, error) { return s.Store.Get(ctx, id) })
	return level, err
}
