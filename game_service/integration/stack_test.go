package integration

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	"net/http"
	"os"
	"testing"
	"time"
	"vzorvi/game_service/internal/models"
	"vzorvi/game_service/internal/services/engine"
)

// TestStack runs against three separately built services and isolated infrastructure.
func TestStack(t *testing.T) {
	if os.Getenv("RUN_STACK_TEST") != "1" {
		t.Skip("run make integration with isolated infrastructure")
	}
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	conn, err := kafka.DialContext(ctx, "tcp", os.Getenv("TEST_KAFKA"))
	check(err)
	for _, topic := range []string{engine.Completed, engine.Death, engine.Monster} {
		check(conn.CreateTopics(kafka.TopicConfig{Topic: topic, NumPartitions: 1, ReplicationFactor: 1}))
	}
	conn.Close()
	cache := redis.NewClient(&redis.Options{Addr: os.Getenv("TEST_REDIS")})
	defer cache.Close()
	db, err := sql.Open("postgres", os.Getenv("TEST_GAME_DB"))
	check(err)
	defer db.Close()
	player := "http://127.0.0.1:38082"
	game := "http://127.0.0.1:38080"
	level := "http://127.0.0.1:38081"
	client := http.Client{Timeout: 6 * time.Second}
	for _, addr := range []string{player, level, game} {
		for {
			res, err := client.Get(addr + "/health")
			if err == nil {
				res.Body.Close()
				if res.StatusCode == 200 {
					break
				}
			}
			if ctx.Err() != nil {
				t.Fatal("startup timeout", addr)
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	request := func(url string, in string, out any) string {
		t.Helper()
		method := "GET"
		if in != "" {
			method = "POST"
		}
		req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewBufferString(in))
		check(err)
		res, err := client.Do(req)
		check(err)
		defer res.Body.Close()
		if res.StatusCode != 200 {
			t.Fatal(url, res.Status)
		}
		check(json.NewDecoder(res.Body).Decode(out))
		return res.Header.Get("X-Cache")
	}
	name := fmt.Sprintf("T%d", time.Now().UnixNano()%1000000000)
	in := fmt.Sprintf(`{"Name":"%s","Level":"1"}`, name)
	var user struct{ Wins, Deaths, Kills, Best int }
	request(player+"/api/players", in, &user)
	var arenas []engine.Level
	check(cache.Del(ctx, "levels:list", "levels:id:1").Err())
	for _, want := range []string{"MISS", "HIT"} {
		if got := request(level+"/api/levels", "", &arenas); got != want {
			t.Fatalf("catalog: got %q want %q", got, want)
		}
	}
	if len(arenas) != 3 {
		t.Fatal(arenas)
	}
	var s models.Session
	request(game+"/api/game/start", in, &s)
	if cache.TTL(ctx, "levels:id:1").Val() <= 0 {
		t.Fatal("missing gRPC level cache")
	}
	step := game + "/api/game/" + s.ID + "/step"
	for i, want := range []string{"HIT", "MISS", "HIT"} {
		if i == 1 {
			check(cache.Del(ctx, "gamestate:"+s.ID).Err())
		}
		if got := request(step, fmt.Sprintf(`{"Seq":%d}`, i+1), &s); got != want || s.Seq != i+1 {
			t.Fatalf("turn %d: got %q want %q, seq %d", i+1, got, want, s.Seq)
		}
	}
	// Only the test fixture changes the saved snapshot. A single tick emits all three events.
	s.World.Score = 11
	s.World.Enemies = []engine.Actor{{ID: 1, Pos: engine.Pos{X: 2, Y: 1}}}
	s.World.Bombs = []engine.Bomb{{Pos: s.World.Hero.Pos, Left: 1}}
	b, _ := json.Marshal(s)
	_, err = db.ExecContext(ctx, "UPDATE sessions SET snapshot=$1 WHERE id=$2", string(b), s.ID)
	check(err)
	var result models.Session
	if got := request(step, `{"Seq":4}`, &result); got != "MISS" {
		t.Fatal("stale game state", got)
	}
	if result.World.Status != "won" {
		t.Fatal(result)
	}
	stored, err := cache.Get(ctx, "gamestate:"+s.ID).Bytes()
	check(err)
	b, _ = json.Marshal(result)
	if !bytes.Equal(b, stored) {
		t.Fatal("gamestate mismatch")
	}
	for ctx.Err() == nil {
		request(player+"/api/players", in, &user)
		if user.Wins == 1 && user.Deaths == 1 && user.Kills == 1 && user.Best == 11 && cache.ZScore(ctx, "leaderboard", name).Val() == 11 {
			var top []models.Rank
			check(cache.Del(ctx, "leaderboard").Err())
			for _, want := range []string{"MISS", "HIT"} {
				if got := request(game+"/api/game/leaderboard", "", &top); got != want {
					t.Fatalf("board: got %q want %q", got, want)
				}
			}
			if len(top) == 0 || top[0].Score < 11 {
				t.Fatal(top)
			}
			t.Log(user, top)
			return
		}
		time.Sleep(250 * time.Millisecond)
	}
	t.Fatal("no final leaderboard update")
}
