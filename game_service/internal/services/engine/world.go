// Package engine contains the entire simulation. One tick is 125 ms.
package engine

type Level struct {
	ID    string
	Title string
	Rows  []string
}
type Pos struct{ X, Y int }
type Actor struct {
	Pos
	ID  int
	Dir string
}
type Bomb struct {
	Pos
	Owner, Left int
}
type World struct {
	Rows                       []string
	Hero                       Actor
	Enemies                    []Actor
	Coins                      []Pos
	Bombs                      []Bomb
	Fire                       []Pos
	Tick, Shield, Lives, Score int
	Status                     string
	Seed                       uint32
}
type Action struct {
	Dir  string
	Bomb bool
}
type Event struct {
	Topic string
	Score int
}

const (
	Monster   = "monster.defeated"
	Completed = "level.completed"
	Death     = "player.died"
)

var dirs = []string{"up", "right", "down", "left"}
var vectors = map[string]Pos{"up": {0, -1}, "right": {1, 0}, "down": {0, 1}, "left": {-1, 0}}

func (p Pos) add(v Pos) Pos { return Pos{p.X + v.X, p.Y + v.Y} }

func put(rows []string, p Pos, b byte) {
	r := []byte(rows[p.Y])
	r[p.X] = b
	rows[p.Y] = string(r)
}
func New(l Level, Seed uint32) *World {
	w := &World{Rows: append([]string{}, l.Rows...), Seed: Seed | 1, Lives: 3, Status: "playing", Coins: []Pos{}, Enemies: []Actor{}, Fire: []Pos{}, Bombs: []Bomb{}}
	for y, r := range w.Rows {
		for x, c := range r {
			p := Pos{x, y}
			switch c {
			case 'P':
				w.Hero = Actor{p, 0, "down"}
			case 'E':
				w.Enemies = append(w.Enemies, Actor{p, len(w.Enemies) + 1, "down"})
			default:
				continue
			}
			put(w.Rows, p, '.')
		}
	}
	for range 8 {
		w.coin()
	}
	return w
}
func (w *World) random(n int) int {
	w.Seed ^= w.Seed << 13
	w.Seed ^= w.Seed >> 17
	w.Seed ^= w.Seed << 5
	return int(w.Seed % uint32(n))
}
func (w *World) tile(p Pos) byte {
	if p.Y < 0 || p.Y >= len(w.Rows) || p.X < 0 || p.X >= len(w.Rows[p.Y]) {
		return '#'
	}
	return w.Rows[p.Y][p.X]
}
func has(a []Pos, p Pos) bool {
	for _, v := range a {
		if p == v {
			return true
		}
	}
	return false
}
func (w *World) open(p Pos) bool {
	if w.tile(p) != '.' {
		return false
	}
	for _, b := range w.Bombs {
		if b.Pos == p {
			return false
		}
	}
	return true
}
func (w *World) occupied(p Pos) bool {
	for _, e := range w.Enemies {
		if e.Pos == p {
			return true
		}
	}
	return w.Hero.Pos == p
}
func (w *World) coin() {
	var free []Pos
	for y, row := range w.Rows {
		for x := range row {
			p := Pos{x, y}
			if w.open(p) && !has(w.Coins, p) && !w.occupied(p) && !has(w.Fire, p) {
				free = append(free, p)
			}
		}
	}
	if len(free) > 0 {
		w.Coins = append(w.Coins, free[w.random(len(free))])
	}
}
func (w *World) plant(a Actor) bool {
	if !w.open(a.Pos) {
		return false
	}
	for _, b := range w.Bombs {
		if b.Owner == a.ID {
			return false
		}
	}
	w.Bombs = append(w.Bombs, Bomb{a.Pos, a.ID, 18})
	return true
}

