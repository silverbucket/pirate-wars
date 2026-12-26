package main

import (
	"image"

	"pirate-wars/cmd/world"
)

func (gs *GameState) commandContext() (string, KeyMap) {
	if ViewType == world.ViewTypeMainMap && gs.fighting() {
		return "Battle", gs.helmKeys()
	}
	return actionBarContext()
}

// actionBarCaption is the legend line: the view name plus the sail presets and
// admin keys that have no button of their own. Every binding stays visible.
func (gs *GameState) actionBarCaption() string {
	title, keyMap := gs.commandContext()
	caption := title
	if legend := keyMap.legend(); legend != "" {
		if caption != "" {
			caption += "   ·   "
		}
		caption += legend
	}
	return caption
}

// actionBarItems returns the commands that get their own button in the current
// view, one per action, each labelled with all of its keys.
func (gs *GameState) actionBarItems() []keyItem {
	_, keyMap := gs.commandContext()
	items := make([]keyItem, 0, len(keyMap))
	short := gs.shortHelm()
	for _, k := range keyMap {
		if !k.isBarButton() {
			continue
		}
		if short {
			// The wheel and sail presets already cover steering and sail.
			// Keep the log behind More. The other eight slots stay fixed.
			switch k.label {
			case "Tack port", "Tack starboard", "More sail", "Less sail", "Log":
				continue
			}
		}
		items = append(items, k)
	}
	return items
}

// actionBarLabels is the bar's button text, in order. Tests read this.
func (gs *GameState) actionBarLabels() []string {
	items := gs.actionBarItems()
	labels := make([]string, 0, len(items))
	for _, k := range items {
		labels = append(labels, k.barLabel())
	}
	return labels
}

// isEnabled reports whether a command can run against the current state.
func (gs *GameState) isEnabled(k keyItem) bool {
	return k.barEnabled == nil || k.barEnabled(gs)
}

// barButtonStyle highlights contextually important commands so the player spots
// live port/ship actions or active time controls immediately.
func (gs *GameState) barButtonStyle(k keyItem, enabled bool) buttonStyle {
	if !enabled {
		return btnDefault
	}
	switch k.label {
	case "Broadside", "Rigging":
		if ship := gs.quarry(); gs.fighting() && ship != nil && gs.opening(ship) == "" {
			return btnSuccess
		}
	case "Break off":
		return btnDanger
	case "Dock", "Hail", "Courier letter", "Mark on chart":
		return btnSuccess
	case "Pause":
		if gs.paused {
			return btnWarn
		}
	case "Speed":
		if gs.travelRate > 1 {
			return btnInfo
		}
	case "Leave dock", "Dismiss", "Exit minimap", "Exit examine", "Close log", "Close help", "Keep sailing":
		return btnPrimary
	case "Quit":
		return btnDanger
	}
	return btnDefault
}

// barDisplayLabel returns an optional live visual override without changing
// the underlying button label used for stable layout and test contracts.
func (gs *GameState) barDisplayLabel(k keyItem) string {
	switch k.label {
	case "Dock":
		if gs.atHideout() {
			return "Resupply (Enter)"
		}
		if gs.landing() != nil {
			return "Explore (Enter)"
		}
		if gs.nearbyChest() != nil {
			return "Dig (Enter)"
		}
		if gs.nearbyWreck() != nil {
			return "Salvage (Enter)"
		}
	case "Leave dock":
		if gs.dockPage != dockPageMenu {
			return "Back to dock (Esc)"
		}
	case "Minimap":
		return "Chart (M)"
	case "Estimate":
		if gs.preview != nil {
			return "Back (V)"
		}
	case "Plot yourself":
		if gs.company.CaptainPlots {
			return "Use crew (T)"
		}
		return "Plot yourself (T)"
	case "Exit minimap":
		return "Close (M/Esc)"
	case "Exit examine":
		return "Exit (X/Enter/Esc)"
	case "Examine left":
		return "Previous (←/H/A)"
	case "Examine right":
		return "Next (→/L/D)"
	case "Pause":
		if gs.paused {
			return "Resume (Space)"
		}
	case "Speed":
		return "Cycle time (F)"
	}
	return ""
}

// Keep the helm in fixed positions as actions become available.
func (gs *GameState) buildButtons() []button {
	if ViewType == world.ViewTypeTitle {
		return gs.titleButtons()
	}
	if ViewType == world.ViewTypeScene {
		return gs.sceneButtons()
	}
	if ViewType == world.ViewTypeBattle {
		return gs.duelButtons()
	}
	if hasOverlay() {
		return gs.menuButtons()
	}
	items := gs.actionBarItems()
	buttons := make([]button, 0, len(items))
	for i, k := range items {
		if gs.hiddenAtSea(k.label) {
			continue
		}
		r := actionBarRect.Inset(6)
		if ViewType == world.ViewTypeMainMap {
			step := r.Dx() / len(items)
			r.Min.X += step * i
			r.Max.X = r.Min.X + step - 4
		} else {
			width := min(220, (r.Dx()-280)/len(items))
			r.Min.X += 260 + width*i
			r.Max.X = r.Min.X + width - 10
			r = r.Inset(10)
		}
		enabled := gs.isEnabled(k)
		buttons = append(buttons, button{rect: r, label: k.barLabel(), displayLabel: gs.barDisplayLabel(k), icon: commandIcon[k.label], enabled: enabled, disabledReason: k.disabledReason, style: gs.barButtonStyle(k, enabled), action: func() { k.exec(gs) }})
	}
	return buttons
}

