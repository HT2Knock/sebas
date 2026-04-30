# AGENTS.md

## Build & Development Commands

```bash
go build ./...          # Build all packages
go build -o sebas .     # Build binary
go run .                # Run the application
go vet ./...            # Run Go vet (static analysis)
go fmt ./...            # Format all Go source files
```

### Testing

```bash
go test ./...           # Run all tests
go test -v ./...        # Run all tests with verbose output
go test -run TestName ./...   # Run a single test by name pattern
go test -v -run TestName/file ./...  # Run a specific subtest
```

### Useful Commands

```bash
go mod tidy             # Clean up go.mod and go.sum
go mod verify           # Verify dependencies
```

## Project Structure

```
sebas/
├── main.go       # Entry point, program initialization
├── config.go     # Environment-based configuration struct
├── model.go      # Bubble Tea model (state, update logic)
├── view.go       # Bubble Tea view rendering
├── stream.go     # OpenAI Responses API streaming logic
├── events.go     # Stream event types and message structs
├── messages.go   # Message types and input builder
├── tools.go      # Tool definitions and registry
├── theme.go      # Lipgloss styles, color palette, layout constants
├── go.mod        # Module: github.com/T2Knock/sebas, Go 1.25
└── go.sum
```

## Dependencies

- `charm.land/bubbletea/v2` — TUI framework
- `charm.land/bubbles/v2` — TUI components (textinput, viewport, cursor)
- `charm.land/lipgloss/v2` — Style definitions
- `github.com/openai/openai-go/v3` — OpenAI Responses API
- `github.com/caarlos0/env/v11` — Struct tag env parsing
- `github.com/joho/godotenv` — `.env` file loading

## Naming Conventions

- **Files**: `snake_case.go` (e.g., `config.go`, `stream.go`, `tools.go`)
- **Types/Functions**: `camelCase` (unexported). All symbols are package-private since this is `package main` — no exported identifiers.
- **Constants**: `camelCase` (e.g., `eventTextDone`, `msgToolCall`, `maxToolRounds`, `colorBlue`)
- **Variables**: Short descriptive `camelCase` (e.g., `cfg`, `ch`, `evt`, `tc`)

## Code Style

- **Formatting**: Standard `gofmt`. Tabs for indentation, braces on same line, blank lines between functions.
- **Imports**: Standard library grouped first, third-party grouped second, separated by a blank line. Aliases used for short module names (e.g., `tea "charm.land/bubbletea/v2"`).
- **Types**: Use `iota` for enum-like constants, `type X string` for string enum types. Structs for all data — no bare maps/dicts. Anonymous structs acceptable for local scope.
- **Error handling**: Standard `if err != nil { return ..., fmt.Errorf(...) }` pattern. Wrap errors with `%w`. Fatal errors (`log.Fatalf`/`log.Fatalln`) only in `main()`. UI errors are surfaced as assistant messages with `fmt.Sprintf("Error: %v", err)`.
- **Concurrency**: Channel-based streaming. Long-running operations in goroutines communicate back to the Bubble Tea event loop via channels and `tea.Cmd` factories.

## Architecture Patterns

- **TUI**: Follows Bubble Tea `Model` interface (`Init()`, `Update(msg)`, `View()`). State changes driven by custom message types (`startStreamMsg`, `streamEventMsg`).
- **Configuration**: Environment variables parsed via struct tags with `github.com/caarlos0/env/v11`. `.env` loaded automatically via `godotenv/autoload`.
- **Streaming**: `runStream()` runs in a goroutine, sends `streamEvent` values to a channel. The Bubble Tea loop polls via `waitForStreamEvent()`.
- **Tool system**: Plugin-like registry mapping tool names to `(definition, runner)` pairs via `map[string]toolEntry`.
- **View**: Separated from model. `view.go` handles pure rendering; `model.go` handles state and update logic.
- **OpenAI API**: Uses OpenAI Responses API (v3) with streaming. Supports tool calls with a round limit (`maxToolRounds = 10`).

## Theme & Styling

- **Palette**: Tokyo Night (`colorBlue = "#7aa2f7"`, `colorGreen = "#9ece6a"`, `colorComment = "#565f89"`).
- **Layout constants**: Defined in `theme.go` (padding, offsets). Use these instead of hardcoding values.
- **Lipgloss styles**: Declared as package-level `var` using `lipgloss.NewStyle()` with method chaining.
- **Unicode symbols**: Constants defined in `theme.go` (`symProcessing`, `symGear`, `symArrow`, `symCursor`).
