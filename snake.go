package main

const SnakeSymbol = 0x2588
const AppleSymbol = 0x25CF

type Point struct {
	x, y int
}

type Snake struct {
	parts          []Point
	speedX, speedY int
	symbol         rune
}

type Apple struct {
	Point
	symbol rune
}

func newSnake() *Snake {
	return &Snake{
		parts:  []Point{{10, 5}, {10, 6}, {10, 7}, {10, 8}, {10, 9}},
		speedX: -1,
		speedY: 0,
		symbol: SnakeSymbol,
	}
}

func (s *Snake) draw(screen Screen, offsetX, offsetY int) {
	for _, p := range s.parts {
		screen.drawFilledRect(offsetX+p.x, offsetY+p.y, 1, 1, s.symbol)
	}
}

func newApple() *Apple {
	return &Apple{
		Point:  Point{5, 7},
		symbol: AppleSymbol,
	}
}

func (a *Apple) draw(screen Screen, offsetX, offsetY int) {
	screen.drawFilledRect(offsetX+a.x, offsetY+a.y, 1, 1, a.symbol)
}
