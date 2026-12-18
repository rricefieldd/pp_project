package level_service_api

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"vzorvi/level_service/internal/services/levelService"
	"vzorvi/level_service/internal/storage/pgstorage"
	"vzorvi/level_service/internal/storage/redisstorage"
)

func TestCatalogCache(t *testing.T) {
	db, mock := mockDB(t)
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr(), MaxRetries: -1})
	defer client.Close()
	svc := levelService.Service{Store: pgstorage.Storage{DB: db}, Cache: redisstorage.Cache{Client: client}}
	mux := http.NewServeMux()
	(&API{Service: svc}).Routes(mux)
	read := func(status, title string) {
		t.Helper()
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", "/api/levels", nil))
		if w.Code != 200 || w.Header().Get("X-Cache") != status || !strings.Contains(w.Body.String(), title) {
			t.Fatal(w.Code, w.Header(), w.Body.String())
		}
	}
	expect := func(title string) {
		mock.ExpectQuery("SELECT id,title").WillReturnRows(sqlmock.NewRows([]string{"id", "title", "tiles"}).AddRow("1", title, `{"###","#P#","###"}`))
	}
	const key = levelService.CatalogKey
	expect("first")
	read("MISS", "first")
	if server.TTL(key) != levelService.TTL {
		t.Fatal("TTL", server.TTL(key))
	}
	read("HIT", "first") // no SQL expectation
	server.FastForward(levelService.TTL)
	expect("after-expiry")
	read("MISS", "after-expiry")
	for _, bad := range []string{"{", "null", "[{}]"} {
		if err := server.Set(key, bad); err != nil {
			t.Fatal(err)
		}
		expect("restored")
		read("MISS", "restored")
		read("HIT", "restored")
	}
	ctx := context.Background()
	mock.ExpectQuery("SELECT title").WithArgs("1").WillReturnRows(sqlmock.NewRows([]string{"title", "tiles"}).AddRow("first", `{"###","#P#","###"}`))
	for range 2 {
		a, err := svc.Get(ctx, "1")
		if err != nil || a.Title != "first" {
			t.Fatal(a, err)
		}
	}
	if server.TTL(levelService.LevelPrefix+"1") != levelService.TTL {
		t.Fatal("missing cached level")
	}
	mock.ExpectQuery("SELECT title").WillReturnError(sql.ErrNoRows)
	if _, err := svc.Get(ctx, "404"); err != sql.ErrNoRows || server.Exists(levelService.LevelPrefix+"404") {
		t.Fatal("error should not be cached", err)
	}
	server.Close()
	expect("fallback")
	read("BYPASS", "fallback")
}
