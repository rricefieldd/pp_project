package player_service_api

import (
	"context"
	"encoding/json"
	"net/http"
	pb "vzorvi/player_service/internal/pb/players_api"
	"vzorvi/player_service/internal/services/playerService"
)

type API struct {
	pb.UnimplementedPlayersServer
	Service playerService.Service
}

func (a *API) Get(ctx context.Context, k *pb.PlayerKey) (*pb.Player, error) {
	p, err := a.Service.Get(ctx, k.Id)
	if err != nil {
		return nil, err
	}
	return &pb.Player{Name: p.Name, Best: p.Best, Kills: p.Kills, Wins: p.Wins, Deaths: p.Deaths}, nil
}
func (a *API) SaveState(ctx context.Context, s *pb.State) (*pb.PlayerKey, error) {
	return &pb.PlayerKey{Id: s.Session}, a.Service.Save(ctx, s.Session, s.Snapshot)
}
func (a *API) Routes(m *http.ServeMux) {
	m.HandleFunc("POST /api/players", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Name string }
		if json.NewDecoder(r.Body).Decode(&in) != nil {
			http.Error(w, "invalid request", 400)
			return
		}
		p, err := a.Service.Register(r.Context(), in.Name)
		if err == playerService.ErrName {
			http.Error(w, err.Error(), 400)
			return
		}
		if err != nil {
			http.Error(w, "players unavailable", 503)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(p)
	})
}
