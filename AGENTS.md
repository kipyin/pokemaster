# Pokemaster

## Source of truth

Code, tests, configuration, and `go.mod` define current behavior and architecture. The latest explicit task defines the desired change. Keep documentation for facts the code cannot express.

## Coding standards

See `CODING_STANDARDS.md` when writing or reviewing code.

## UI design

Avoid extra subtitles, redundant borders, and explanatory copy. Let the map, layout, and a compact HUD explain themselves.

Never leak internal codenames, issue numbers, or debug labels in player-facing copy.

Stay readable at common terminal sizes, in a modern terminal and in the macOS built-in terminal.

## Issue tracker

Use GitHub Issues via `gh`, which infers the repository from the git remote. Keep issue titles, pull request titles, and pull request bodies in English.

## Checks

`gofmt -l .` lists files that differ from gofmt. `gofmt -w .` rewrites them. Also run `go test ./...`, `go test -race ./...`, `go vet ./...`, and `go build ./...`.

For a visible interface or renderer change, verify it in the target terminal. A terminal that does not support a graphics protocol must never receive a raw graphics control sequence.
