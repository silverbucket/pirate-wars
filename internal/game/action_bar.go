package game

import (
	"image"

	"pirate-wars/internal/world"
)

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
		switch k.label {
		case "Tack port", "Tack starboard":
			continue // A and D sit beside the wheel, where they can be clicked.
		case "More sail", "Less sail", "Log":
			// A first helm has the sail presets, and the log behind More.
			// Its other slots stay fixed.
			if short {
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
	case "Hail":
		if ViewType == world.ViewTypeMainMap && gs.canDivertPirate() {
			if gs.onRun(gs.npcs.GetByID(gs.pirate.Target)) {
				return "Draw Crane off (H)"
			}
			return "Fight pirate (H)"
		}
	case "Dock":
		if gs.nearWreckage() {
			return "Salvage (Enter)"
		}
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
		if gs.atVillage() {
			return "Go ashore (Enter)"
		}
		if _, ok := gs.beachHere(); ok {
			return "Beach her (Enter)"
		}
		if gs.offshorePort() != nil {
			return "Anchor (Enter)"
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

// joinedTo names the command each of these shares a tile with on the sailing
// bar. The two halves keep their own keys, clicks and states.
var joinedTo = map[string]string{"Less sail": "More sail", "Speed": "Pause"}

// helmTiles gives every command its place on the sailing bar and says which
// half of a joined tile it is, or 0 for a tile of its own.
func helmTiles(items []keyItem) ([]image.Rectangle, []int) {
	rects, halves := make([]image.Rectangle, len(items)), make([]int, len(items))
	const single, joined = 4, 5 // Two keys need more room than one.
	parts := single * len(items)
	for i := 1; i < len(items); i++ {
		if first := joinedTo[items[i].label]; first != "" && items[i-1].label == first {
			halves[i-1], halves[i] = -1, 1
			parts += joined - 2*single
		}
	}
	bar := actionBarRect.Inset(6)
	part := float64(bar.Dx()) / float64(max(1, parts))
	at := 0
	for i, half := range halves {
		size := single
		if half != 0 {
			size = joined
		}
		edge := func(n int) int { return bar.Min.X + int(float64(n)*part) }
		r := image.Rect(edge(at), bar.Min.Y, edge(at+size)-4, bar.Max.Y)
		middle := (r.Min.X + r.Max.X) / 2
		switch half {
		case -1:
			r.Max.X = middle
		case 1:
			r.Min.X = middle
		}
		if half >= 0 {
			at += size
		}
		rects[i] = r
	}
	return rects, halves
}

// Keep the helm in fixed positions as actions become available.
func (gs *GameState) buildButtons() []button {
	if buttons := views[ViewType].buttons; buttons != nil {
		return buttons(gs)
	}
	if hasOverlay() {
		return gs.menuButtons()
	}
	items := gs.actionBarItems()
	buttons := make([]button, 0, len(items))
	tiles, halves := helmTiles(items)
	for i, k := range items {
		if gs.hiddenAtSea(k.label) {
			continue
		}
		r, half := tiles[i], halves[i]
		if ViewType != world.ViewTypeMainMap {
			r, half = actionBarRect.Inset(6), 0
			width := min(220, (r.Dx()-280)/len(items))
			r.Min.X += 260 + width*i
			r.Max.X = r.Min.X + width - 10
			r = r.Inset(10)
		}
		enabled := gs.isEnabled(k)
		buttons = append(buttons, button{rect: r, half: half, label: k.barLabel(), displayLabel: gs.barDisplayLabel(k), icon: commandIcon[k.label], enabled: enabled, disabledReason: k.disabledReason, style: gs.barButtonStyle(k, enabled), action: func() { k.exec(gs) }})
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
		if item.label == "" {
			continue // Drawn elsewhere, like the badge for your ships.
		}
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
	if gs.atTownPage(dockPageBrig) && gs.yard.receipt == "" {
		return []auxHitTarget{
			{rect: image.Rect(80, 85, 448, 586), action: func() { gs.yardKey("F") }},
			{rect: image.Rect(855, 156, 1147, 586), action: func() { gs.yardKey("E") }},
		}
	}
	if gs.atTownPage(dockPageMenu) || gs.atTownPage(dockPageFlags) {
		return nil
	}
	if views[ViewType].draw != nil {
		return nil
	}
	if gs.atQuay() {
		return gs.quayTargets()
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
