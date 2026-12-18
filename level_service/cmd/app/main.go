package main

import (
	"log"
	"os"
	"vzorvi/level_service/config"
	"vzorvi/level_service/internal/bootstrap"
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
