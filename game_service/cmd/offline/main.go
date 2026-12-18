//go:build js && wasm

package main

import (
	"encoding/json"
	"syscall/js"
	"vzorvi/game_service/internal/services/engine"
)

var w *engine.World

func invoke(_ js.Value, args []js.Value) any {
	var result any
	switch args[0].String() {
	case "levels":
		result = engine.Catalog()
	case "start":
		w = engine.New(engine.Catalog()[args[1].Int()-1], uint32(args[2].Int()))
		result = w
	case "step":
		w.Step(engine.Action{Dir: args[1].String(), Bomb: args[2].Bool()})
		result = w
	}
	b, _ := json.Marshal(result)
	return string(b)
}
func main() { js.Global().Set("arena", js.FuncOf(invoke)); select {} }
