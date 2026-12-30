# Pokemaster

## Source of truth

Code, tests, configuration, and `go.mod` define current behavior and architecture. The latest explicit task defines the desired change. Keep documentation for facts the code cannot express.

## Coding standards

See `CODING_STANDARDS.md` when writing or reviewing code.

## Terminal UI design

Avoid extra subtitles, redundant borders, and explanatory copy. Let the map, spatial layout, and compact HUD explain themselves.

Never leak internal package names, issue numbers, or debug codenames in player-facing copy or fallback notices.

Stay readable in Ghostty and macOS Terminal.app at 80×24 and at a narrow 60×20. Below 40×14, show a clear prompt to enlarge the window.

## Issue tracker

Use GitHub Issues via `gh`, which infers the repository from the git remote. Keep issue titles, pull request titles, and pull request bodies in English.

## Checks

- `gofmt -l .` lists files that differ from gofmt. `gofmt -w .` rewrites them.
- `go test ./...`
- `go test -race ./...`
- `go vet ./...`
- `go test -count=10 ./internal/ui`
- `go build -o bin/pokemaster ./cmd/pokemaster` (`bin/` is ignored)

For a visible TUI or renderer change, confirm Ghostty and macOS Terminal.app. A non-Kitty terminal, tmux, or SSH must never emit `\x1b_G`.
