package window

import (
	"pirate-wars/internal/common"
)

type Dimensions struct {
	Width  int
	Height int
}

type Region struct {
	X, Y       int
	Cols, Rows int
}

type DimensionsAndRegion struct {
	Dimensions Dimensions
	Region     Region
}

// Page is the size the full-window pages, such as the title and battle, are
// painted at. It is also the smallest sea view: 17x11 tiles of 64px, which
// still fits the smallest laptop displays.
var Page = Dimensions{Width: 1280, Height: 800}

// Largest caps the sea view. The lookout sees 14 tiles, and a wider sea would
// show ships from beyond that. Bigger windows magnify the picture instead.
var Largest = Dimensions{Width: 1920, Height: 1200}

// Window is the canvas the sea and menus are laid out on. Resize changes it.
var Window = Page

var SidePanel = Dimensions{Width: 232, Height: Window.Height}

// ActionMenu is the command bar strip along the bottom. It spans the whole
// window width so the row has room for every view's commands.
var ActionMenu = Dimensions{Width: Window.Width, Height: 76}

// CellSize matches native tileset pixels so ship art is readable at follow-cam zoom.
var CellSize = 64

// ViewPort is the sea beside the side panel. It runs a little under the
// action bar.
var ViewPort = viewportDimensions()

// Fit picks the canvas for a window. The instruments keep their size and the
// sea takes the extra room, until the canvas reaches Largest. A window smaller
// than Page shrinks the picture instead of cutting it off.
func Fit(width, height int) Dimensions {
	if width <= 0 || height <= 0 {
		return Page
	}
	w, h := float64(width), float64(height)
	scale := max(1, w/float64(Largest.Width), h/float64(Largest.Height))
	scale = min(scale, w/float64(Page.Width), h/float64(Page.Height))
	return Dimensions{
		Width:  max(Page.Width, min(Largest.Width, int(w/scale))),
		Height: max(Page.Height, min(Largest.Height, int(h/scale))),
	}
}

// Resize lays the sea view out again for a new canvas.
func Resize(canvas Dimensions) {
	Window = canvas
	SidePanel.Height = canvas.Height
	ActionMenu.Width = canvas.Width
	ViewPort = viewportDimensions()
}

func viewportDimensions() DimensionsAndRegion {
	width := Window.Width - SidePanel.Width
	height := Window.Height - ActionMenu.Height + 28
	return DimensionsAndRegion{
		Dimensions: Dimensions{Width: width, Height: height},
		Region:     Region{Cols: width / CellSize, Rows: height / CellSize},
	}
}

var MiniMapArea Dimensions = Dimensions{
	Width:  700,
	Height: 700,
}

// GetViewportRegion includes partially visible cells at the settled camera
// position. The camera centres on the full render area, then the action bar
// covers the bottom strip.
func GetViewportRegion(pos common.Coordinates) Region {
	w, h := ViewPort.Dimensions.Width, ViewPort.Dimensions.Height
	left := max(0, min(pos.X*CellSize+CellSize/2-w/2, common.WorldCols*CellSize-w))
	top := max(0, min(pos.Y*CellSize+CellSize/2-h/2, common.WorldRows*CellSize-h))
	right := left + w
	bottom := top + min(h, Window.Height-ActionMenu.Height)
	return Region{
		X: left / CellSize, Y: top / CellSize,
		Cols: (right+CellSize-1)/CellSize - left/CellSize,
		Rows: (bottom+CellSize-1)/CellSize - top/CellSize,
	}
}

// Around is the square within so many tiles of a position.
func Around(pos common.Coordinates, tiles int) Region {
	return Region{X: pos.X - tiles, Y: pos.Y - tiles, Cols: 2*tiles + 1, Rows: 2*tiles + 1}
}

func (v *Region) IsPositionWithin(c common.Coordinates) bool {
	return v.X <= c.X && c.X < v.X+v.Cols && v.Y <= c.Y && c.Y < v.Y+v.Rows
}
