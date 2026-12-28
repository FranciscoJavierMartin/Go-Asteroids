# Go Asteroids

An Asteroids clone written in Go with [Ebitengine](https://ebitengine.org/), using [resolv](https://github.com/solarlune/resolv) for collision detection.

## Controls

| Key | Action |
| --- | --- |
| Arrow keys | Rotate / thrust / reverse |
| Space | Fire |
| S | Shield |
| H | Hyperspace |
| Enter | Pause |
| Q | Quit |

## Requirements

- [Go](https://go.dev/) 1.27.5 or later
- [Task](https://taskfile.dev/) (optional, for the task commands below)

## Getting started

Run the game:

```sh
task run
```

Or without Task:

```sh
go run .
```

### Build a desktop binary

```sh
task build
```

The binary is written to `dist/go-asteroids`. On macOS you can also package it into a `.app` and a `.dmg`:

```sh
task dmg
```

### Run in the browser

Builds the game as WebAssembly and serves it locally:

```sh
task serve
```

Then open http://localhost:4000.

## Project structure

- `main.go` — entry point
- `goasteroids/` — game logic: scenes (title, game, game over), player, aliens, meteors, lasers, shields, UI indicators
- `assets/` — images, fonts, and other embedded assets
- `wasm/` — WebAssembly build output and the `index.html` used to serve it
