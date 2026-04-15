package main

import (
	"log"
	"math/rand"
	"strconv"
	"time"

	"github.com/gdamore/tcell/v2"
)

func drawString(screen tcell.Screen, x, y int, s string, style tcell.Style) {
	for i, ch := range s {
		screen.SetContent(x+i, y, ch, nil, style)
	}
}
func main() {
	screen, err := tcell.NewScreen()
	if err != nil {
		log.Fatal(err)
	}

	if err := screen.Init(); err != nil {
		log.Fatal(err)
	}
	defer screen.Fini()

	style := tcell.StyleDefault.Background(tcell.ColorBlack).Foreground(tcell.ColorWhite)
	w, h := screen.Size()
	x, y := 0, 0
	x2, y2 := w-1, h-1
	bx, by := w/2, h/2
	dx, dy := 1, 1
	bv := 1.0
	inc := 0.3
	score1 := 0
	score2 := 0
	gameOver := false
	aiMoveTimer := time.Now()
	aiMoveDelay := 200 * time.Millisecond
	eventChan := make(chan tcell.Event, 10)
	go func() {
		for {
			eventChan <- screen.PollEvent()
		}
	}()

	for {
		screen.Clear()
		player := '|'
		// Draw players
		for i := 0; i < 3; i++ {
			screen.SetContent(x+1, y+i, player, nil, style)
		}
		for i := 0; i < 3; i++ {
			screen.SetContent(x2-1, y2+i, player, nil, style)
		}
		// Draw ball
		screen.SetContent(bx, by, '@', nil, style)
		// Set size
		for i := 0; i < w; i++ {
			screen.SetContent(i, 0, '-', nil, style)
		}
		for i := 0; i < h; i++ {
			screen.SetContent(0, i, '|', nil, style)
		}
		for i := 0; i < w; i++ {
			screen.SetContent(i, h-1, '-', nil, style)
		}
		for i := 0; i < h; i++ {
			screen.SetContent(w-1, i, '|', nil, style)
		}
		// Draw scores
		drawString(screen, 2, 0, strconv.Itoa(score1), style)
		drawString(screen, w-3, 0, strconv.Itoa(score2), style)

		if !gameOver {
			bx += int(float64(dx) * bv)
			by += int(float64(dy) * bv)

			// Player 2 AI
			if dx > 0 && time.Since(aiMoveTimer) > aiMoveDelay {
				if by > y2+1 { // Ball below paddle center
					if y2 < (h - 4) {
						y2++
					}
				} else if by < y2+1 { // Ball above paddle center
					if y2 > 1 {
						y2--
					}
				}
				aiMoveTimer = time.Now()
			}

			if by <= 0 || by >= h {
				dy = -dy
			}
			// for random placement of the ball
			random := rand.Intn(h-2) + 1

			if bx <= 0 {
				// Player 1 missed
				score2++
				// Reset ball to center
				bx, by = w/2, random
				dx, dy = 1, 1 // Reset direction
				bv = 1.0      // Reset speed
			}
			if bx >= w {
				// Player 2 missed
				score1++
				// Reset ball
				bx, by = w/2, random
				dx, dy = -1, 1
				bv = 1.0
			}
			if bx == x+2 && by >= y && by <= y+2 {
				dx = -dx
				bv += inc
			}
			if bx == x2-2 && by >= y2 && by <= y2+2 {
				dx = -dx
				bv += inc
			}
			if bx < 0 {
				bx = 0
			}
			if bx >= w {
				bx = w - 1
			}
			if by < 0 {
				by = 0
			}
			if by >= h {
				by = h - 1
			}

			if score1 == 10 || score2 == 10 {
				gameOver = true
			}
			screen.Show()
		} else {
			drawString(screen, w/2-4, h/2, "Game Over", style)
			drawString(screen, w/2-7, h/2+1, "Press Backspace to restart", style)

			screen.Show()
		}

		select {
		case ev := <-eventChan:
			switch ev := ev.(type) {
			case *tcell.EventKey:
				switch ev.Key() {
				case tcell.KeyEscape:
					return
				case tcell.KeyBackspace:
					if gameOver {
						score1, score2 = 0, 0
						bx, by = w/2, h/2
						dx, dy = 1, 1
						bv = 1.0
						gameOver = false
					}
				case tcell.KeyUp:
					if y > 1 {
						y--
					}
				case tcell.KeyDown:
					if y < (h - 4) {
						y++
					}
				}
			}
		case <-time.After(32 * time.Millisecond):
		}

	}
}
