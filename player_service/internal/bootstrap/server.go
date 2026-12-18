package bootstrap

import (
	"context"
	"database/sql"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"net"
	"net/http"
	"time"
	"vzorvi/player_service/config"
	"vzorvi/player_service/internal/api/player_service_api"
	"vzorvi/player_service/internal/consumer"
	"vzorvi/player_service/internal/pb/players_api"
	"vzorvi/player_service/internal/services/playerService"
	"vzorvi/player_service/internal/storage/pgstorage"
	"vzorvi/player_service/internal/storage/redisstorage"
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

	cache := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	defer cache.Close()

	svc := playerService.Service{Store: store, Cache: redisstorage.Cache{Client: cache}}
	go consumer.Consume(ctx, cfg.KafkaAddr, svc)
	handler := &player_service_api.API{Service: svc}

	rpc := grpc.NewServer()
	defer rpc.Stop()
	players_api.RegisterPlayersServer(rpc, handler)
	lis, err := net.Listen("tcp", cfg.RpcAddr)
	if err != nil {
		return err
	}

	handler.Routes(mux)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	server := http.Server{Addr: cfg.HttpAddr, Handler: http.MaxBytesHandler(mux, 4096), ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 8 * time.Second, WriteTimeout: 12 * time.Second}

	defer server.Close()
	errs := make(chan error, 2)
	go func() { errs <- rpc.Serve(lis) }()
	go func() { errs <- server.ListenAndServe() }()
	return <-errs
}
