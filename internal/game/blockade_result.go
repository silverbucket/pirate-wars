package game

import (
	"fmt"
	"image"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
)

// A successful crossing and a successful defence are separate events.
// Only the count at dawn can decide who keeps the port.
type gateReport struct {
	success             bool
	title, detail, next string
	icon                menuIcon
}

func (gs *GameState) crossingReport(c rules.ChannelView) gateReport {
	d := gs.duel
	if d.escort != nil {
		return d.escortReport()
	}
	r := d.fight.Result()
	you, them := settled(r)
	switch {
	case you.Outcome != rules.Afloat:
		_, line := d.ending()
		return gateReport{false, "You lost your ship.", line, d.passage, skullIcon}
	case them.Outcome != rules.Afloat:
		line := "Thorne’s brig can no longer stop ships entering Coral Gate."
		if d.escortThanks != "" {
			line = "You freed the powder ship.  ·  " + d.escortThanks
		}
		return gateReport{true, "You broke the blockade!", line, d.passage, shipIcon}
	case c.Landed:
		line := "The merchant slipped past Thorne."
		if r.Cause == rules.Alongside {
			line = "Both sloops reached the quay."
		} else if r.Cause == rules.Repulsed {
			line = "Thorne stopped you, but the merchant got through."
		}
		if d.escortThanks != "" {
			line += "  ·  " + d.escortThanks
		}
		return gateReport{true, "The powder ship got through!", line, d.passage, powderIcon}
	case r.Cause == rules.Alongside:
		line := "Your powder is still aboard. The fort needs it ashore."
		if gs.hold.Cargo.Amount(economy.GoodPowder) == 0 {
			line = "You slipped past the brig with no powder in your hold."
		}
		return gateReport{true, "You reached Coral Gate!", line, d.passage, anchorIcon}
	case r.Cause == rules.Repulsed:
		return gateReport{false, "Thorne turned you back.", "His brig crossed your bow. Your powder is still aboard.", d.passage, shipIcon}
	default:
		return gateReport{false, "The blockade still holds.", passageReport(r.Cause), d.passage, shipIcon}
	}
}

func (gs *GameState) defenceReport() gateReport {
	if gs.siege.Assault.Active {
		return gs.assaultResult()
	}
	s := gs.siege
	p := gs.towns.GetByID(s.Port)
	if s.Run.Ship != "" {
		held := s.Assessed >= fortPowder
		result := " fell."
		if held {
			result = " held!"
		}
		line := fmt.Sprintf("At dawn the fort had %d of %d crates. The %s hold the harbour.", s.Assessed, fortPowder, p.GetFlag())
		if s.helped() {
			line += " " + gs.siegeCredit()
		}
		return gateReport{held, p.GetName() + result, s.Run.account(), line, bellIcon}
	}
	if s.helped() {
		line := "Your powder kept the fort’s guns firing."
		if s.Landed {
			line = "The ship you protected delivered the powder."
		}
		return gateReport{true, p.GetName() + " held!", line, "The garrison fires a salute in your honour.  ·  " + gs.siegeCredit(), bellIcon}
	}
	if s.Assessed >= fortPowder {
		line := fmt.Sprintf("The fort had all %d crates of powder it needed by dawn on %s.", fortPowder, dueDate(s.Deadline))
		return gateReport{true, p.GetName() + " held!", line, "The " + p.GetFlag() + " flag still flies over the fort.", bellIcon}
	}
	line := fmt.Sprintf("By dawn on %s the fort had only %d of the %d crates it needed.", dueDate(s.Deadline), s.Assessed, fortPowder)
	if s.Assessed == 0 {
		line = "The fort had no powder left at dawn on " + dueDate(s.Deadline) + "."
	}
	return gateReport{false, p.GetName() + " fell.", line, "The garrison surrendered. The " + p.GetFlag() + " now control the harbour.", bellIcon}
}

// Keep the next order visible while the captain is back at the helm.
// Read the market again after the days spent patching up or a dock visit.
func (gs *GameState) blockadeHint() (string, func()) {
	if gs.blockade.ID == "" || !gs.paused || ViewType != world.ViewTypeMainMap || !gs.siegePending() || gs.course.Active {
		return "", nil
	}
	p := gs.towns.GetByID(gs.siege.Port)
	if p.Market().Stock(economy.GoodPowder) >= fortPowder {
		return "Coral Gate has enough powder. Press Space to let time pass until " + dueDate(gs.siege.Deadline) + ".", gs.togglePause
	}
	if gs.adjacentDockTown() == p && gs.hold.Cargo.Amount(economy.GoodPowder) > 0 {
		return "Your powder is still aboard. Press Enter to dock at Coral Gate, then M to sell it.", func() { gs.tryOpenDock() }
	}
	if gs.player.GetPos() == gs.blockade.Roads && gs.markedPort() == p {
		return "The blockade still holds. Press N to plot another run, then Space to sail.", func() { gs.handleKeyPress("N") }
	}
	return "", nil
}

func (r gateReport) song() string {
	if r.success {
		return "victory"
	}
	return "lost-ship"
}

var crossingPanel = image.Rect(244, 564, 1036, 792)

func defencePanel() image.Rectangle {
	mid := viewportRect.Min.X + viewportRect.Dx()/2
	return image.Rect(mid-396, 16, mid+396, 244)
}

func (r gateReport) draw(dst *ebiten.Image, box image.Rectangle) {
	mid, top := box.Min.X+box.Dx()/2, box.Min.Y
	drawBoard(dst, box)
	fillRect(dst, box.Inset(12), nrgba(4, 20, 24, 226))
	ink := colorDanger
	if r.success {
		ink = colorGood
	}
	strokeRect(dst, box.Inset(12), colorBrass)
	r.icon.draw(dst, box.Min.X+39, top+24, 60)
	drawTextCentered(dst, r.title, mid, top+23, menuHeading, ink)
	ornament(dst, mid, top+79, 235)
	drawTextCentered(dst, r.detail, mid, top+93, gfx.FaceTitle(), colorText)
	drawTextCentered(dst, r.next, mid, top+130, gfx.FaceHeading(), menuGold)
}

func gateContinue(box image.Rectangle) image.Rectangle {
	mid := box.Min.X + box.Dx()/2
	return image.Rect(mid-126, box.Max.Y-63, mid+126, box.Max.Y-26)
}
