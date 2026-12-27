package game

import (
	"image"
	"runtime"

	"pirate-wars/internal/gfx"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
)

const desktop = runtime.GOOS != "js"

func optionsItem() keyItem {
	return keyItem{key: []string{"F2"}, label: "Options", hint: "Set the music and effects volume, fill the screen or reduce motion.", exec: (*GameState).openOptions}
}

func (gs *GameState) openOptions() {
	gs.optionsReturnView = ViewType
	ViewType = world.ViewTypeOptions
}

func (gs *GameState) closeOptions() { ViewType = gs.optionsReturnView }

func optionsKeys() KeyMap {
	return KeyMap{
		{key: []string{"M"}, label: "Motion", exec: (*GameState).toggleMotion},
		{key: []string{"U"}, label: "Music", exec: (*GameState).turnMusic},
		{key: []string{"E"}, label: "Effects", exec: (*GameState).turnEffects},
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
		buttons = append(buttons, button{rect: image.Rect(720, 299, 952, 347), label: mode + " (Alt+Enter)", enabled: true, action: toggleFullscreen})
	}
	return append(buttons,
		button{rect: image.Rect(720, 365, 952, 413), label: motion + " (M)", enabled: true, action: gs.toggleMotion},
		button{rect: image.Rect(720, 431, 952, 479), label: volume(gs.settings.Music).name + " (U)", enabled: true, action: gs.turnMusic},
		button{rect: image.Rect(720, 497, 952, 545), label: volume(gs.settings.Effects).name + " (E)", enabled: true, action: gs.turnEffects},
		button{rect: image.Rect(534, 573, 746, 621), label: "Back (Esc)", enabled: true, style: btnPrimary, action: gs.closeOptions},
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
		icon.draw(dst, 320, y-26, 52)
		drawTextFace(dst, title, 393, y-26, gfx.FaceTitle(), menuGold)
		drawTextFace(dst, desc, 393, y+4, gfx.FaceMedium(), colorText)
	}
	if desktop {
		row(323, sunIcon, "Display", "Switch between a window and full screen.")
	} else {
		row(323, sunIcon, "Display", "Use your browser to enter or leave full screen.")
	}
	row(389, sailIcon, "Motion", "Reduced motion calms waves and battle effects.")
	row(455, bellIcon, "Music", "Songs at sea, in battle and in the tavern.")
	row(521, powderIcon, "Effects", "Guns, waves, gulls and tavern noise.")
	for _, y := range []int{356, 422, 488} {
		drawDivider(dst, 328, 952, y, colorBrassDim)
	}
	for _, b := range gs.buttons {
		gs.drawMenuButton(dst, b)
	}
}
