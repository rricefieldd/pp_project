package engine

import (
	_ "embed"
	"encoding/json"
)

//go:embed arenas.json
var maps []byte

func Catalog() []Level {
	var levels []Level
	if err := json.Unmarshal(maps, &levels); err != nil {
		panic(err)
	}
	return levels
}
