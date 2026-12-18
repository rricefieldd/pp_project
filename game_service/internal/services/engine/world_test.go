package engine

import (
	"reflect"
	"testing"
)

func tiny() *World {
	return New(Level{Rows: []string{"#######", "#P...E#", "#.#.#.#", "#.....#", "#######"}}, 42)
}
func TestCatalog(t *testing.T) {
	for i, l := range Catalog() {
		w := New(l, 123)
		if len(w.Rows) != 15 || len(w.Enemies) != 3+i || w.Hero.Pos != (Pos{1, 1}) || len(w.Coins) != 8 {
			t.Fatal(w)
		}
		for n, p := range w.Coins {
			if !w.open(p) || w.occupied(p) || has(w.Coins[:n], p) {
				t.Fatal(p)
			}
		}
		if !reflect.DeepEqual(w, New(l, 123)) {
			t.Fatal("non-deterministic seed")
		}
		for _, row := range w.Rows {
			if len(row) != 15 {
				t.Fatal(row)
			}
		}
	}
}
func TestMoveAndScore(t *testing.T) {
	w := tiny()
	w.Coins = []Pos{{2, 1}}
	w.Step(Action{Dir: "up"})
	if w.Hero.Y != 1 {
		t.Fatal("passed wall")
	}
	w.Step(Action{Dir: "right", Bomb: true})
	if w.Score != 1 || len(w.Coins) != 0 || len(w.Bombs) != 1 || w.Bombs[0].X != 1 {
		t.Fatal(w)
	}
	w.Step(Action{Dir: "left", Bomb: true})
	if w.Hero.X != 2 || len(w.Bombs) != 1 {
		t.Fatal("reentered bomb")
	}
	w.Tick = 19
	w.Step(Action{})
	if len(w.Coins) != 1 {
		t.Fatal("expected new coin")
	}
}
func TestBlastAndChain(t *testing.T) {
	w := tiny()
	put(w.Rows, Pos{2, 1}, '+')
	w.Bombs = []Bomb{{Pos{1, 1}, 0, 1}, {Pos{3, 1}, 1, 15}}
	w.explode()
	if len(w.Bombs) != 1 || w.tile(Pos{2, 1}) != '.' || has(w.Fire, Pos{3, 1}) || has(w.Fire, Pos{0, 1}) {
		t.Fatal(w)
	}
	w.Bombs = append(w.Bombs, Bomb{Pos{1, 1}, 0, 1})
	w.explode()
	if len(w.Bombs) != 0 || !has(w.Fire, Pos{5, 1}) || has(w.Fire, Pos{2, 2}) {
		t.Fatal(w)
	}
}
func TestWinAndLoss(t *testing.T) {
	w := tiny()
	w.Bombs = []Bomb{{Pos{4, 1}, 0, 1}}
	if got := w.Step(Action{}); w.Status != "won" || !reflect.DeepEqual(got, []Event{{Monster, 0}, {Completed, 0}}) {
		t.Fatal(w, got)
	}
	if w.Step(Action{Dir: "right"}) != nil || w.Tick != 1 {
		t.Fatal("advanced after win")
	}
	w = tiny()
	hit := func() []Event { w.Bombs = []Bomb{{Pos{1, 1}, 1, 1}}; return w.Step(Action{}) }
	if got := hit(); len(got) != 1 || got[0].Topic != Death || w.Lives != 2 {
		t.Fatal(got)
	}
	if len(hit()) != 0 || w.Lives != 2 {
		t.Fatal("shield ignored")
	}
	w.Shield = 0
	w.Lives = 1
	hit()
	if w.Status != "lost" {
		t.Fatal(w)
	}
}
func TestEnemyEscape(t *testing.T) {
	w := tiny()
	a := &w.Enemies[0]
	a.X = 3
	w.think(a)
	if len(w.Bombs) != 1 || w.Bombs[0].Owner != a.ID {
		t.Fatal(w)
	}
	for range 2 {
		w.think(a)
	}
	if has(w.danger(), a.Pos) {
		t.Fatal("enemy failed to find cover")
	}
}
func TestSimulation(t *testing.T) {
	for _, l := range Catalog() {
		for seed := 1; seed < 12; seed++ {
			w := New(l, uint32(seed))
			for tick := 0; tick < 450 && w.Status == "playing"; tick++ {
				w.Step(Action{dirs[(tick/3+seed)%4], tick%21 == 0})
				seen := map[Pos]bool{w.Hero.Pos: true}
				for _, a := range w.Enemies {
					if w.tile(a.Pos) != '.' || seen[a.Pos] {
						t.Fatal(seed, tick, a)
					}
					seen[a.Pos] = true
				}
				if w.Lives < 0 || len(w.Coins) > 9 {
					t.Fatal(w)
				}
			}
		}
	}
}
