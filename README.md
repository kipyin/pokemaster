# Pokemaster

Pokemaster is a playable terminal RPG prototype with three interchangeable renderers.
Explore Mossbrook Town with Twinkle, cross the creek, and look for Budnut, Wickmoth and Bubbleray in the tall grass.
The game draws every tile and portrait in Go, so you only need the executable to play.

## Build and play

Use Go 1.26 or later and a UTF-8 terminal.
Start at 80×24 for a comfortable view.
The HUD switches to shorter key hints as the window narrows.
Below 40×14, the game asks you to enlarge the window.

```sh
go build -o bin/pokemaster ./cmd/pokemaster
./bin/pokemaster --renderer auto --lang en --seed 3
```

| Flag | Default | Effect |
| --- | --- | --- |
| `--renderer auto\|kitty\|halfblock\|chars` | `auto` | Choose the initial renderer. Auto checks for Kitty graphics on a direct Ghostty or Kitty connection and starts in Half-Block elsewhere. |
| `--seed <integer>` | Current time | Repeat the sequence of encounters, species, HP and damage rolls for the same moves. |
| `--lang auto\|en\|zh` | `auto` | Choose English or Simplified Chinese. Auto checks `LC_ALL`, `LC_MESSAGES` and `LANG` in order. If the first nonempty value starts with `zh`, the game uses Chinese. Otherwise it uses English. |

## Controls

| Keys | Action |
| --- | --- |
| WASD or arrow keys | Walk one tile. A blocked step can still turn you. Steps and turns are spaced at least 95 ms apart. |
| Space, Enter or E | Talk to the person or read the sign in front of you, close a message, or confirm a battle action. |
| A, W, Left or Up | Select **Attack** in battle. |
| D, S, Right or Down | Select **Run** in battle. |
| 1 / 2 / 3 | Switch to Kitty, Half-Block or Chars, including during dialogue and battles. |
| L or l | Switch languages immediately, even while reading a message or choosing an action. |
| Q or Ctrl+C | Quit and restore the terminal. |

## Try a repeatable encounter

1. Start with `--seed 3` at `(17,13)`. Walk south three times. A wild Bubbleray with 16 HP appears at `(17,16)`.
2. Press **1**, **2** and **3** to compare the same battle. Press **Space** to attack, then **L** to read the same damage report in the other language.
3. Press **D** and **Space** to run, or attack once more to win. You stay at `(17,16)`. Press **Space** to resume walking. A defeat leaves Twinkle with 1 HP.
4. Walk north five times to enter the red house, then three more times to face Ahe. Press **E** to heal and **E** again to close the dialogue. Walk south four times to leave via the yellow mat. You return to `(17,12)`, between Xiaoman and the sign.

For a quiet walk, restart with `--seed 1` and take the same three steps south.
Resizing and switching languages or renderers consume no random numbers.

## Compare the renderers

| Key | Renderer | Tile size in cells | What to look for |
| --- | --- | --- | --- |
| 1 | Kitty | 4 × 2 | The 16×16 pixel tiles show roof shingles, ripples and the direction the player faces. Compare the two portraits in battle. |
| 2 | Half-Block | 4 × 2 | Each 4×4 tile uses `▀` to stack two colors in a cell. Solid pairs use a background fill. An 80×24 window shows 20×10 tiles. |
| 3 | Chars | 2 × 1 | ASCII glyphs on colored backgrounds. Look for `@` with a direction marker, `&` for people, `!` for signs and `vv` for tall grass or the lab exit. |

**Ghostty.** Connect directly and start in auto mode.
Half-Block keeps the map visible until Bubble Tea confirms Kitty graphics support.
Cycle through all three modes at spawn, then follow the road east across the bridge.
Watch the camera follow the player and check that the old image clears on each switch.

**macOS Terminal.app.** Auto starts in Half-Block.
Compare water and grass edges in Menlo, then press **3** to check for gaps between rows.
Press **1** or launch with `--renderer kitty` to see the fallback notice.
The game stays in Half-Block and sends no Kitty graphics commands.
It uses RGB if `COLORTERM` is `truecolor` or `24bit`, otherwise 256 colors.

SSH connections, tmux, screen and unrecognized terminals also use text output.
On either terminal, resize from 60×20 to a wide window and back during a battle.
Check that the coordinates, HP and menu selection stay put.

## Code layout

- `cmd/pokemaster` parses flags and starts Bubble Tea v2.
- `internal/game` owns the maps, movement, combat and seeded random generator. Snapshots hold message IDs and combat values so an open message can be translated again.
- `internal/i18n` handles locale selection and the two built-in catalogs. It uses only the Go standard library and is the only local dependency of `internal/game`.
- `internal/render` turns the same snapshot into an RGBA image or a grid of terminal cells.
- `internal/ui` handles input, terminal capabilities and resizing. It formats the HUD with Lip Gloss v2 and measures text in terminal columns.

```sh
go test ./...
go test -race ./...
go vet ./...
go test -count=10 ./internal/ui
```
