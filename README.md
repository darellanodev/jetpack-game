# Jetpack game

![Jetpack game banner](https://github.com/darellanodev/jetpack-game/blob/main/img_github_readme/banner.png?raw=true)

A simple game to learn Go and Ebitengine.

## THIS APPLICATION IS UNDER ACTIVE DEVELOPMENT, BUT STILL CONSIDERED BETA

## About the game

**Jetpack Game** is a 2D pixel-art action-platformer made with Go and
[Ebitengine](https://ebitengine.org). You play an astronaut who travels from
planet to planet. In each level your rocket lands in a dangerous place and
needs fuel to take off again. Find the fuel, avoid the hazards and blast off
towards the next world.

> The game is under active development. Currently there are two playable
> levels, both on the Fire Planet. More planets, enemies and mechanics are
> planned (see Roadmap below).

### Story

The journey starts with the rocket approaching the **Fire Planet**. After
landing, the astronaut discovers that the surface is covered with lava and
guarded by a strange one-eyed alien. Fuel canisters fall onto the floating
platforms with parachutes. The astronaut must bring them to the rocket one by
one until the tank is full, then take off and continue the trip.

### Gameplay

Each level follows the same loop:

- Collect **5 fuel canisters** and carry them to the rocket. Only one canister
  can be carried at a time, and each one fills a slot of the rocket's fuel
  indicator. When the tank is full, the rocket launches.
- Keep an eye on your **oxygen**, which drains continuously during the level.
  If it reaches zero, you lose a life. The oxygen bar flashes red when it is
  running low.
- Avoid the **one-eyed alien** and the **lava**. Touching them costs a life.
  You start with **3 lives** and respawn next to the rocket with a short
  moment of immunity.
- Pick up the **heart** that sometimes drops onto a platform by parachute to
  recover one lost life (you can never have more than 3).

When the last level is completed, the game shows "Game Complete". If you run
out of lives, it is game over. In both cases press `Enter` to play again.

### Controls

| Key                    | Action                         |
| ---------------------- | ------------------------------ |
| `A` / `D` or `←` / `→` | Walk or steer while flying     |
| `W` or `↑`             | Fire the jetpack (hold to fly) |
| `P`                    | Pause / resume                 |
| `S`                    | Sound on / off                 |
| `Enter`                | Start, restart or continue     |
| `X`                    | Skip the planet travel intro   |

### Levels and planets

Level files in `assets/levels/` have a title, five platform rows and a floor
row. After the floor you can add either or both of these lines, once each
and in either order.

- `enemy 300 240` sets the top-left corner of the enemy in pixels (x from 0
  to 896, y from 0 to 640). The default is (187, 500).
- `planet fire background2` selects a planet (`fire`, `green` or `ice`) and
  one of the two available skies (`background1` or `background2`). Fire
  levels use fire trees. The other planets have no trees by default. Append
  `fire` or `none` to override this, e.g. `planet fire background1 none`.

Without a planet line, the level uses fire trees and the first background,
except for level 2, which keeps its original second background. The planet
setting controls scenery only and does not add new enemies or physics.

Each level is a place on a planet, with its own title and layout:

- **Fire Planet**: Level 1 _first lava floor_ and Level 2 _fire everywhere_.
  The ground is made of normal floors and lava floors, with platforms
  floating above it.
- **Green Planet** _(planned)_: a new enemy that climbs tree trunks and
  throws bananas.
- **Ice Planet** _(planned)_: slippery ice floors.

### Enemies and hazards

- **One-eyed alien**: a floating creature that patrols back and forth in the
  air and slowly closes and opens its eye. Touching it costs a life.
- **Lava floors**: glowing lava tiles at the bottom of the level. Touching
  them costs a life.
- **Lava-drop vents**: some lava floors flash as a warning and then shoot a
  lava drop upwards.
- **Lava platforms**: floating platforms that hold a pool of lava and drip a
  burning drop downwards every few seconds.
- **Oxygen**: the clock that pushes you to finish the level quickly.

### Roadmap

- Green Planet with a new banana-throwing enemy.
- Ice Planet with slippery ice floors.
- Travel screens between planets.
- More levels, enemies and animations.

## Github repository

- <https://github.com/darellanodev/jetpack-game>

## Technologies

[![Go](https://img.shields.io/badge/Go-00ADD8?style=flat&logo=Go&logoColor=white)](https://golang.org)
[![Ebitengine](https://img.shields.io/badge/Ebitengine-005f73?style=flat&logo=Go&logoColor=white)](https://ebitengine.org)
[![Bfxr](https://img.shields.io/badge/Bfxr-orange?style=flat&logo=Bfxr&logoColor=orange)](https://www.bfxr.net/)
[![Inkscape](https://img.shields.io/badge/Inkscape-e0e0e0?style=flat&logo=Inkscape&logoColor=080A13)](https://inkscape.org)
[![Piskel](https://img.shields.io/badge/Piskel-4e8cef?style=flat&logo=Piskel&logoColor=white)](https://www.piskelapp.com/)
[![Blender](https://img.shields.io/badge/Blender-F57900?style=flat&logo=Blender&logoColor=white)](https://blender.org)

## Screenshots

![jet pack game screenshots](https://github.com/darellanodev/jetpack-game/blob/main/img_github_readme/screenshots.png?raw=true)

## Play on Itch.io

Last version uploaded to Itch.io (may not be the latest build).

<https://darellanodev.itch.io/mini-jetpack>

## Try it online

Latest build from GitHub (usually more up to date).

<https://darellanodev.github.io/jetpack-game/>

## Build for web

Execute with `./run_build_web.sh` It would generate `jetpackgame.wasm` and `wasm_exec.js` inside build_web folder

## Play in web browser

After building for web, use a web server like XAMPP or Live Server extension in VSCode `./build_web/index.html`

### Notes for web browser

- All resources are embedded into the wasm file. The browser must wait to load the entire wasm file. For that, the game can not have a preloading inside wasm.

## Execute locally

Execute `run.sh` or `go run .` command

## Execute the unit tests

Execute `run_tests.sh` or `go test` command

## How to contribute

Check out the contribution guidelines [here](./CONTRIBUTING.md).

## Customize keybindings.json in VSCode

You can use this settings into VSCode `keybindings.json`:

```json
  {
    "key": "ctrl+t",
    "command": "workbench.action.terminal.sendSequence",
    "args": {
      "text": "./run_tests.sh\u000D"
    },
  },
  {
    "key": "ctrl+r",
    "command": "workbench.action.terminal.sendSequence",
    "args": {
      "text": "./run.sh\u000D"
    },
  },
```
