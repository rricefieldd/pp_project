package game_service_api

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"vzorvi/game_service/internal/models"
	"vzorvi/game_service/internal/pb/levels_api"
	"vzorvi/game_service/internal/pb/players_api"
	"vzorvi/game_service/internal/producer"
	"vzorvi/game_service/internal/services/engine"
	"vzorvi/game_service/internal/services/gameService"
	"vzorvi/game_service/internal/storage/pgstorage"
	"vzorvi/game_service/internal/storage/redisstorage"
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

type playerStub struct {
	players_api.UnimplementedPlayersServer
	cache *redis.Client
}

func (p playerStub) Get(_ context.Context, k *players_api.PlayerKey) (*players_api.Player, error) {
	return &players_api.Player{Name: k.Id}, nil
}
func (p playerStub) SaveState(ctx context.Context, s *players_api.State) (*players_api.PlayerKey, error) {
	return &players_api.PlayerKey{Id: s.Session}, p.cache.Set(ctx, "gamestate:"+s.Session, s.Snapshot, 0).Err()
}

type levelStub struct {
	levels_api.UnimplementedLevelsServer
}

func (levelStub) Get(_ context.Context, k *levels_api.LevelKey) (*levels_api.Arena, error) {
	return &levels_api.Arena{Id: k.Id, Rows: []string{"#####", "#P.E#", "#####"}}, nil
}
func setup(t *testing.T) (*http.ServeMux, *redis.Client, pgstorage.Storage, sqlmock.Sqlmock) {
	db, s := mockDB(t)
	cache := redis.NewClient(&redis.Options{Addr: miniredis.RunT(t).Addr()})
	t.Cleanup(func() { cache.Close() })
	srv := grpc.NewServer()
	players_api.RegisterPlayersServer(srv, playerStub{cache: cache})
	levels_api.RegisterLevelsServer(srv, levelStub{})
	c := dial(t, srv)
	store := pgstorage.Storage{DB: db}
	svc := gameService.Service{Store: store, Cache: redisstorage.Cache{Client: cache}, Players: players_api.NewPlayersClient(c), Levels: levels_api.NewLevelsClient(c)}
	m := http.NewServeMux()
	API{Service: svc}.Routes(m)
	return m, cache, store, s
}
func TestRESTAndRPC(t *testing.T) {
	m, cache, _, s := setup(t)
	request(t, m, "/api/game/start", "!", 400)
	request(t, m, "/api/game/start", "{}", 400)
	request(t, m, "/api/game/a/step", "{}", 400)
	request(t, m, "/api/game/a/step", "!", 400)
	in := `{"Name":"Соня","Level":"1"}`
	s.ExpectExec("INSERT INTO sessions").WillReturnError(sql.ErrConnDone)
	request(t, m, "/api/game/start", in, 503)
	s.ExpectExec("INSERT INTO sessions").WillReturnResult(ok)
	raw := request(t, m, "/api/game/start", in, 200)
	var r models.Session
	if json.Unmarshal([]byte(raw), &r) != nil || r.World.Hero.X != 1 || len(r.ID) != 32 {
		t.Fatal(raw)
	}
	if v := cache.Get(context.Background(), "gamestate:"+r.ID).Val(); v != strings.TrimSpace(raw) {
		t.Fatal("cache mismatch")
	}
	url := "/api/game/" + r.ID + "/step"
	s.ExpectBegin()
	s.ExpectExec(`UPDATE sessions .*AND snapshot=\$5::jsonb`).WillReturnResult(ok)
	s.ExpectCommit()
	raw = request(t, m, url, `{"Seq":1,"Dir":"right"}`, 200)
	if json.Unmarshal([]byte(raw), &r) != nil || r.World.Hero.X != 2 || r.Seq != 1 {
		t.Fatal(raw)
	}
	s.ExpectBegin()
	s.ExpectQuery("SELECT snapshot").WillReturnRows(sqlmock.NewRows([]string{"snapshot"}).AddRow(raw))
	s.ExpectRollback()
	if request(t, m, url, `{"Seq":1}`, 200) != raw {
		t.Fatal("duplicate command")
	}
	s.ExpectBegin()
	s.ExpectExec(`UPDATE sessions .*AND snapshot=\$5::jsonb`).WillReturnResult(sqlmock.NewResult(0, 0))
	s.ExpectQuery("SELECT snapshot").WillReturnError(sql.ErrNoRows)
	s.ExpectRollback()
	request(t, m, url, `{"Seq":2}`, 404)
}

type capture struct{ msg kafka.Message }

