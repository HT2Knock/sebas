package main

import (
	"log"

	tea "charm.land/bubbletea/v2"
	"github.com/caarlos0/env/v11"
	_ "github.com/joho/godotenv/autoload"
)

func main() {
	var cfg config
	if err := env.Parse(&cfg); err != nil {
		log.Fatalf("config error: %v", err)
	}

	p := tea.NewProgram(initialModel(cfg))
	if _, err := p.Run(); err != nil {
		log.Fatalln("There has been an error: %w", err)
	}
}