// The same rectangles drive rendering, hover and touch.
func (gs *GameState) sideCommands() []button {
	_, km := gs.commandContext()
	var out []button
	x := sidePanelRect.Min.X + 10
	preset, admin := 0, 0
	for _, item := range km {
		label := item.barLabel()
		var r image.Rectangle
		style := btnGhost
		switch item.cat {
		case KeyCatSailPreset:
			left := x + preset*72
			r = image.Rect(left, 272, left+68, 308)
			if gs.player != nil && gs.player.GetSail().Label() == item.label {
				style = btnSuccess
			}
			preset++
		case KeyCatAdmin:
			// One slot starts a course or runs the active one.
			if (item.label == "Set course" && gs.course.Active) || (item.label == "Run course" && !gs.course.Active) {
				continue
			}
			if gs.hiddenAtSea(item.label) {
				admin++
				continue
			}
			left, y := x+(admin%2)*108, 628+(admin/2)*32
			r = image.Rect(left, y, left+104, y+29)
			if item.label == "Hail" {
				// Keep the range visible even while the selected ship is too far away.
				label = "Hail at 1 tile (Space)"
				r.Max.X = sidePanelRect.Max.X - 10
				admin++
				style = gs.barButtonStyle(item, gs.isEnabled(item))
			}
			if item.label == "Run course" && gs.travelRate == courseRunRate {
				label = "Normal (R)"
				style = btnPrimary
			}
			if item.label == "Orders" {
				label = gs.course.orderLabel() + " (B)"
			}
			if item.label == "Track / stop" {
				label = "Find ship (T)"
				if gs.pursuit.ID != "" {
					label = "Break off (T)"
					style = btnPrimary
				}
			}
			if item.label == "Fast travel" {
				label = "Fast ×8 (8)"
				if gs.travelRate == 8 {
					label = "Normal (8)"
					style = btnPrimary
				}
			}
			admin++
		default:
			continue
		}
		out = append(out, button{rect: r, label: label, enabled: gs.isEnabled(item), disabledReason: item.disabledReason, style: style, action: func() { gs.processInput(item.key[0], km) }})
	}
	return out
}

func (gs *GameState) buildAuxTargets() []auxHitTarget {
	if ViewType == world.ViewTypeBattle {
		return nil
	}
	if hasOverlay() {
		return gs.overlayCardTargets(gs.currentOverlayScreen())
	}
	var out []auxHitTarget
	if ViewType == world.ViewTypeMiniMap && gs.preview != nil {
		for i := range gs.preview.choices {
			out = append(out, auxHitTarget{rect: gs.passageCard(i), action: func() { gs.preview.selected = i }})
		}
	}
	for _, b := range gs.sideCommands() {
		out = append(out, auxHitTarget{rect: b.rect, action: b.action})
	}
	if ViewType == world.ViewTypeMainMap {
		out = append(out, auxHitTarget{rect: helmTurn(-1), action: func() { tackPlayerPort(gs) }}, auxHitTarget{rect: helmTurn(1), action: func() { tackPlayerStarboard(gs) }})
	}
	return out
}

// liveAuxTargets combines cached auxiliary targets with live banner hit regions
// (which can appear or disappear when transient notices expire).
func (gs *GameState) liveAuxTargets() []auxHitTarget {
	if hasOverlay() {
		return gs.auxTargets
	}
	banners := gs.bannerAuxTargets()
	if len(banners) == 0 {
		return gs.auxTargets
	}
	out := make([]auxHitTarget, 0, len(gs.auxTargets)+len(banners))
	out = append(out, gs.auxTargets...)
	out = append(out, banners...)
	return out
}

// hasOverlay reports whether the current view draws a modal panel over the map.
func hasOverlay() bool {
	switch ViewType {
	case world.ViewTypeCareers, world.ViewTypeCareer, world.ViewTypeCreator, world.ViewTypeCrew, world.ViewTypeMutiny, world.ViewTypeLoss, world.ViewTypeScene, world.ViewTypeVoyage, world.ViewTypeLog, world.ViewTypeDock, world.ViewTypeHail, world.ViewTypeHelp, world.ViewTypeQuitConfirm:
		return true
	}
	return false
}
