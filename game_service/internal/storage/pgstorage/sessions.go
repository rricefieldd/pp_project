package pgstorage

import (
	"context"
	"database/sql"
	"encoding/json"
	_ "github.com/lib/pq"
	"vzorvi/game_service/internal/models"
)

const Schema = `
 CREATE TABLE IF NOT EXISTS sessions(id text PRIMARY KEY, player text NOT NULL, level text NOT NULL, snapshot jsonb NOT NULL, score int DEFAULT 0, status text DEFAULT 'playing', updated timestamptz NOT NULL DEFAULT now());
 CREATE TABLE IF NOT EXISTS outbox(id text PRIMARY KEY, body jsonb NOT NULL, created timestamptz DEFAULT now());`

type Storage struct{ DB *sql.DB }

func (s Storage) Create(ctx context.Context, m models.Session) error {
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	_, err = s.DB.ExecContext(ctx, "INSERT INTO sessions(id,player,level,snapshot) VALUES($1,$2,$3,$4)", m.ID, m.Name, m.Level, string(b))
	return err
}

// Update accepts a cache hit only when the previous JSONB snapshot still matches.
// Both paths commit the turn and the outbox in a single transaction.
func (s Storage) Update(ctx context.Context, id string, cached *models.Session, advance func(*models.Session) ([]models.Notice, bool)) (models.Session, bool, error) {
	var current models.Session
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return current, false, err
	}
	defer tx.Rollback()
	if cached != nil {
		before, err := json.Marshal(cached)
		if err != nil {
			return current, false, err
		}
		if notices, changed := advance(cached); changed {
			updated, err := save(ctx, tx, *cached, notices, before)
			if err != nil {
				return current, false, err
			}
			if updated {
				return *cached, true, tx.Commit()
			}
		}
	}
	// The key expired, the command was repeated, or another turn won the race.
	var raw []byte
	err = tx.QueryRowContext(ctx, "SELECT snapshot FROM sessions WHERE id=$1 FOR UPDATE", id).Scan(&raw)
	if err != nil {
		return current, false, err
	}
	if err = json.Unmarshal(raw, &current); err != nil {
		return current, false, err
	}
	notices, changed := advance(&current)
	if !changed {
		return current, false, nil
	}
	ok, err := save(ctx, tx, current, notices, nil)
	if err != nil {
		return current, false, err
	}
	if !ok {
		return current, false, sql.ErrNoRows
	}
	return current, false, tx.Commit()
}

func save(ctx context.Context, tx *sql.Tx, m models.Session, events []models.Notice, previous []byte) (bool, error) {
	b, err := json.Marshal(m)
	if err != nil {
		return false, err
	}
	query := "UPDATE sessions SET snapshot=$1,score=$2,status=$3,updated=now() WHERE id=$4"
	args := []any{string(b), m.World.Score, m.World.Status, m.ID}
	if previous != nil {
		query += " AND snapshot=$5::jsonb"
		args = append(args, string(previous))
	}
	result, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		return false, err
	}
	count, err := result.RowsAffected()
	if err != nil || count != 1 {
		return false, err
	}
	for _, n := range events {
		data, err := json.Marshal(n)
		if err != nil {
			return false, err
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO outbox(id,body) VALUES($1,$2)", n.ID, string(data)); err != nil {
			return false, err
		}
	}
	return true, nil
}

func (s Storage) Next(ctx context.Context) ([]byte, error) {
	var b []byte
	err := s.DB.QueryRowContext(ctx, "SELECT body FROM outbox ORDER BY created,id LIMIT 1").Scan(&b)
	return b, err
}
func (s Storage) Ack(ctx context.Context, id string) error {
	_, err := s.DB.ExecContext(ctx, "DELETE FROM outbox WHERE id=$1", id)
	return err
}

// Top rebuilds the public ranking from finished sessions. Redis breaks ties
// in reverse byte order, so PostgreSQL must use the same collation.
func (s Storage) Top(ctx context.Context) ([]models.Rank, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT player, MAX(score) AS best FROM sessions
 WHERE status IN ('won','lost') GROUP BY player
 ORDER BY best DESC, player COLLATE "C" DESC LIMIT 10`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]models.Rank, 0, 10)
	for rows.Next() {
		var r models.Rank
		if err := rows.Scan(&r.Member, &r.Score); err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	return list, rows.Err()
}
