package models

import (
	_ "embed"
	"encoding/json"
)

type Level struct {
	ID    string
	Title string
	Rows  []string
}

//go:embed arenas.json
var maps []byte

func Catalog() []Level {
	var levels []Level
	if err := json.Unmarshal(maps, &levels); err != nil {
		panic(err)
	}
	return levels
}
