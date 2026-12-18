package pgstorage

import (
	"context"
	"database/sql"
	"github.com/lib/pq"
	"vzorvi/level_service/internal/models"
)

const Schema = "CREATE TABLE IF NOT EXISTS levels(id text PRIMARY KEY, title text NOT NULL, tiles text[] NOT NULL)"

type Storage struct{ DB *sql.DB }

func (s Storage) Insert(ctx context.Context, a models.Level) error {
	_, err := s.DB.ExecContext(ctx, "INSERT INTO levels VALUES($1,$2,$3) ON CONFLICT DO NOTHING", a.ID, a.Title, pq.Array(a.Rows))
	return err
}
func (s Storage) Get(ctx context.Context, id string) (models.Level, error) {
	a := models.Level{ID: id}
	err := s.DB.QueryRowContext(ctx, "SELECT title,tiles FROM levels WHERE id=$1", id).Scan(&a.Title, pq.Array(&a.Rows))
	return a, err
}
func (s Storage) List(ctx context.Context) ([]models.Level, error) {
	rows, err := s.DB.QueryContext(ctx, "SELECT id,title,tiles FROM levels ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []models.Level{}
	for rows.Next() {
		var a models.Level
		if err := rows.Scan(&a.ID, &a.Title, pq.Array(&a.Rows)); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}
