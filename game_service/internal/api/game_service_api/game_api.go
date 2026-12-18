package game_service_api

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"
	"vzorvi/game_service/internal/models"
	"vzorvi/game_service/internal/services/gameService"
)

type API struct{ Service gameService.Service }

func (a API) Routes(m *http.ServeMux) {
	m.HandleFunc("POST /api/game/start", a.start)
	m.HandleFunc("POST /api/game/{id}/step", a.step)
	m.HandleFunc("GET /api/game/leaderboard", a.board)
}
func respond(w http.ResponseWriter, v any, err error) {
	switch err {
	case nil:
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(v)
	case sql.ErrNoRows:
		http.Error(w, "session not found", 404)
	case gameService.ErrRequest:
		http.Error(w, err.Error(), 400)
	default:
		log.Print(err)
		http.Error(w, "service unavailable", 503)
	}
}
func (a API) start(w http.ResponseWriter, r *http.Request) {
	var in struct{ Name, Level string }
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		respond(w, nil, gameService.ErrRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	s, err := a.Service.Start(ctx, in.Name, in.Level)
	respond(w, s, err)
}
func (a API) step(w http.ResponseWriter, r *http.Request) {
	var in models.Command
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		respond(w, nil, gameService.ErrRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	s, status, err := a.Service.Step(ctx, r.PathValue("id"), in)
	if status != "" {
		w.Header().Set("X-Cache", status)
	}
	respond(w, s, err)
}
func (a API) board(w http.ResponseWriter, r *http.Request) {
	list, status, err := a.Service.Board(r.Context())
	w.Header().Set("X-Cache", status)
	w.Header().Set("Cache-Control", "no-store")
	respond(w, list, err)
}
