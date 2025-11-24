package main

import (
	"log"

	"github.com/example/pulse/internal/config"
	"github.com/example/pulse/internal/ui"
)

func main() {
	cfg := config.Load()
	app := ui.NewApp(cfg)

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
