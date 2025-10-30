package game

type State struct {
	Snake Snake
	Alive bool
}

func NewState() *State {
	return &State{
		Snake: Snake{
			Body: []Point{{2, 1}, {1, 1}, {0, 1}},
			Dir: Right,
		},
		Alive: true,
	}
}

