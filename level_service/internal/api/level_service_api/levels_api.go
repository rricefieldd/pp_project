package level_service_api

import (
	"context"
	"encoding/json"
	"net/http"
	pb "vzorvi/level_service/internal/pb/levels_api"
	"vzorvi/level_service/internal/services/levelService"
)

type API struct {
	pb.UnimplementedLevelsServer
	Service levelService.Service
}

func (a *API) Get(ctx context.Context, k *pb.LevelKey) (*pb.Arena, error) {
	l, err := a.Service.Get(ctx, k.Id)
	if err != nil {
		return nil, err
	}
	return &pb.Arena{Id: l.ID, Title: l.Title, Rows: l.Rows}, nil
}
func (a *API) Routes(m *http.ServeMux) {
	m.HandleFunc("GET /api/levels", func(w http.ResponseWriter, r *http.Request) {
		list, status, err := a.Service.List(r.Context())
		w.Header().Set("X-Cache", status)
		w.Header().Set("Cache-Control", "no-store")
		if err != nil {
			http.Error(w, "levels unavailable", 503)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(list)
	})
}
