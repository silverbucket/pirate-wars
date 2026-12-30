package game

import (
	"image"
	"strings"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/sailing"

	"github.com/hajimehoshi/ebiten/v2"
)

const boatsInRange = "The English boats are in range, Captain."

// Only offer the known turn from the west quay. Keep the captain's
// own plotted passage, and leave wind and traffic to the normal helm.
func (gs *GameState) canRoundPier() bool {
	return gs.assaultUnderway() && gs.clock.CurrentTick() >= firstLanding &&
		gs.manual() && len(gs.course.Points) == 0 && !gs.boatAway() &&
		gs.company.helmsman() != nil && gs.atWestBerth() && !gs.inScene() && !gs.resting()
}

func (gs *GameState) roundPier() {
	pier := gs.towns.GetByID(gs.siege.Port).GetPos()
	gs.addWaypoint(common.AddDirection(pier, common.Coordinates{Y: 2}))
	gs.addWaypoint(common.AddDirection(pier, common.Coordinates{X: 1, Y: 1}))
	gs.startCourse()
	if gs.course.Active && gs.paused {
		gs.togglePause()
	}
}

func (gs *GameState) assaultBox() image.Rectangle {
	v := overlayRegion().Inset(16)
	// Keep the panel opposite the attacking boats for the entire wave.
	x := v.Min.X
	if gs.clock.CurrentTick() < firstLanding {
		x = v.Max.X - 435
	}
	return image.Rect(x, v.Max.Y-282, x+435, v.Max.Y)
}

func (gs *GameState) assaultButton(boats bool) image.Rectangle {
	r := gs.assaultBox()
	x := r.Min.X + 17
	if !boats {
		x += 205
	}
	return image.Rect(x, r.Max.Y-104, x+196, r.Max.Y-60)
}

// An early order needs a reply even while the opening instructions are up.
// Keep it readable until Space, then let the lookout call us into range.
func (gs *GameState) reportApproach(boats bool) {
	target, key := "French guns", "E"
	if boats {
		target, key = "English boats", "Q"
	}
	msg := "The " + target + " are still out of range. "
	switch {
	case gs.canRoundPier():
		msg += "Press J to sail east around the pier. When we stop, press " + key + " to see the plan."
	case gs.clock.CurrentTick() >= firstLanding:
		msg += "Sail within three tiles of the eastern beach and press " + key + " to see the plan."
	case gs.course.Active && gs.course.PortID == gs.siege.Port || gs.atWestBerth():
		if gs.paused {
			if gs.course.Active {
				msg += "Press Space to sail in. "
			} else {
				msg += "Press Space to let the boats close in. "
			}
		}
		msg += "When the lookout calls, press " + key + " to see the plan."
	default:
		msg += "Sail within three tiles and press " + key + " to see the plan."
	}
	gs.setNotice(msg)
	gs.notice.landingOrder = true
}

func (gs *GameState) assaultBrief() helmBrief {
	now := gs.clock.CurrentTick()
	s := gs.siege
	a := s.Assault
	w := a.wave(now)
	b := helmBrief{"The siege of Coral Gate", "", shipIcon, menuGold}
	msg := gs.activeNotice()
	switch {
	case gs.paused && gs.notice.landingOrder:
		b.title, b.body = "Out of range", gs.notice.text
	case gs.paused && gs.heldNotice != "" && msg == gs.heldNotice:
		b.body = strings.TrimSuffix(gs.heldNotice, " · Space to resume")
		if gs.heldNotice == boatsInRange+" · Space to resume" {
			b.title = "The boats are in range"
			if !gs.atWestBerth() {
				b.body = "The English are closing in, Captain. We can intercept their boats now. If we let them through, the west wall will fall."
				return b
			}
			b.body = "Captain, we can sink the English boats or silence the French guns. Choose a side to see the plan. We’ll wait for your order to attack. You can also dock and sell ammunition to the fort."
		} else if gs.heldNotice == eastInRange+" · Space to resume" {
			b.title = "The east channel"
			b.body = "An English escort guards the pier. The right boat lands first. " + gs.assaultReport()
			if a.Side == "English" {
				b.body = "A French patrol guards the pier. The right boat lands first. " + gs.assaultReport()
			}
		} else if now == firstLanding {
			b.title = "The west wall fell"
			if a.Repelled {
				b.title, b.ink = "The west wall held!", colorGood
			}
		}
	case msg != "" && !gs.notice.watchSpecific && !strings.HasPrefix(msg, "Arrived at Coral Gate") && msg != "Final waypoint reached":
		b.body = msg
	case gs.paused && now == 0 && gs.course.Active && gs.course.PortID == s.Port:
		b.body = "The English are landing troops at this French fort in two waves. Press Space to sail in. We’ll stop in range so you can study the battle plan before choosing sides."
	case gs.course.Active && gs.course.PortID == s.Port && w == 0:
		b.title = "Closing on the west wall"
		b.body = "We’re sailing to the French quay. When the boats come within three tiles, we can intercept them. If the English break through, the next attack will be harder to stop."
		if gs.paused {
			b.body = "Press Space to resume our course to the French quay. We’ll stop when the English boats come within range."
		}
	case gs.player.GetSail() == sailing.SailFurled && gs.manual() && now == 0:
		b.title = "Our sails are furled"
		b.body = "Captain, we’re stopped. Press N to set a course for the fort, or W to raise sail and steer yourself."
	case a.Shots[w] == 2:
		b.title, b.body, b.ink = "The guns fall silent", gs.assaultReport(), colorGood
		if w == 0 {
			b.body += " The English will send their next wave from the east."
		} else if a.Side == "French" {
			b.body = "Both boats are down. The French will keep the port."
		}
	case gs.canRoundPier() && !(a.Side == "French" && a.holds(w, gs.towns.GetByID(s.Port).Market().Stock(economy.GoodPowder))):
		b.title = "They’re coming from the east"
		b.body = "We can’t reach the second wave from this berth. Give the order to sail east and we’ll round the pier. " + gs.assaultReport()
	case gs.course.Active && w == 1:
		b.title = "The final landing"
		b.body = "We’re under way. " + gs.assaultReport()
	case gs.player.GetSail() == sailing.SailFurled && gs.adjacentDockTown() == nil && gs.assaultRange(a.Side != "English") > 3:
		b.title = "Our sails are furled"
		b.body = "We’re stopped, Captain. Press W to raise sail. " + gs.assaultReport()
		if w == 1 {
			b.body += " Plot a course east of the pier on the chart (M)."
		}
	default:
		b.title = "The west wall"
		if w == 1 {
			b.title = "The final landing"
		}
		b.body = gs.assaultReport()
		if gs.player.GetSail() == sailing.SailFurled && gs.adjacentDockTown() != nil {
			b.body = "We’re anchored at the quay. " + b.body
		}
		if a.Side == "" {
			b.body += " To help the English instead, attack the French battery."
		}
		if gs.adjacentDockTown() == gs.towns.GetByID(s.Port) && a.Side == "French" && !a.holds(w, gs.towns.GetByID(s.Port).Market().Stock(economy.GoodPowder)) {
			b.body += " To supply the fort, dock and sell ammunition."
		}
	}
	return b
}

