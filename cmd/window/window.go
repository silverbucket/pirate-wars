package window

import (
	"pirate-wars/cmd/common"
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

// Window grew alongside the move to 64px tiles: at 1024x768 the doubled cells
// left a 13x10 view, too blind for sailing. 1280x800 keeps a 17x11 field of
// view and still fits the smallest laptop displays.
var Window Dimensions = Dimensions{
	Width:  1280,
	Height: 800,
}

var SidePanel Dimensions = Dimensions{
	Width:  232,
	Height: Window.Height,
}

// ActionMenu is the command bar strip along the bottom. It spans the whole
// window width so the row has room for every view's commands.
var ActionMenu Dimensions = Dimensions{
	Width:  Window.Width,
	Height: 76,
}

// CellSize matches native tileset pixels so ship art is readable at follow-cam zoom.
var CellSize = 64

var viewPortWidth = Window.Width - SidePanel.Width
var viewPortHeight = Window.Height - ActionMenu.Height + 28
var ViewPort = viewportDimensions()

func viewportDimensions() DimensionsAndRegion {
	return DimensionsAndRegion{
		Dimensions: Dimensions{
			Width:  viewPortWidth,
			Height: viewPortHeight,
		},
		Region: Region{
			Cols: viewPortWidth / CellSize,
			Rows: viewPortHeight / CellSize,
		},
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

func (v *Region) IsPositionWithin(c common.Coordinates) bool {
	return v.X <= c.X && c.X < v.X+v.Cols && v.Y <= c.Y && c.Y < v.Y+v.Rows
}
