package common

import (
	"fmt"
	"image/color"
	"math/rand/v2"
)

const LogFile = "pirate-wars.log"

// WorldCols and WorldRows are the size of the widest sea. A smaller one fills
// the top left corner, with rock beyond it.
const (
	WorldCols int = 384 // Y
	WorldRows int = 384 // X
)

// Sea is what a chart version draws. A career keeps the sea it began on.
type Sea struct {
	Chart   int // The version its saves carry.
	Side    int // Tiles along each edge, a multiple of four for the survey.
	Ports   int
	Traders int
}

// Both seas have one port to 4,900 tiles and seven traders to two ports, so
// neighbours are as close and lanes as busy on either.
var (
	SmallSea = Sea{Chart: 3, Side: 280, Ports: 16, Traders: 56}
	WideSea  = Sea{Chart: 4, Side: 384, Ports: 30, Traders: 105}
)

// SeaFor finds the sea a chart version draws.
func SeaFor(chart int) (Sea, bool) {
	for _, s := range []Sea{SmallSea, WideSea} {
		if s.Chart == chart {
			return s, true
		}
	}
	return Sea{}, false
}

type Coordinates struct {
	X int // left right
	Y int // up down
}

// Directions to explore (up, down, left, right)
var Directions = []Coordinates{
	{-1, 0},  // up
	{-1, -1}, // up left
	{-1, 1},  // up right
	{1, 0},   // down
	{1, -1},  // down left
	{1, 1},   // down right
	{0, -1},  // left
	{0, 1},   // right
}

func GenID(pos Coordinates) string {
	return fmt.Sprintf("%03d%03d", pos.X, pos.Y)
}

func Inbounds(c Coordinates) bool {
	return c.X >= 0 && c.X < WorldRows && c.Y >= 0 && c.Y < WorldCols
}

func IsPositionAdjacent(p Coordinates, t Coordinates) bool {
	for _, dir := range Directions {
		n := AddDirection(p, dir)
		if t.X == n.X && t.Y == n.Y {
			return true
		}
	}
	return false
}

func RandomPosition(rng *rand.Rand, side int) Coordinates {
	return Coordinates{X: rng.IntN(side - 1), Y: rng.IntN(side - 1)}
}

func AddDirection(p Coordinates, d Coordinates) Coordinates {
	return Coordinates{p.X + d.X, p.Y + d.Y}
}

func ClosestTo(d Coordinates, p []Coordinates) Coordinates {
	closest := Coordinates{}
	val := 99999
	for _, o := range p {
		v := diff(d.X, o.X) + diff(d.Y, o.Y)
		if v < val {
			val = v
			closest = o
		}
	}
	return closest
}

func diff(a, b int) int {
	if a < b {
		return b - a
	}
	return a - b
}

func CoordsMatch(c Coordinates, p Coordinates) bool {
	if c.X == p.X && c.Y == p.Y {
		return true
	}
	return false
}

func CoordToKey(c Coordinates) int {
	return c.X*WorldCols + c.Y
}

// compare colors
// Optimize color comparison for RGBA colors
func ColorEqual(c1, c2 color.Color) bool {
	// Fast path for RGBA colors
	if rgba1, ok1 := c1.(color.RGBA); ok1 {
		if rgba2, ok2 := c2.(color.RGBA); ok2 {
			return rgba1 == rgba2
		}
	}
	// Fallback to standard comparison
	r1, g1, b1, a1 := c1.RGBA()
	r2, g2, b2, a2 := c2.RGBA()
	return r1 == r2 && g1 == g2 && b1 == b2 && a1 == a2
}
