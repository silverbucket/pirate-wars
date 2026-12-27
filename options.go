package main

import (
	"image"
	"runtime"

	"pirate-wars/cmd/gfx"
	"pirate-wars/cmd/world"

	"github.com/hajimehoshi/ebiten/v2"
)

const desktop = runtime.GOOS != "js"

func optionsItem() keyItem {
	return keyItem{key: []string{"F2"}, label: "Options", hint: "Change how the game fills the screen or reduce motion.", exec: (*GameState).openOptions}
}

func (gs *GameState) openOptions() {
	gs.optionsReturnView = ViewType
	ViewType = world.ViewTypeOptions
}

func (gs *GameState) closeOptions() { ViewType = gs.optionsReturnView }

func optionsKeys() KeyMap {
	return KeyMap{
		{key: []string{"M"}, label: "Motion", exec: (*GameState).toggleMotion},
		{key: []string{"Escape", "F2"}, label: "Back", exec: (*GameState).closeOptions},
		quitItem(),
	}
}

// Resolve the chord before dispatch so Enter cannot also activate a menu choice.
func displayKey(k ebiten.Key, alt, shift bool) string {
	if alt && (k == ebiten.KeyEnter || k == ebiten.KeyNumpadEnter) || k == ebiten.KeyF11 {
		if desktop {
			return "Fullscreen"
		}
		return ""
	}
	return keyName(k, shift)
}

func toggleFullscreen() {
	ebiten.SetFullscreen(!ebiten.IsFullscreen())
}

// The native window can change mode independently of the game.
func (gs *GameState) syncFullscreen(full bool) {
	if gs.settings.Fullscreen == full {
		return
	}
	gs.settings.Fullscreen = full
	gs.saveSettings()
	if ViewType == world.ViewTypeOptions {
		gs.refreshActionBar()
	}
}

func (gs *GameState) optionsButtons() []button {
	mode, motion := "Windowed", "Full"
	if gs.settings.Fullscreen {
		mode = "Full screen"
	}
	if gs.settings.ReducedMotion {
		motion = "Reduced"
	}
	var buttons []button
	if desktop {
		buttons = append(buttons, button{rect: image.Rect(720, 316, 952, 370), label: mode + " (Alt+Enter)", enabled: true, action: toggleFullscreen})
	}
	return append(buttons,
		button{rect: image.Rect(720, 420, 952, 474), label: motion + " (M)", enabled: true, action: gs.toggleMotion},
		button{rect: image.Rect(534, 541, 746, 591), label: "Back (Esc)", enabled: true, style: btnPrimary, action: gs.closeOptions},
	)
}

var optionsHeading = menuFont(72)

func (gs *GameState) drawOptions(dst *ebiten.Image) {
	dst.DrawImage(menuImage("title.jpg"), nil)
	fillRect(dst, dst.Bounds(), nrgba(3, 15, 19, 90))
	drawBoard(dst, image.Rect(252, 138, 1028, 656))
	drawTextCentered(dst, "Options", 640, 164, optionsHeading, menuGold)
	ornament(dst, 640, 267, 308)
	row := func(y int, icon menuIcon, title, desc string) {
		icon.draw(dst, 316, y-30, 60)
		drawTextFace(dst, title, 393, y-26, gfx.FaceTitle(), menuGold)
		drawTextFace(dst, desc, 393, y+4, gfx.FaceMedium(), colorText)
	}
	if desktop {
		row(343, sunIcon, "Display", "Switch between a window and full screen.")
	} else {
		row(343, sunIcon, "Display", "Use your browser to enter or leave full screen.")
	}
	drawDivider(dst, 328, 952, 395, colorBrassDim)
	row(447, sailIcon, "Motion", "Reduced motion calms waves and battle effects.")
	for _, b := range gs.buttons {
		gs.drawMenuButton(dst, b)
	}
}
