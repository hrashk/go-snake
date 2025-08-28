package main

import "math/rand"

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

func (s *Snake) draw(screen Screen, offset Point) {
	for _, p := range s.parts {
		screen.drawFilledRect(offset.x+p.x, offset.y+p.y, 1, 1, s.symbol)
	}
}

func (s *Snake) eatsApple(apple Point) bool {
	return s.newHead() == apple
}

func (s *Snake) newHead() Point {
	head := s.parts[len(s.parts)-1]
	return Point{head.x + s.speedX, head.y + s.speedY}
}

func (s *Snake) move(eatsApple bool) {
	s.parts = append(s.parts, s.newHead())

	if !eatsApple {
		s.parts = s.parts[1:] // delete tail
	}
}

func (s *Snake) contains(apple Point) bool {
	for _, p := range s.parts {
		if p == apple {
			return true
		}
	}
	return false
}

func (s *Snake) turnRight() {
	if s.speedX != -1 {
		s.speedX = 1
		s.speedY = 0
	}
}

func (s *Snake) turnLeft() {
	if s.speedX != 1 {
		s.speedX = -1
		s.speedY = 0
	}
}

func (s *Snake) turnDown() {
	if s.speedY != -1 {
		s.speedX = 0
		s.speedY = 1
	}
}

func (s *Snake) turnUp() {
	if s.speedY != 1 {
		s.speedX = 0
		s.speedY = -1
	}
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
	a.x = rand.Intn(GameFrameWidth)
	a.y = rand.Intn(GameFrameHeight)
}
