package main

import (
	"github.com/gdamore/tcell/v2"
)

const GameFrameWidth = 30
const GameFrameHeight = 15
const GameFrameSymbol = '║'

type Game struct {
	screen   Screen
	snake    *Snake
	apple    *Apple
	isPaused bool
}

func newGame() *Game {
	g := &Game{newScreen(), newSnake(), newApple(), false}

	return g
}

func (g *Game) draw() {
	if g.isPaused {
		return
	}

	g.screen.Clear()

	g.printFrame()
	g.snake.draw(g.screen)
	g.apple.draw(g.screen)

	if g.isOver() {
		g.showWinner()
	}
	g.screen.Show()
}

func (g *Game) printFrame() {
	fx, fy := g.frameOffset()
	g.screen.drawRect(fx-1, fy-1,
		GameFrameWidth, GameFrameHeight, GameFrameSymbol)
}

func (g *Game) frameOffset() (int, int) {
	w, h := g.screen.Size()
	return w/2 - GameFrameWidth/2, h/2 - GameFrameHeight/2
}

func (g *Game) showWinner() {
	var winner = "Player 1"

	w, h := g.screen.Size()
	g.screen.printString(w/2-7, h/2, "GAME OVER!!!")
	g.screen.printString(w/2-7, h/2+1, winner+" WINS!")
}

func (g *Game) handleUserInput(event tcell.Event, quit chan struct{}) {
	switch ev := event.(type) {
	case *tcell.EventKey:
		if ev.Rune() == 'q' {
			close(quit)
		}
	}
}

func (g *Game) updateState() {
}

func (g *Game) isOver() bool {
	return false
}
