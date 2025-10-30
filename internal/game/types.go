package game

type Direction int 

const (
	Up Direction = iota
	Right 
	Down 
	Left
)

type Point struct {
	X, Y int
}

type Snake struct {
	Body []Point
	Dir Direction
	Grow int
}