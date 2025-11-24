package ui

import (
	"fmt"

	"github.com/example/pulse/internal/config"
)

// App wraps the TUI program. Bubble Tea wiring will land here later.
type App struct {
	cfg config.Config
}

func NewApp(cfg config.Config) *App {
	return &App{cfg: cfg}
}

func (a *App) Run() error {
	fmt.Println("Pulse dashboard is not implemented yet.")
	return nil
}
