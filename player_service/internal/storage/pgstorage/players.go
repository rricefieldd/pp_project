package pgstorage

import (
	"context"
	"database/sql"
	_ "github.com/lib/pq"
	"vzorvi/player_service/internal/models"
)

const Schema = `
 CREATE TABLE IF NOT EXISTS players(name text PRIMARY KEY, best int DEFAULT 0, kills int DEFAULT 0, wins int DEFAULT 0, deaths int DEFAULT 0);
 CREATE TABLE IF NOT EXISTS processed(id text PRIMARY KEY);`

type Storage struct{ DB *sql.DB }

func (s Storage) Get(ctx context.Context, name string) (models.Player, error) {
	p := models.Player{Name: name}
	err := s.DB.QueryRowContext(ctx, "SELECT best,kills,wins,deaths FROM players WHERE name=$1", name).Scan(&p.Best, &p.Kills, &p.Wins, &p.Deaths)
	return p, err
}
func (s Storage) Register(ctx context.Context, name string) error {
	_, err := s.DB.ExecContext(ctx, "INSERT INTO players(name) VALUES($1) ON CONFLICT DO NOTHING", name)
	return err
}
func (s Storage) Record(ctx context.Context, e models.Notice) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, "INSERT INTO processed VALUES($1) ON CONFLICT DO NOTHING", e.ID)
	if err != nil {
		return err
	}
	if count, _ := result.RowsAffected(); count == 1 {
		score := 0
		if e.Final {
			score = e.Score
		}
		_, err = tx.ExecContext(ctx, `UPDATE players SET best=greatest(best,$1),kills=kills+($2='monster.defeated')::int,wins=wins+($2='level.completed')::int,deaths=deaths+($2='player.died')::int WHERE name=$3`, score, e.Topic, e.Name)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}