func (gs *GameState) assaultButtons() []button {
	box := gs.assaultBox()
	var out []button
	add := func(label, key string, r image.Rectangle, style buttonStyle, enabled bool) {
		out = append(out, button{rect: r, enabled: enabled, label: label + " (" + key + ")", style: style, hovered: image.Pt(ebiten.CursorPosition()).In(r), action: func() { gs.handleKeyPress(key) }})
	}
	for _, boats := range []bool{true, false} {
		key, label := "Q", "Defend the French"
		if !boats {
			key, label = "E", "Back the English"
		}
		add(label, key, gs.assaultButton(boats), btnInfo, gs.shotBlocked(boats) == "")
	}
	left := box.Min.X + 17
	y := box.Max.Y - 53
	if gs.canRoundPier() {
		add("Sail east", "J", image.Rect(left, y, left+123, y+36), btnInfo, true)
		left += 131
	}
	if gs.adjacentDockTown() != nil {
		add("Dock", "Enter", image.Rect(left, y, left+119, y+36), btnGhost, true)
	} else if gs.manual() && gs.player.GetSail() == sailing.SailFurled {
		add("Raise sail", "W", image.Rect(left, y, left+135, y+36), btnGhost, true)
	}
	label := "Pause"
	if gs.paused {
		label = "Resume"
		if gs.clock.CurrentTick() == 0 && gs.course.Active && gs.course.PortID == gs.siege.Port {
			label = "Sail to the fort"
		}
	}
	right := box.Max.X - 17
	width := 143
	if label == "Sail to the fort" {
		width = 182
	}
	add(label, "Space", image.Rect(max(left, right-width), y, right, y+36), btnPrimary, true)
	return out
}

func (gs *GameState) drawAssaultOrders(dst *ebiten.Image) {
	r := gs.assaultBox()
	brief := gs.assaultBrief()
	r.Min.Y -= brief.extraHeight(r.Dx())
	drawHelmBrief(dst, r, brief)
	now := gs.clock.CurrentTick()
	due := gs.siege.landingDue(now)
	wave := "First"
	if now >= firstLanding {
		wave = "Final"
	}
	drawTextFace(dst, wave+" landing in "+gs.daysLeft(due), r.Min.X+18, r.Max.Y-128, gfx.FaceSmall(), menuGold)
	drawTextRight(dst, counted(gs.roundsAboard(), "round")+" aboard", r.Max.X-18, r.Max.Y-128, gfx.FaceSmall(), colorTextMuted)
	for i, b := range gs.assaultButtons() {
		if i >= 2 {
			gs.drawMenuButton(dst, b)
			continue
		}
		boats := i == 0
		reason := gs.shotBlocked(boats)
		ink := colorTextMuted
		if b.enabled {
			reason = "Plan the attack"
			if boats {
				reason = "Plan the defence"
			}
			ink = colorGood

		}
		name, key, _ := splitButtonLabel(b.label)
		drawCard(dst, b.rect, 5, colorBgDeep, ink)
		x, y := b.rect.Min.X, b.rect.Min.Y
		drawKeycap(dst, key, x+8, y+9, b.enabled)
		drawTextFace(dst, name, x+40, y+4, gfx.FaceSmall(), colorText)
		drawTextFace(dst, reason, x+40, y+23, gfx.FaceSmall(), ink)
	}
}
