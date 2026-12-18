package models

const (
	Monster   = "monster.defeated"
	Completed = "level.completed"
	Death     = "player.died"
)

type Player struct {
	Name   string `json:"name"`
	Best   int32  `json:"best,omitempty"`
	Kills  int32  `json:"kills,omitempty"`
	Wins   int32  `json:"wins,omitempty"`
	Deaths int32  `json:"deaths,omitempty"`
}
type Notice struct {
	ID, Name, Session, Topic string
	Score                    int
	Final                    bool
}
