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
	isOver   bool
}

func newGame() *Game {
	g := &Game{newScreen(), newSnake(), newApple(), false, false}

	return g
}

func (g *Game) draw() {
	g.screen.Clear()

	fo := g.frameOffset()
	g.drawFrame(fo)
	g.snake.draw(g.screen, fo)
	g.apple.draw(g.screen, fo)

	if g.isOver {
		g.showGameOver()
	}
	g.screen.Show()
}

func (g *Game) drawFrame(offset Point) {
	g.screen.drawRect(offset.x-1, offset.y-1,
		GameFrameWidth, GameFrameHeight, GameFrameSymbol)
}

func (g *Game) frameOffset() Point {
	w, h := g.screen.Size()
	return Point{w/2 - GameFrameWidth/2, h/2 - GameFrameHeight/2}
}

func (g *Game) showGameOver() {
	w, h := g.screen.Size()
	g.screen.printString(w/2-7, h/2, "GAME OVER!!!")
	g.screen.printString(w/2-7, h/2+1, "YOU LOOSE!!")
}

func (g *Game) handleUserInput(event tcell.Event, quit chan struct{}) {
	switch ev := event.(type) {
	case *tcell.EventKey:
		if ev.Rune() == 'q' {
			close(quit)
		} else if ev.Rune() == 'w' {
			g.snake.turnUp()
		} else if ev.Rune() == 's' {
			g.snake.turnDown()
		} else if ev.Rune() == 'a' {
			g.snake.turnLeft()
		} else if ev.Rune() == 'd' {
			g.snake.turnRight()
		} else if ev.Rune() == ' ' {
			g.isPaused = !g.isPaused
		}
	}
}

func (g *Game) updateState() {
	eats := g.snake.eatsApple(g.apple.Point)
	g.snake.move(eats)

	for g.snake.contains(g.apple.Point) {
		g.apple.jump()
	}

	if g.snake.hitFrameWall() || g.snake.ateItself() {
		g.snake.bounce()
		g.isOver = g.snake.isDead()
	}
}
