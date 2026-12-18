package bootstrap

import (
	"context"
	"database/sql"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"net"
	"net/http"
	"time"
	"vzorvi/level_service/config"
	"vzorvi/level_service/internal/api/level_service_api"
	"vzorvi/level_service/internal/pb/levels_api"
	"vzorvi/level_service/internal/services/levelService"
	"vzorvi/level_service/internal/storage/pgstorage"
	"vzorvi/level_service/internal/storage/redisstorage"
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

	cache := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr, MaxRetries: -1, DialTimeout: 200 * time.Millisecond, ReadTimeout: 200 * time.Millisecond, WriteTimeout: 200 * time.Millisecond, ContextTimeoutEnabled: true})
	defer cache.Close()
	svc := levelService.Service{Store: store, Cache: redisstorage.Cache{Client: cache}}
	if err := svc.Seed(ctx); err != nil {
		return err
	}
	handler := &level_service_api.API{Service: svc}

	rpc := grpc.NewServer()
	defer rpc.Stop()
	levels_api.RegisterLevelsServer(rpc, handler)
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
