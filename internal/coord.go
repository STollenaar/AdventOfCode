package internal

// Coord is a plain (x, y) position. Unlike Point it has no Parent or Cost, so
// it can be compared with == and used as a map key.
type Coord struct{ X, Y int }

// Directions4 are the unit steps right, left, down and up.
var Directions4 = []Coord{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

// Compass are the unit steps north (up), east (right), south (down) and west
// (left), in that order, so Compass[(d+2)%4] is the opposite of Compass[d].
var Compass = [4]Coord{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}

// Add returns c moved by d.
func (c Coord) Add(d Coord) Coord {
	return Coord{c.X + d.X, c.Y + d.Y}
}
