package bootstrap

import (
	"context"
	"database/sql"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"net/http"
	"time"
	"vzorvi/game_service/config"
	"vzorvi/game_service/internal/api/game_service_api"
	"vzorvi/game_service/internal/pb/levels_api"
	"vzorvi/game_service/internal/pb/players_api"
	"vzorvi/game_service/internal/producer"
	"vzorvi/game_service/internal/services/gameService"
	"vzorvi/game_service/internal/storage/pgstorage"
	"vzorvi/game_service/internal/storage/redisstorage"
)

func Run(cfg config.Config) error {
	db, err := sql.Open("postgres", cfg.DatabaseUrl)
	if err != nil {
		return err
	}
	defer db.Close()
	if _, err = db.Exec(pgstorage.Schema); err != nil {
		return err
	}
	store := pgstorage.Storage{DB: db}
	mux := http.NewServeMux()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cache := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr, MaxRetries: -1, DialTimeout: 150 * time.Millisecond, ReadTimeout: 150 * time.Millisecond, WriteTimeout: 150 * time.Millisecond, ContextTimeoutEnabled: true})
	defer cache.Close()

	players, err := grpc.NewClient(cfg.PlayerAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer players.Close()
	levels, err := grpc.NewClient(cfg.LevelAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer levels.Close()
	svc := gameService.Service{Store: store, Cache: redisstorage.Cache{Client: cache}, Players: players_api.NewPlayersClient(players), Levels: levels_api.NewLevelsClient(levels)}
	handler := game_service_api.API{Service: svc}
	go producer.Publish(ctx, cfg.KafkaAddr, store)

	handler.Routes(mux)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	server := http.Server{Addr: cfg.HttpAddr, Handler: http.MaxBytesHandler(mux, 4096), ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 8 * time.Second, WriteTimeout: 12 * time.Second}
	return server.ListenAndServe()
}
