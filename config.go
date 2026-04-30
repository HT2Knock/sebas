package main

type config struct {
	APIKey  string `env:"OPENROUTER_API_KEY,required"`
	BaseURL string `env:"OPENROUTER_BASE_URL,required"`
	Model   string `env:"OPENROUTER_MODEL" envDefault:"anthropic/claude-haiku-4.5"`
}
