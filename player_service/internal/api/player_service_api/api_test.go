package player_service_api

import (
	"context"
	"database/sql"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"vzorvi/player_service/internal/models"
	"vzorvi/player_service/internal/pb/players_api"
	"vzorvi/player_service/internal/services/playerService"
	"vzorvi/player_service/internal/storage/pgstorage"
	"vzorvi/player_service/internal/storage/redisstorage"
)

func request(t *testing.T, m http.Handler, url, body string, status int) string {
	t.Helper()
	method := "GET"
	if body != "" {
		method = "POST"
	}
	r := httptest.NewRequest(method, url, strings.NewReader(body))
	w := httptest.NewRecorder()
	m.ServeHTTP(w, r)
	if w.Code != status {
		t.Fatalf("%s: %d %s", url, w.Code, w.Body.String())
	}
	return w.Body.String()
}
func mockDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	db, s, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.ExpectationsWereMet(); err != nil {
			t.Error(err)
		}
		db.Close()
	})
	return db, s
}

var ok = sqlmock.NewResult(0, 1)

func dial(t *testing.T, srv *grpc.Server) *grpc.ClientConn {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go srv.Serve(lis)
	c, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close(); srv.Stop() })
	return c
}
func expectPlayer(s sqlmock.Sqlmock) {
	s.ExpectQuery("SELECT best").WithArgs("Соня").WillReturnRows(sqlmock.NewRows([]string{"best", "kills", "wins", "deaths"}).AddRow(3, 1, 1, 1))
}

func TestPlayers(t *testing.T) {
	db, s := mockDB(t)
	ctx := context.Background()
	cache := redis.NewClient(&redis.Options{Addr: miniredis.RunT(t).Addr()})
	defer cache.Close()
	p := playerService.Service{Store: pgstorage.Storage{DB: db}, Cache: redisstorage.Cache{Client: cache}}
	handler := &API{Service: p}
	m := http.NewServeMux()
	handler.Routes(m)
	srv := grpc.NewServer()
	players_api.RegisterPlayersServer(srv, handler)
	client := players_api.NewPlayersClient(dial(t, srv))
	request(t, m, "/api/players", "!", 400)
	request(t, m, "/api/players", `{"Name":"!"}`, 400)
	in := `{"Name":"Соня"}`
	s.ExpectExec("INSERT INTO players").WillReturnError(sql.ErrConnDone)
	request(t, m, "/api/players", in, 503)
	s.ExpectExec("INSERT INTO players").WillReturnResult(ok)
	expectPlayer(s)
	if !strings.Contains(request(t, m, "/api/players", in, 200), `"best":3`) {
		t.Fatal("profile")
	}
	expectPlayer(s)
	profile, err := client.Get(ctx, &players_api.PlayerKey{Id: "Соня"})
	if err != nil || profile.Best != 3 || profile.Kills != 1 {
		t.Fatal(profile, err)
	}
	s.ExpectQuery("SELECT best").WillReturnError(sql.ErrNoRows)
	if _, err = client.Get(ctx, &players_api.PlayerKey{Id: "missing"}); err == nil {
		t.Fatal("unknown player")
	}
	saved, err := client.SaveState(ctx, &players_api.State{Session: "abc", Snapshot: []byte("data")})
	if err != nil || saved.Id != "abc" || cache.Get(ctx, "gamestate:abc").Val() != "data" {
		t.Fatal(saved, err)
	}
	e := models.Notice{ID: "abc-1-0", Name: "Соня", Session: "abc", Topic: models.Death, Score: 8, Final: true}
	for i, score := range []int{8, 8, 2} {
		if i == 2 {
			e.ID = "another"
			e.Score = score
		}
		s.ExpectBegin()
		n := 1
		if i == 1 {
			n = 0
		}
		s.ExpectExec("INSERT INTO processed").WillReturnResult(sqlmock.NewResult(0, int64(n)))
		if n == 1 {
			s.ExpectExec("UPDATE players").WillReturnResult(ok)
		}
		s.ExpectCommit()
		if err := p.Apply(ctx, e); err != nil {
			t.Fatal(err)
		}
	}

	if got := cache.ZScore(ctx, "leaderboard", e.Name).Val(); got != 8 {
		t.Fatal(got)
	}
	s.ExpectBegin()
	s.ExpectExec("INSERT INTO processed").WillReturnResult(ok)
	s.ExpectExec("UPDATE players").WillReturnError(sql.ErrConnDone)
	s.ExpectRollback()
	if err = p.Apply(ctx, e); err == nil {
		t.Fatal("committed despite failure")
	}
}
