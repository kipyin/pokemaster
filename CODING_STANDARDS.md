# Coding standards

How to write and review code in this repo. `/code-review` reads this file.

## Names

Name the domain specifically. Keep ticket ids, planning labels, and other-repo names out of source.

`*_test.go` is a test. A shared test helper must not become part of the production API.

## Language

Documentation, identifiers, comments, CLI flags, error text, and test names are English. Join clauses with a colon, a period, or a hyphen.

Player-facing text lives only in the localization catalog. Never hardcode that copy in game logic, rendering, or interface code. Non-English strings in that catalog and in localization tests are data, not the voice of the code. Leave protocol literals unchanged.

## Comments

Use code, types, tests, and configuration to express behavior. Add a short plain comment only for an invariant, a terminal quirk, or a tradeoff the code cannot carry.

Skip an ADR unless a cross-module constraint cannot live in code. Delete a document that only restates the implementation.

## Design

1. Design each change as the final form. Do not add an unrequested abstraction or a compatibility shell.
2. Validate startup flags and required configuration explicitly. Fail fast before the TUI starts.

## Formatting

gofmt is the formatter. `gofmt -l .` must print nothing. After an edit, run `gofmt -w .` and `go vet ./...`.

## Architecture

Keep game simulation, localization, rendering, and the interface in separate layers with one-way dependencies. The game core and the localization layer must not depend on a terminal, a TUI, or a rendering library, so the simulation stays deterministically testable and portable across front ends.

The rendering layer consumes a read-only snapshot of game state and does not change it. Switching the renderer, switching language, or resizing the window must not change progress, state, or the random sequence.

Probe an advanced graphics protocol only on a supported direct terminal. Never emit a raw graphics escape sequence on an unsupported terminal or inside a multiplexer. A text map cell stays strict single-width. Measure and truncate multilingual HUD text by terminal display columns, not by bytes or runes.

## Correctness

- Fix the shared function once. Grep every caller of the function you touch.
- Encode a repeated invariant earlier, in a type, a constructor, or a parser. Prefer construction time or parse time over a later check.
- Correctness outranks implementation cost. Cut an extra abstraction. Never cut a safety rail, a bounds check, or a real state invariant.
- Fix a `go vet` failure, a race, a test failure, or a flake when you see it.

## Tests

Tests protect runtime invariants that the type system and parse-time gates cannot prove. Non-trivial logic keeps the smallest deterministic regression check. `go test ./...` covers deterministic logic and in-process checks. Checking a real terminal window by eye stays outside the default suite.

Treat render bounds, protocol silence on a non-graphics terminal, completeness of multilingual catalogs, display-column fit, and state stability across resize and switches as core invariants. Prefer a direct structural assertion over a brittle full-screen golden snapshot.