func (c *capture) WriteMessages(ctx context.Context, m ...kafka.Message) error {
	c.msg = m[0]
	return nil
}
func TestEvents(t *testing.T) {
	m, cache, store, s := setup(t)
	ctx := context.Background()
	w := engine.New(engine.Catalog()[0], 1)
	w.Lives = 1
	w.Score = 8
	w.Bombs = []engine.Bomb{{Pos: w.Hero.Pos, Left: 1}}
	b, _ := json.Marshal(models.Session{ID: "abc", Name: "foo", World: w, Last: time.Now().UnixMilli()})
	s.ExpectBegin()
	s.ExpectQuery("SELECT snapshot").WillReturnRows(sqlmock.NewRows([]string{"snapshot"}).AddRow(b))
	s.ExpectExec("UPDATE sessions").WillReturnResult(ok)
	s.ExpectExec("INSERT INTO outbox").WithArgs("abc-1-0", sqlmock.AnyArg()).WillReturnResult(ok)
	s.ExpectCommit()
	if !strings.Contains(request(t, m, "/api/game/abc/step", `{"Seq":1}`, 200), "lost") {
		t.Fatal("death missing")
	}
	e := models.Notice{ID: "abc-1-0", Name: "foo", Session: "abc", Topic: engine.Death, Score: 8, Final: true}
	b, _ = json.Marshal(e)
	s.ExpectQuery("SELECT body").WillReturnRows(sqlmock.NewRows([]string{"body"}).AddRow(b))
	s.ExpectExec("DELETE FROM outbox").WithArgs(e.ID).WillReturnResult(ok)
	c := &capture{}
	if err := producer.Flush(ctx, store, c); err != nil || c.msg.Topic != engine.Death || string(c.msg.Key) != "abc" {
		t.Fatal(err, c)
	}

	if err := cache.ZAdd(ctx, "leaderboard", redis.Z{Member: "foo", Score: 8}).Err(); err != nil {
		t.Fatal(err)
	}
	if got := request(t, m, "/api/game/leaderboard", "", 200); !strings.Contains(got, `"Score":8`) {
		t.Fatal(got)
	}
}

func TestSessionReadThrough(t *testing.T) {
	m, cache, _, mock := setup(t)
	ctx := context.Background()
	const key = "gamestate:abc"
	for _, tc := range []struct{ kind, status string }{
		{"missing", "MISS"}, {"corrupt", "MISS"}, {"stale", "MISS"}, {"hit", "HIT"}, {"unavailable", "BYPASS"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			w := engine.New(engine.Catalog()[0], 42)
			w.Score = 4
			snapshot := models.Session{ID: "abc", Name: "test", Level: "1", World: w}
			dbData, _ := json.Marshal(snapshot)
			cache.Del(ctx, key)
			mock.ExpectBegin()
			switch tc.kind {
			case "unavailable":
				cache.Close()
			case "corrupt":
				cache.Set(ctx, key, "{", 0)
			case "stale":
				w.Score = 10
				stale, _ := json.Marshal(snapshot)
				cache.Set(ctx, key, stale, 0)
				mock.ExpectExec(`UPDATE sessions .*AND snapshot=\$5::jsonb`).WillReturnResult(sqlmock.NewResult(0, 0))
			case "hit":
				cache.Set(ctx, key, dbData, 0)
			}
			if tc.kind != "hit" {
				mock.ExpectQuery("SELECT snapshot .*FOR UPDATE").WillReturnRows(sqlmock.NewRows([]string{"snapshot"}).AddRow(dbData))
			}
			mock.ExpectExec("UPDATE sessions").WillReturnResult(ok)
			mock.ExpectCommit()
			result := httptest.NewRecorder()
			m.ServeHTTP(result, httptest.NewRequest("POST", "/api/game/abc/step", strings.NewReader(`{"Seq":1}`)))
			if result.Code != 200 || result.Header().Get("X-Cache") != tc.status {
				t.Fatal(result.Code, result.Header())
			}
			var out models.Session
			if json.Unmarshal(result.Body.Bytes(), &out) != nil || out.World.Score != 4 || out.Seq != 1 {
				t.Fatal(result.Body.String())
			}
			if tc.kind != "unavailable" && cache.Get(ctx, key).Val() != strings.TrimSpace(result.Body.String()) {
				t.Fatal("mirror not refreshed")
			}
		})
	}
}

func TestLeaderboardFromSessions(t *testing.T) {
	m, cache, _, mock := setup(t)
	board := func(status string, want string) {
		t.Helper()
		res := httptest.NewRecorder()
		m.ServeHTTP(res, httptest.NewRequest("GET", "/api/game/leaderboard", nil))
		if res.Code != 200 || res.Header().Get("X-Cache") != status || strings.TrimSpace(res.Body.String()) != want {
			t.Fatal(res.Code, res.Header(), res.Body.String())
		}
	}
	const query = "SELECT player, MAX"
	const list = `[{"Score":8,"Member":"Лиса"}]`
	rows := func() *sqlmock.Rows { return sqlmock.NewRows([]string{"player", "best"}) }
	mock.ExpectQuery(query).WillReturnRows(rows())
	board("MISS", "[]")
	mock.ExpectQuery(query).WillReturnRows(rows().AddRow("Лиса", 8))
	board("MISS", list)
	board("HIT", list)
	cache.Close()
	mock.ExpectQuery(query).WillReturnRows(rows().AddRow("Лиса", 8))
	board("BYPASS", list)
	mock.ExpectQuery(query).WillReturnError(sql.ErrConnDone)
	request(t, m, "/api/game/leaderboard", "", 503)
}
