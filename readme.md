# Go Pong

A Pong clone written in Go using the tcell library for terminal UI.
That I made to learn Golang
## Features

- Player vs CPU gameplay
- Ball physics with velocity increase on paddle hits
- Scoring system (first to 10 wins)
- Random ball placement after each score
- CPU opponent with reaction delay
- Game over screen with restart option

## Requirements

- Go 1.x or higher
- tcell library: `go get github.com/gdamore/tcell/v2`

## Installation

```bash
go get github.com/gdamore/tcell/v2
```

## Running the Game

```bash
go run main.go
```

## Controls

- **Arrow Up**: Move paddle up
- **Arrow Down**: Move paddle down
- **Backspace**: Restart game (when game over)
- **Escape**: Quit game

## Gameplay

You control the left paddle. The CPU controls the right paddle. The ball speeds up each time it hits a paddle. First player to reach 10 points wins. After each score, the ball resets at a random vertical position.

## Technical Details

- Frame rate: ~31 FPS (32ms tick)
- AI reaction delay: 200ms (around human reaction time)
- Paddle height: 3 units
- Ball velocity increases by 0.3 per paddle hit