// A brick absorbs the ray. Resolve all chain reactions against the same map.
func (w *World) blast(p Pos) []Pos {
	out := []Pos{p}
	for _, d := range dirs {
		q := p
		for range 2 {
			q = q.add(vectors[d])
			if w.tile(q) == '#' {
				break
			}
			out = append(out, q)
			if w.tile(q) == '+' {
				break
			}
		}
	}
	return out
}
func (w *World) explode() {
	w.Fire = w.Fire[:0]
	for i := range w.Bombs {
		w.Bombs[i].Left--
	}
	for {
		more := false
		for i, b := range w.Bombs {
			if b.Left < 0 || (b.Left > 0 && !has(w.Fire, b.Pos)) {
				continue
			}
			w.Fire = append(w.Fire, w.blast(b.Pos)...)
			w.Bombs[i].Left = -1
			more = true
		}
		if !more {
			break
		}
	}
	live := w.Bombs[:0]
	for _, b := range w.Bombs {
		if b.Left > 0 {
			live = append(live, b)
		}
	}
	w.Bombs = live
	for _, p := range w.Fire {
		if w.tile(p) == '+' {
			put(w.Rows, p, '.')
		}
	}
}
func (w *World) danger() []Pos {
	var danger []Pos
	for _, b := range w.Bombs {
		// Enemies recognize their own fuses immediately. A player's trap
		// only draws their attention in the last half-second.
		if b.Owner == 0 && b.Left > 4 {
			continue
		}
		danger = append(danger, w.blast(b.Pos)...)
	}
	return danger
}

// Find the first step to safety or to a position from which the hero can be hit.
func (w *World) route(a Actor, danger []Pos, flee bool) string {
	type path struct {
		p     Pos
		first string
	}
	queue := []path{{a.Pos, ""}}
	seen := map[Pos]bool{a.Pos: true}
	offset := w.random(4)
	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]
		if v.first != "" && ((flee && !has(danger, v.p)) || (!flee && has(w.blast(v.p), w.Hero.Pos))) {
			return v.first
		}
		for i := range 4 {
			d := dirs[(offset+i)%4]
			p := v.p.add(vectors[d])
			if seen[p] || !w.open(p) || w.occupied(p) || (!flee && has(danger, p)) {
				continue
			}
			seen[p] = true
			first := v.first
			if first == "" {
				first = d
			}
			queue = append(queue, path{p, first})
		}
	}
	return ""
}
func (w *World) think(a *Actor) {
	danger := w.danger()
	flee := has(danger, a.Pos)
	near := has(w.blast(a.Pos), w.Hero.Pos)
	d := w.route(*a, danger, flee)
	if !flee {
		brick := false
		for _, p := range w.blast(a.Pos) {
			if w.tile(p) == '+' {
				brick = true
			}
		}
		if (near || brick && (d == "" || w.random(8) == 0)) && w.plant(*a) {
			danger = w.danger()
			d = w.route(*a, danger, true)
			if d == "" {
				w.Bombs = w.Bombs[:len(w.Bombs)-1]
			} else {
				flee = true
			}
		}
	}
	if !flee && (d == "" || w.random(4) == 0) {
		start := w.random(4)
		for i := range 4 {
			choice := dirs[(start+i)%4]
			p := a.Pos.add(vectors[choice])
			if w.open(p) && !w.occupied(p) && !has(danger, p) {
				d = choice
				break
			}
		}
	}
	if d != "" {
		a.Pos = a.Pos.add(vectors[d])
		a.Dir = d
	}
}
func (w *World) Step(input Action) []Event {
	if w.Status != "playing" {
		return nil
	}
	w.Tick++
	if w.Shield > 0 {
		w.Shield--
	}
	if input.Bomb {
		w.plant(w.Hero)
	}
	if v, ok := vectors[input.Dir]; ok {
		w.Hero.Dir = input.Dir
		if p := w.Hero.Pos.add(v); w.open(p) && !w.occupied(p) {
			w.Hero.Pos = p
		}
	}
	for i, c := range w.Coins {
		if c == w.Hero.Pos {
			w.Score++
			w.Coins = append(w.Coins[:i], w.Coins[i+1:]...)
			break
		}
	}
	if w.Tick%20 == 0 && len(w.Coins) < 9 {
		w.coin()
	}
	if w.Tick%4 == 0 {
		for i := range w.Enemies {
			w.think(&w.Enemies[i])
		}
	}
	w.explode()
	var events []Event
	alive := w.Enemies[:0]
	for _, e := range w.Enemies {
		if has(w.Fire, e.Pos) {
			events = append(events, Event{Monster, w.Score})
		} else {
			alive = append(alive, e)
		}
	}
	w.Enemies = alive
	if w.Shield == 0 && has(w.Fire, w.Hero.Pos) {
		w.Lives--
		w.Shield = 20
		events = append(events, Event{Death, w.Score})
	}
	if w.Lives == 0 {
		w.Status = "lost"
	} else if len(alive) == 0 {
		w.Status = "won"
		events = append(events, Event{Completed, w.Score})
	}
	return events
}
