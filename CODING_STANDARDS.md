# Coding standards

How to write and review code in this repo. `/code-review` reads this file.

## Names

Name the domain specifically: a town, a species, a renderer, a locale.

Keep ticket ids, planning labels, and other-repo names out of source. They belong in the issue tracker and in commit history.

`*_test.go` is a test. A shared test helper must not become part of the production API.

## Language

`README.md`, identifiers, comments, CLI flags, error text, and test names are English. Join clauses with a colon, a period, or a hyphen.

Player-facing text in both languages lives only in `internal/i18n`, in the `en` and `zh` catalogs. Never hardcode that copy in `internal/game`, `internal/render`, or `internal/ui`.

Chinese in `internal/i18n/chinese.go`, and in locale or column-width tests, is data, not the voice of the code. Leave escape sequences and protocol literals unchanged.

## Comments

Use code, types, tests, and configuration to express behavior. Add a short plain comment only for an invariant, a terminal quirk, or a tradeoff the code cannot carry.

Skip an ADR unless a cross-package constraint cannot live in code. Delete a document that only restates the implementation.

## Design

1. Design each change as the final form. Do not add an unrequested abstraction or a compatibility shell.
2. Reject a bad `--renderer`, `--lang`, or `--seed` at startup with exit code 2, before the TUI starts.

## Formatting

gofmt is the formatter. `gofmt -l .` must print nothing. After an edit, run `gofmt -w .` and `go vet ./...`.

## Architecture & terminal boundaries

`internal/i18n` imports only the Go standard library. `internal/game` imports only the standard library and `internal/i18n`. `TestGameAndI18nUseOnlyStandardLibrary` runs `go list -deps` and fails on any other import. Never add Bubble Tea, Lip Gloss, or another third-party module to either package.

`internal/render` reads an immutable `game.Snapshot` and returns an image or a cell grid. It does not change game state. `internal/ui` owns Bubble Tea v2, Lip Gloss v2, input, terminal detection, and resize.

`kitty`, `halfblock`, and `chars` draw that same snapshot. `auto` only picks one of them at startup. It is not a fourth renderer.

Use `tea.ImageProtocolAuto` only on a direct Ghostty or Kitty connection. Draw Half-Block until Kitty graphics negotiation finishes, so the map is never blank. When `TERM_PROGRAM=Apple_Terminal`, when the terminal is unknown, or under tmux, screen, or SSH, force `tea.ImageProtocolHalfBlocks`. Never probe and never emit `\x1b_G`. A hand-picked `kitty` mode on those terminals shows a clear fallback and stays on Half-Block.

A map cell is strict single-width ASCII, or the Half-Block glyph `▀`. Never place a wide character or emoji in a map cell. Measure and truncate bilingual HUD text with `ansi.StringWidth`. Never use a byte count or a rune count.

Store dialogue and combat text as a typed message ID plus numeric arguments on the snapshot. Switching language, switching renderer, or resizing must not change coordinates, dialogue progress, battle state, or the random sequence.

## Correctness

- Fix the shared function once. Grep every caller of the function you touch.
- Encode a repeated invariant earlier, in a type, a constructor, or a parser. Prefer construction time or parse time over a later check.
- Correctness outranks implementation cost. Cut an unrequested abstraction. Never cut a terminal safety rail, a bounds check, or a real state invariant.
- Fix a `go vet` failure, a race, a test failure, or a flake when you see it.

## Tests

Tests protect runtime invariants that types and parse-time gates cannot prove. Non-trivial logic keeps the smallest deterministic regression test that fails if the logic breaks. `go test ./...` covers that logic and in-process Bubble Tea or PTY checks. Checking a real terminal window by eye stays outside the default suite.

Frame bounds, Kitty-protocol silence, bilingual column width, and state stability are core invariants in this repo. Test them. A frame must not overflow its viewport. A non-Kitty terminal must emit zero `\x1b_G` sequences. Both language catalogs must be complete. A narrow HUD must stay intact. Resize, a renderer switch, and a language switch must leave coordinates, dialogue, battle state, and the random sequence unchanged. Prefer a structural assertion over a brittle full-screen golden snapshot.
