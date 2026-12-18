package gameService

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"regexp"
	"time"
	"vzorvi/game_service/internal/models"
	levels "vzorvi/game_service/internal/pb/levels_api"
	players "vzorvi/game_service/internal/pb/players_api"
	"vzorvi/game_service/internal/services/engine"
)

type Storage interface {
	Top(context.Context) ([]models.Rank, error)
	Create(context.Context, models.Session) error
	Update(context.Context, string, *models.Session, func(*models.Session) ([]models.Notice, bool)) (models.Session, bool, error)
}
type Cache interface {
	Restore(context.Context, []models.Rank) error
	Session(context.Context, string) (*models.Session, error)
	Top(context.Context) ([]models.Rank, error)
}
type Service struct {
	Store   Storage
	Cache   Cache
	Players players.PlayersClient
	Levels  levels.LevelsClient
}

var validName = regexp.MustCompile("^[а-яА-ЯёЁa-zA-Z0-9_-]{1,16}$")
var ErrRequest = errors.New("invalid request")

func (g Service) Start(ctx context.Context, name, level string) (models.Session, error) {
	var s models.Session
	if !validName.MatchString(name) || level == "" {
		return s, ErrRequest
	}
	p, err := g.Players.Get(ctx, &players.PlayerKey{Id: name})
	if err != nil {
		return s, err
	}
	a, err := g.Levels.Get(ctx, &levels.LevelKey{Id: level})
	if err != nil {
		return s, err
	}
	id := make([]byte, 16)
	if _, err = rand.Read(id); err != nil {
		return s, err
	}
	s = models.Session{ID: hex.EncodeToString(id), Name: p.Name, Level: a.Id, World: engine.New(engine.Level{ID: a.Id, Title: a.Title, Rows: a.Rows}, uint32(time.Now().UnixNano()))}
	if err = g.Store.Create(ctx, s); err != nil {
		return s, err
	}
	g.mirror(ctx, &s)
	return s, nil
}
func (g Service) mirror(ctx context.Context, s *models.Session) {
	c, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
	defer cancel()
	b, err := json.Marshal(s)
	if err != nil {
		log.Print(err)
		return
	}
	if _, err := g.Players.SaveState(c, &players.State{Session: s.ID, Name: s.Name, Snapshot: b}); err != nil {
		log.Print("gamestate: ", err)
	}
}
func (g Service) Step(ctx context.Context, id string, in models.Command) (models.Session, string, error) {
	if in.Seq < 1 {
		return models.Session{}, "", ErrRequest
	}
	cached, cacheErr := g.Cache.Session(ctx, id)
	status := "MISS"
	if cacheErr != nil {
		log.Printf("cache read: %v", cacheErr)
		status = "BYPASS"
		cached = nil
	}
	s, hit, err := g.Store.Update(ctx, id, cached, func(s *models.Session) ([]models.Notice, bool) {
		if s.World.Status != "playing" || in.Seq != s.Seq+1 {
			return nil, false
		}
		now := time.Now().UnixMilli()
		if wait := s.Last + 125 - now; wait > 0 && wait <= 125 {
			time.Sleep(time.Duration(wait) * time.Millisecond)
		}
		s.Last = time.Now().UnixMilli()
		events := s.World.Step(in.Action)
		s.Seq++
		notices := make([]models.Notice, len(events))
		for i, e := range events {
			notices[i] = models.Notice{ID: fmt.Sprintf("%s-%d-%d", s.ID, s.Seq, i), Name: s.Name, Session: s.ID, Topic: e.Topic, Score: e.Score, Final: i == len(events)-1 && s.World.Status != "playing"}
		}
		return notices, true
	})
	if err == nil {
		g.mirror(ctx, &s)
	}
	if hit {
		status = "HIT"
	}
	return s, status, err
}
func (g Service) Board(ctx context.Context) ([]models.Rank, string, error) {
	ranks, err := g.Cache.Top(ctx)
	if err == nil && len(ranks) > 0 {
		return ranks, "HIT", nil
	}
	status := "MISS"
	if err != nil {
		status = "BYPASS"
		log.Printf("leaderboard read: %v", err)
	}
	ranks, err = g.Store.Top(ctx)
	if err == nil && len(ranks) > 0 && status == "MISS" {
		if e := g.Cache.Restore(ctx, ranks); e != nil {
			log.Printf("leaderboard restore: %v", e)
		}
	}
	return ranks, status, err
}
