package level_service_api

import (
	"context"
	"database/sql"
	"github.com/DATA-DOG/go-sqlmock"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"vzorvi/level_service/internal/models"
	"vzorvi/level_service/internal/pb/levels_api"
	"vzorvi/level_service/internal/services/levelService"
	"vzorvi/level_service/internal/storage/pgstorage"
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

func TestLevels(t *testing.T) {
	db, s := mockDB(t)
	svc := levelService.Service{Store: pgstorage.Storage{DB: db}}
	ctx := context.Background()
	maps := models.Catalog()
	if len(maps) != 3 {
		t.Fatal(maps)
	}
	for _, a := range maps {
		if len(a.Rows) != 15 || len(a.Rows[0]) != 15 {
			t.Fatal(a)
		}
		s.ExpectExec("INSERT INTO levels").WillReturnResult(ok)
	}
	if err := svc.Seed(ctx); err != nil {
		t.Fatal(err)
	}
	handler := &API{Service: svc}
	m := http.NewServeMux()
	handler.Routes(m)
	srv := grpc.NewServer()
	levels_api.RegisterLevelsServer(srv, handler)
	client := levels_api.NewLevelsClient(dial(t, srv))
	grid := `{"#####","#P.E#","#####"}`
	s.ExpectQuery("SELECT id,title").WillReturnRows(sqlmock.NewRows([]string{"id", "title", "tiles"}).AddRow("1", "test", grid))
	if !strings.Contains(request(t, m, "/api/levels", "", 200), "#P.E#") {
		t.Fatal("map")
	}
	s.ExpectQuery("SELECT title").WithArgs("1").WillReturnRows(sqlmock.NewRows([]string{"title", "tiles"}).AddRow("test", grid))
	a, err := client.Get(ctx, &levels_api.LevelKey{Id: "1"})
	if err != nil || len(a.Rows) != 3 || a.Title != "test" {
		t.Fatal(a, err)
	}
	s.ExpectQuery("SELECT title").WillReturnError(sql.ErrNoRows)
	if _, err = client.Get(ctx, &levels_api.LevelKey{Id: "2"}); err == nil {
		t.Fatal("unknown level")
	}
	s.ExpectQuery("SELECT id,title").WillReturnError(sql.ErrConnDone)
	request(t, m, "/api/levels", "", 503)
	s.ExpectExec("INSERT INTO levels").WillReturnError(sql.ErrConnDone)
	if err = svc.Seed(ctx); err == nil {
		t.Fatal("seed error")
	}
}
