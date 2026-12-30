package game

import (
	"image"

	"pirate-wars/internal/window"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
)

// The command deck covers the lower edge of the sailing viewport. These follow
// the canvas, so only layOut may change them.
var (
	canvas = window.Window

	viewportRect, actionBarRect, sidePanelRect = deck(canvas)
)

func deck(c window.Dimensions) (viewport, bar, panel image.Rectangle) {
	left, top := c.Width-window.SidePanel.Width, c.Height-window.ActionMenu.Height
	return image.Rect(0, 0, left, top+28), image.Rect(0, top, c.Width, c.Height), image.Rect(left, 0, c.Width, top)
}

// wantedCanvas is the size the current view is laid out for. The title, battle,
// scenes, prize, quay and tavern are painted at one size and magnified to fit the window.
func (gs *GameState) wantedCanvas() window.Dimensions {
	if gs.atLanding() {
		return window.Page
	}
	switch ViewType {
	case world.ViewTypeOptions, world.ViewTypeTitle, world.ViewTypeBattle, world.ViewTypeScene, world.ViewTypeShips, world.ViewTypeHail, world.ViewTypeBrawl, world.ViewTypeBeach:
		return window.Page
	}
	if gs.atQuay() || gs.atTavern() || gs.atTownPage(dockPageBrig) || gs.trading() {
		return window.Page
	}
	return window.Window
}

// Layout implements ebiten.Game.
func (gs *GameState) Layout(width, height int) (int, int) {
	window.Resize(window.Fit(width, height))
	if c := gs.wantedCanvas(); c != canvas {
		gs.layOut(c)
	}
	return canvas.Width, canvas.Height
}

func (gs *GameState) layOut(c window.Dimensions) {
	focus := -1
	for i, b := range gs.buttons {
		if !gs.menuFocus.Empty() && b.rect == gs.menuFocus {
			focus = i
		}
	}
	canvas = c
	viewportRect, actionBarRect, sidePanelRect = deck(c)
	gs.refreshActionBar()
	// Keep the keyboard on the same button while the window changes size.
	if focus >= 0 && focus < len(gs.buttons) {
		gs.menuFocus = gs.buttons[focus].rect
	}
}

// DrawFinalScreen implements ebiten.FinalScreenDrawer. A window of another
// shape leaves margins beside the full-window pages.
func (gs *GameState) DrawFinalScreen(screen ebiten.FinalScreen, picture *ebiten.Image, geo ebiten.GeoM) {
	// Frame the page in dark timber. Keep the engine’s transform for the
	// picture and its pointer coordinates.
	if x, y := geo.Apply(0, 0); x > 0 || y > 0 {
		wood := menuImage("board.jpg")
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Scale(float64(screen.Bounds().Dx())/float64(wood.Bounds().Dx()), float64(screen.Bounds().Dy())/float64(wood.Bounds().Dy()))
		op.ColorScale.Scale(0.54, 0.54, 0.54, 1)
		screen.DrawImage(wood, op)
	}
	ebiten.DefaultDrawFinalScreen(screen, picture, geo)
}
