package main

import (
	"log"
	"os"
	"vzorvi/player_service/config"
	"vzorvi/player_service/internal/bootstrap"
)

func main() {
	cfg, err := config.LoadConfig(os.Getenv("CONFIG_PATH"))
	if err != nil {
		log.Fatal(err)
	}
	if err = bootstrap.Run(cfg); err != nil {
		log.Fatal(err)
	}
}
