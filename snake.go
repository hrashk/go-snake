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

func (s *Snake) head() Point {
	return s.parts[len(s.parts)-1]
}

func (s *Snake) newHead() Point {
	head := s.head()
	return Point{head.x + s.speedX, head.y + s.speedY}
}

func (s *Snake) move(eatsApple bool) {
	s.parts = append(s.parts, s.newHead())

	if !eatsApple {
		s.cutTail()
	}
}

func (s *Snake) cutTail() {
	s.parts = s.parts[1:]
}

func (s *Snake) contains(apple Point) bool {
	return contains(s.parts, apple)
}

func contains(points []Point, point Point) bool {
	return indexOf(points, point) >= 0
}

func indexOf(points []Point, point Point) int {
	for i, p := range points {
		if p == point {
			return i
		}
	}
	return -1
}

func (s *Snake) hitFrameWall() bool {
	head := s.head()

	return head.x < 0 || head.y < 0 || head.x >= GameFrameWidth-2 || head.y >= GameFrameHeight-2
}

func (s *Snake) isDead() bool {
	return len(s.parts) == 0
}

func (s *Snake) reverse() {
	reversePoints(s.parts)
	s.cutTail()
	s.speedX = -s.speedX
	s.speedY = -s.speedY
}

func reversePoints(points []Point) {
	for i, j := 0, len(points)-1; i < j; i, j = i+1, j-1 {
		points[i], points[j] = points[j], points[i]
	}
}

func (s *Snake) ateItself() bool {
	head := s.head()
	return indexOf(s.parts, head) < len(s.parts)-1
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
	a.x = rand.Intn(GameFrameWidth - 2)
	a.y = rand.Intn(GameFrameHeight - 2)
}
