package models

import "vzorvi/game_service/internal/services/engine"

type Session struct {
	ID, Name, Level string
	Seq             int
	World           *engine.World
	Last            int64
}
type Command struct {
	engine.Action
	Seq int
}
type Notice struct {
	ID, Name, Session, Topic string
	Score                    int
	Final                    bool
}
type Rank struct {
	Score  float64
	Member string
}
