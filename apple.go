package main

import "math/rand"

const AppleSymbol = 0x25CF

type Apple struct {
	Point
	symbol rune
}

func newApple() *Apple {
	return &Apple{
		Point:  Point{5, 7},
		symbol: AppleSymbol,
	}
}

func (a *Apple) draw(screen Screen, offset Point) {
	screen.drawFilledRect(offset.x+a.x, offset.y+a.y, 1, 1, a.symbol)
}

func (a *Apple) jump() {
	a.x = rand.Intn(GameFrameWidth - 2)
	a.y = rand.Intn(GameFrameHeight - 2)
}
