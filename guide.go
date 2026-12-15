package main

import (
	"fmt"
	"image"

	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/gfx"
	"pirate-wars/cmd/world"

	"github.com/hajimehoshi/ebiten/v2"
)

// Use a short, tested first crossing. The captain can keep playing the same
// world after delivery, with ordinary prices, wages and weather throughout.
func (gs *GameState) beginGuide() {
	gs.replaceVoyage(newVoyage(gs.logger, 42))
	gs.guided = true
	ViewType = world.ViewTypeMainMap
}

func (gs *GameState) showGuide() bool {
	return gs.guided && (ViewType == world.ViewTypeDock || ViewType == world.ViewTypeMainMap)
}

func (gs *GameState) firstVoyageHint() (string, string) {
	if gs.company.Deliveries > 0 {
		if gs.dockPage != dockPageMenu {
			return "Letter delivered", "Esc returns to the quay. Leave port to finish the guide."
		}
		return "Letter delivered", fmt.Sprintf("You earned %dg. Leave port (Esc), then V to save or check your career.", gs.courierPaid)
	}
	if ViewType == world.ViewTypeDock {
		return gs.firstPortHint()
	}
	if gs.paused {
		return "Voyage paused", "Press Space to resume. The guide will follow your progress."
	}
	port := gs.adjacentDockTown()
	if gs.job.accepted && port != nil && port.GetID() == gs.job.destination {
		return "Collect your pay", "Enter visits " + port.GetName() + " and delivers the letter."
	}
	if gs.course.Active {
		return "Under way", "The watch steers. R toggles fast travel. Space pauses. V opens save and load."
	}
	if gs.job.accepted {
		if gs.markedLead.TownID != gs.job.destination || len(gs.course.Points) > 0 {
			name := gs.towns.GetByID(gs.job.destination).GetName()
			return "Find your destination", "On the chart (M), tap " + name + " to replace the course. Or restore the letter with J in port."
		}
		if title, hint := gs.guideWatchHint(); title != "" {
			return title, hint
		}
		if gs.canPlotPort() {
			return "Set course for " + gs.markedPort().GetName(), "N gives the helm to " + gs.company.helmName() + ". R speeds up the crossing."
		}
	}
	if port == nil {
		return "Back to port", "Use M for the chart. Steer with A and D, sail with 2 and stop with 3."
	}
	if gs.job.accepted {
		return "Earn plotting experience", "Return to port with Enter. Help your officer to earn the first XP."
	}
	return "Your first delivery", "Visit " + port.GetName() + " with Enter. Take a sealed letter to earn gold. The clock stops in port."
}

// A sealed letter locks the first officer's duty. A favor also earns the
// captain experience, so a quartermaster can stay on duty for the crossing.
func (gs *GameState) guideWatchHint() (string, string) {
	leave := ""
	if ViewType == world.ViewTypeDock {
		leave = "Esc to leave port. "
	}
	if gs.company.helmsman() == nil {
		return "Assign a helmsman", leave + "Use K, A, E to put your officer at the helm. K returns to sea."
	}
	if !gs.canPlotPort() && gs.company.captainCanPlot() {
		return "Plot as captain", leave + "Open the chart (M), press T to plot yourself, then N to set course."
	}
	return "", ""
}

func (gs *GameState) firstPortHint() (string, string) {
	h := gs.company.Officer
	_, good := h.favor()
	if !gs.job.accepted || gs.markedLead != gs.job.mark() {
		if gs.dockPage != dockPageMenu {
			return "Return to the quay", "Esc takes you back to the harbourmaster."
		}
		if gs.job.destination == "" {
			return "No letter here", "Leave port with Esc. Try another harbour or explore on your own."
		}
		return "Mark the destination", "J marks " + gs.towns.GetByID(gs.job.destination).GetName() + " on the chart. The letter takes no cargo space."
	}
	if gs.canPlotPort() || gs.company.captainCanPlot() {
		if gs.dockPage != dockPageMenu {
			return "Ready to sail", "Esc returns to the quay to check your sailing orders."
		}
		if title, hint := gs.guideWatchHint(); title != "" {
			return title, hint
		}
		return "Leave port", "Esc returns to your ship. Use N to sail to the marked port."
	}
	if gs.hold.Cargo.Amount(good) == 0 {
		if gs.dockPage != dockPageMerchant {
			return "Train your officer", "Open Merchant (M). Buy one " + good.String() + " for " + h.Name + "’s favor."
		}
		if gs.hold.Cargo.FreeSpace() == 0 || gs.spendableGold() < gs.dockTown.Market().BuyPrice(good) {
			return "Make room in the hold", "Select spare goods with the arrows and sell with V to free gold and space."
		}
		if economy.AllGoods[gs.merchantSel] != good {
			return "Choose " + good.String(), "Use the up and down arrows to select " + good.String() + " for the favor."
		}
		return "Buy one " + good.String(), "Select quantity 1 and press B to buy. A favor gives you both 1 XP."
	}
	if gs.dockPage != dockPageRecruit {
		return "Help " + h.Name, "Open Recruit (H) to give your officer one " + good.String() + "."
	}
	if gs.heroIndex != 0 {
		return "Choose your officer", "Use the arrows to select " + h.Name + "."
	}
	return "Earn the first XP", "Give one " + good.String() + " with F. You earn 1 XP and can plot a port route."
}

func guideRect() image.Rectangle {
	if ViewType == world.ViewTypeDock {
		return image.Rect(36, 375, 505, 493)
	}
	return image.Rect(18, 570, 487, 688)
}

func (gs *GameState) drawGuide(dst *ebiten.Image) {
	if !gs.showGuide() {
		return
	}
	r := guideRect()
	title, detail := gs.firstVoyageHint()
	fillRoundedRect(dst, r, 8, colorNoticeBg)
	strokeRoundedRect(dst, r, 8, 1.3, colorBrass)
	drawTextFace(dst, title, r.Min.X+16, r.Min.Y+12, menuLabel, menuGold)
	drawTextRight(dst, "End guide (Z)", r.Max.X-15, r.Min.Y+12, gfx.FaceSmall(), colorHeading)
	for i, line := range wrapTextPixels(detail, r.Dx()-32, gfx.FaceMedium()) {
		drawTextFace(dst, line, r.Min.X+16, r.Min.Y+42+i*22, gfx.FaceMedium(), colorText)
	}
}
