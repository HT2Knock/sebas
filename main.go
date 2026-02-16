package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/caarlos0/env/v11"
	_ "github.com/joho/godotenv/autoload"
)

type config struct {
	APIKey  string `env:"OPENROUTER_API_KEY,required"`
	BaseURL string `env:"OPENROUTER_BASE_URL,required"`
	Model   string `env:"OPENROUTER_MODEL" envDefault:"anthropic/claude-haiku-4.5"`
}

func main() {
	var cfg config
	if err := env.Parse(&cfg); err != nil {
		log.Fatalf("config error: %v", err)
	}

	prompt := flag.String("p", "", "Prompt to send to LLM")
	flag.Parse()

	if *prompt == "" {
		log.Fatal("Usage: program -p 'your prompt'")
	}

	if err := run(context.Background(), cfg, *prompt); err != nil {
		fmt.Fprintf(os.Stderr, "runtime error: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, cfg config, prompt string) error {
	return RunAssitant(ctx, cfg, prompt)
}
