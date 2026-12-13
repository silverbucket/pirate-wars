package entities

import (
	"image"
	"image/color"
	"pirate-wars/cmd/common"
	"pirate-wars/cmd/resources"
	"pirate-wars/cmd/sailing"
	"pirate-wars/cmd/window"
)

type Avatar struct {
	id            string
	pos           common.Coordinates
	prevPos       common.Coordinates
	ship          common.ShipType
	facing        common.Facing
	sail          sailing.SailSetting
	image         image.Image
	color         color.Color
	blink         bool
	alternate     bool
	movedThisTick bool
	lastSpeed     float64
	speedProgress float64
}

type AvatarReadOnly interface {
	GetID() string
	GetPos() common.Coordinates
	GetPreviousPos() common.Coordinates
	GetFacing() common.Facing
	GetTileImage() image.Image
	GetTileImageFacing(f common.Facing) image.Image
	GetViewableRange() window.Dimensions
	GetLastSpeed() float64
	IsHighlighted() bool
	GetColor() color.Color
	MovedThisTick() bool
}

func (a *Avatar) GetID() string {
	return a.id
}

func (a *Avatar) SetPos(c common.Coordinates) {
	if !common.CoordsMatch(a.pos, c) {
		dx := c.X - a.pos.X
		dy := c.Y - a.pos.Y
		if facing, ok := common.FacingFromDelta(dx, dy); ok {
			a.facing = facing
			a.image = resources.GetShipTile(a.ship, a.facing)
		}
		a.prevPos = a.pos
		a.pos = c
		a.movedThisTick = true
	}
}

func (a *Avatar) SetHeading(f common.Facing) {
	if a.facing != f {
		a.facing = f
		a.image = resources.GetShipTile(a.ship, a.facing)
	}
}

func (a *Avatar) GetFacing() common.Facing {
	return a.facing
}

func (a *Avatar) SetSail(s sailing.SailSetting) {
	a.sail = s
}

func (a *Avatar) GetSail() sailing.SailSetting {
	return a.sail
}

func (a *Avatar) MovedThisTick() bool {
	return a.movedThisTick
}

func (a *Avatar) ClearMovedFlag() {
	a.movedThisTick = false
}

func (a *Avatar) SetLastSpeed(speed float64) {
	a.lastSpeed = speed
}

func (a *Avatar) GetLastSpeed() float64 {
	return a.lastSpeed
}

// AccumulateSpeed adds per-tick speed; returns true when the ship should advance one cell.
func (a *Avatar) AccumulateSpeed(tickSpeed float64) bool {
	return sailing.AccumulateSpeed(&a.speedProgress, tickSpeed)
}

func (a *Avatar) GetPos() common.Coordinates {
	return a.pos
}

func (a *Avatar) GetPreviousPos() common.Coordinates {
	return a.prevPos
}

func (a *Avatar) Highlight(b bool) {
	a.blink = b
	a.alternate = b
}

func (a *Avatar) IsHighlighted() bool {
	return a.blink
}

func (a *Avatar) GetColor() color.Color {
	if a.blink {
		if !a.alternate {
			a.alternate = true
			return color.RGBA{0, 0, 0, 0}
		}
	}
	a.alternate = false
	return a.color
}

func (a *Avatar) GetViewableRange() window.Dimensions {
	return window.Dimensions{
		Width:  20,
		Height: 20,
	}
}

func (a *Avatar) GetTileImage() image.Image {
	return a.image
}

// GetTileImageFacing returns the hull sprite for an arbitrary heading. The
// renderer draws the hull along its smoothed trail direction, which turns a
// segment later than the logical facing — otherwise a tacking ship rotates
// while still sliding along its old course.
func (a *Avatar) GetTileImageFacing(f common.Facing) image.Image {
	return resources.GetShipTile(a.ship, f)
}

func CreateAvatar(pos common.Coordinates, ship common.ShipType, c color.Color) Avatar {
	facing := common.FacingN
	return Avatar{
		id:     "s" + common.GenID(pos),
		pos:    pos,
		ship:   ship,
		facing: facing,
		sail:   sailing.SailFull,
		image:  resources.GetShipTile(ship, facing),
		color:  c,
	}
}

var ColorPossibilities = []color.Color{
	color.RGBA{255, 0, 0, 255},     // strong red
	color.RGBA{0, 255, 0, 255},     // green
	color.RGBA{255, 255, 0, 255},   // yellow
	color.RGBA{65, 253, 254, 255},  // bright cyan
	color.RGBA{248, 240, 227, 255}, // off-white
	color.RGBA{13, 152, 186, 200},  // blue/green
	color.RGBA{0, 255, 255, 125},   // faded cyan
	color.RGBA{224, 255, 255, 255}, // light cyan
	color.RGBA{255, 119, 255, 255}, // fuchsia
	color.RGBA{255, 192, 203, 125}, // off pink
	color.RGBA{144, 238, 144, 125}, // light green
	color.RGBA{227, 61, 148, 255},  // pink
	color.RGBA{255, 182, 193, 255}, // light pink
	color.RGBA{255, 202, 213, 200}, // lighter pink
	color.RGBA{255, 222, 233, 255}, // light pink/white
	color.RGBA{255, 213, 128, 255}, // light yellow/orange
	color.RGBA{255, 255, 125, 255}, // yellow/white
	color.RGBA{125, 125, 125, 255}, // grey
	color.RGBA{255, 255, 255, 255}, // white
}

// Navigation is the part of a ship that changes during a passage.
type Navigation struct {
	ID              string
	Position        common.Coordinates
	Facing          common.Facing
	Sail            sailing.SailSetting
	Speed, Progress float64
}

func (a *Avatar) Navigation() Navigation {
	return Navigation{a.id, a.pos, a.facing, a.sail, a.lastSpeed, a.speedProgress}
}

func (a *Avatar) RestoreNavigation(n Navigation) bool {
	if a.id != n.ID || n.Facing < common.FacingN || n.Facing > common.FacingNW || n.Sail < sailing.SailFull || n.Sail > sailing.SailFurled || n.Progress < 0 || n.Speed < 0 {
		return false
	}
	a.pos, a.prevPos = n.Position, n.Position
	a.SetHeading(n.Facing)
	a.sail, a.lastSpeed, a.speedProgress = n.Sail, n.Speed, n.Progress
	a.movedThisTick = false
	return true
}
