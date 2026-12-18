package playerService

import (
	"context"
	"errors"
	"regexp"
	"vzorvi/player_service/internal/models"
)

type Storage interface {
	Register(context.Context, string) error
	Get(context.Context, string) (models.Player, error)
	Record(context.Context, models.Notice) error
}
type Cache interface {
	Save(context.Context, string, []byte) error
	Rank(context.Context, string, int) error
}
type Service struct {
	Store Storage
	Cache Cache
}

var validName = regexp.MustCompile("^[а-яА-ЯёЁa-zA-Z0-9_-]{1,16}$")
var ErrName = errors.New("invalid name")

func (s Service) Register(ctx context.Context, name string) (models.Player, error) {
	if !validName.MatchString(name) {
		return models.Player{}, ErrName
	}
	if err := s.Store.Register(ctx, name); err != nil {
		return models.Player{}, err
	}
	return s.Get(ctx, name)
}
func (s Service) Get(ctx context.Context, name string) (models.Player, error) {
	return s.Store.Get(ctx, name)
}
func (s Service) Save(ctx context.Context, id string, data []byte) error {
	return s.Cache.Save(ctx, id, data)
}
func (s Service) Apply(ctx context.Context, e models.Notice) error {
	if err := s.Store.Record(ctx, e); err != nil {
		return err
	}
	// Retry the monotonic Redis write even if PostgreSQL already processed this event.
	if e.Final {
		return s.Cache.Rank(ctx, e.Name, e.Score)
	}
	return nil
}
