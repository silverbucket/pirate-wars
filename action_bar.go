package main

import (
	"fmt"
	"image"
	"strings"

	"pirate-wars/cmd/gfx"
	"pirate-wars/cmd/world"
)

// actionBarCaption is the legend line: the view name plus the sail presets and
// admin keys that have no button of their own. Every binding stays visible.
func (gs *GameState) actionBarCaption() string {
	title, keyMap := actionBarContext()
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
	_, keyMap := actionBarContext()
	items := make([]keyItem, 0, len(keyMap))
	for _, k := range keyMap {
		if !k.isBarButton() {
			continue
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
	case "Leave dock":
		if gs.dockPage != dockPageMenu {
			return "Back to dock (Esc)"
		}
	case "Minimap":
		return "Chart (M)"
	case "Exit minimap":
		return "Close chart (M/Enter/Esc)"
	case "Examine left":
		return "Previous (←/H/A)"
	case "Examine right":
		return "Next (→/L/D)"
	case "Pause":
		if gs.paused {
			return "Resume (Space)"
		}
	case "Speed":
		if gs.travelRate > 1 {
			return fmt.Sprintf("Speed %dx (F)", gs.travelRate)
		}
	}
	return ""
}

// barMinWidth reserves consistent width across dynamic label swaps (such as
// Pause/Resume or Speed/Speed 8x) so buttons to the right never shift.
func barMinWidth(k keyItem) int {
	switch k.label {
	case "Pause":
		return buttonContentWidth("Resume (Space)") + buttonPadding*2
	case "Speed":
		return buttonContentWidth("Speed 8x (F)") + buttonPadding*2
	}
	return 0
}

// buildButtons returns every primary tap target for this frame: the action bar
// plus any open overlay screen.
func (gs *GameState) buildButtons() []button {
	items := gs.actionBarItems()
	specs := make([]barSpec, 0, len(items))
	for _, k := range items {
		item := k
		enabled := gs.isEnabled(item)
		groupBreak := ViewType == world.ViewTypeMainMap &&
			(item.label == "More sail" || item.label == "Examine" || item.label == "Pause")
		specs = append(specs, barSpec{
			label:          item.barLabel(),
			displayLabel:   gs.barDisplayLabel(item),
			minWidth:       barMinWidth(item),
			enabled:        enabled,
			disabledReason: item.disabledReason,
			style:          gs.barButtonStyle(item, enabled),
			groupBreak:     groupBreak,
			action:         func() { item.exec(gs) },
		})
	}
	buttons := buttonRow(actionBarRect, specs)

	if hasOverlay() {
		_, overlayButtons := gs.overlayLayout(gs.currentOverlayScreen())
		buttons = append(buttons, overlayButtons...)
	}
	return buttons
}

// topStripItem is a clickable non-button shortcut rendered in the action bar's
// top strip (sail presets on the left, Help and Quit on the right).
type topStripItem struct {
	item keyItem
	rect image.Rectangle
}

// layoutTopStrip computes exact rectangles for top-strip presets and admin links
// so drawing and pointer hit-testing share one authoritative layout.
func (gs *GameState) layoutTopStrip() (pillText, pillSub string, presets, admins []topStripItem) {
	title, keyMap := actionBarContext()
	switch ViewType {
	case world.ViewTypeMiniMap:
		pillText = "WORLD CHART"
	case world.ViewTypeExamine:
		pillText = "EXAMINE"
		if title != "" && title != "Examine" {
			pillSub = title
		}
	default:
		pillText = strings.ToUpper(title)
	}

	topY := actionBarRect.Min.Y + 4
	x := actionBarRect.Min.X + 8
	if pillText != "" {
		pillW := gfx.TextWidthFace(pillText, gfx.FaceMicro()) + 16
		x += pillW + 12
	}
	if pillSub != "" {
		x += gfx.TextWidthFace(pillSub, gfx.FaceSmall()) + 16
	}

	var presetItems, adminItems []keyItem
	for _, k := range keyMap {
		if k.label == "" {
			continue
		}
		switch k.cat {
		case KeyCatSailPreset:
			presetItems = append(presetItems, k)
		case KeyCatAdmin:
			adminItems = append(adminItems, k)
		}
	}

	sf := gfx.FaceSmall()
	kf := gfx.FaceKeycap()
	h := gfx.TextHeightFace(kf) + 6

	if len(presetItems) > 0 {
		x += gfx.TextWidthFace("Sail:", sf) + 8
		for _, p := range presetItems {
			kw := gfx.TextWidthFace(p.keyList(), kf) + 10
			lw := gfx.TextWidthFace(p.label, sf)
			w := kw + 4 + lw + 6
			presets = append(presets, topStripItem{
				item: p,
				rect: image.Rect(x-3, topY-1, x-3+w, topY-1+h),
			})
			x += w + 6
		}
	}

	rx := actionBarRect.Max.X - 8
	admins = make([]topStripItem, len(adminItems))
	for i := len(adminItems) - 1; i >= 0; i-- {
		a := adminItems[i]
		lw := gfx.TextWidthFace(a.label, sf)
		kw := gfx.TextWidthFace(a.keyList(), kf) + 10
		w := kw + 5 + lw + 8
		rx -= w
		admins[i] = topStripItem{
			item: a,
			rect: image.Rect(rx, topY-1, rx+w, topY-1+h),
		}
		rx -= 8
	}
	return pillText, pillSub, presets, admins
}

// buildAuxTargets collects clickable regions for top-strip presets/admin items
// and full-card overlay callouts. Floating banners are resolved dynamically in
// liveAuxTargets so expiring notices never leave a banner unclickable.
func (gs *GameState) buildAuxTargets() []auxHitTarget {
	var out []auxHitTarget
	_, _, presets, admins := gs.layoutTopStrip()
	for _, p := range presets {
		item := p.item
		out = append(out, auxHitTarget{rect: p.rect, action: func() { item.exec(gs) }})
	}
	for _, a := range admins {
		item := a.item
		out = append(out, auxHitTarget{rect: a.rect, action: func() { item.exec(gs) }})
	}
	if hasOverlay() {
		out = append(out, gs.overlayCardTargets(gs.currentOverlayScreen())...)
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
	case world.ViewTypeLoss, world.ViewTypeVoyage, world.ViewTypeLog, world.ViewTypeDock, world.ViewTypeHail, world.ViewTypeHelp, world.ViewTypeQuitConfirm:
		return true
	}
	return false
}
