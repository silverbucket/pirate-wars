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
	return !gs.fighting() && gs.guided && (ViewType == world.ViewTypeMainMap || ViewType == world.ViewTypeDock && gs.dockPage != dockPagePartWays)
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
			hint := "On the chart (M), select " + name + " by clicking it. For listed ports, cycle with P."
			if len(gs.course.Points) > 0 {
				hint = "Selecting a port replaces your waypoints. " + hint
			} else if gs.markedLead.TownID != gs.job.destination {
				hint += " In port, use Mark destination (J)."
			}
			return "Find your destination", hint
		}
		if title, hint := gs.guideWatchHint(); title != "" {
			return title, hint
		}
		if gs.canPlotPort() {
			return "Set course for " + gs.markedPort().GetName(), "N gives the helm to " + gs.company.helmName() + ". R speeds up the crossing."
		}
	}
	if gs.job.accepted && !gs.canPlotPort() && gs.company.Officer.XP == 0 {
		if gs.company.Duty != navigator {
			return "Switch to navigator", "In Company (K), switch to Navigator (N). Your officer needs 1 XP to plot a route."
		}
		if port != nil {
			return "Train your navigator", "Return to port with Enter. Help your officer to earn the first XP."
		}
	}
	if port == nil {
		return "Back to port", "Use M for the chart. Steer with A and D, sail with 2 and stop with 3."
	}
	return "Your first delivery", "Visit " + port.GetName() + " with Enter. Take a sealed letter to earn gold. The clock stops in port."
}

func (gs *GameState) guideWatchHint() (string, string) {
	leave := ""
	if ViewType == world.ViewTypeDock {
		leave = "Leave dock (Esc). "
		if gs.dockPage != dockPageMenu {
			leave = "Go back to the quay, then Leave dock (Esc). "
		}
	}
	if gs.company.helmsman() == nil && (ViewType != world.ViewTypeDock || gs.canPlotPort() || gs.company.captainCanPlot()) {
		return "Assign a helmsman", leave + "Open Company (K), then Assignments (A). Assign the helm with E and return to sea with K."
	}
	if !gs.canPlotPort() && gs.company.captainCanPlot() {
		return "Plot as captain", leave + "Open the chart (M), press T to plot yourself, then N to set course."
	}
	if !gs.canPlotPort() && gs.company.Officer.XP > 0 {
		return "For automatic sailing", leave + "Open Company (K), choose Navigator (N), then K to return. You can also steer manually."
	}
	if !gs.canPlotPort() {
		if h := gs.company.trainedCompanion(); h != nil {
			return "Choose a navigator", leave + "Open Company (K). Use Next to find " + h.Name + ", then Promote (N) under Navigator."
		}
	}
	return "", ""
}

func (gs *GameState) firstPortHint() (string, string) {
	h := gs.company.Officer
	_, good := h.favor()
	if !gs.job.accepted || gs.markedLead.TownID != gs.job.destination {
		if gs.dockPage != dockPageMenu {
			return "Return to the quay", "Esc takes you back to the harbourmaster."
		}
		if gs.job.destination == "" {
			return "No letter here", "Leave port with Esc. Try another harbour or explore on your own."
		}
		port := gs.towns.GetByID(gs.job.destination).GetName()
		if gs.job.accepted {
			return "Mark destination", "Choose Mark destination (J) to put " + port + " back on your chart."
		}
		return "Take the letter", "Take letter (J) accepts the delivery and marks " + port + " on your chart. It takes no cargo space."
	}
	if title, hint := gs.guideWatchHint(); title != "" {
		return title, hint
	}
	if gs.canPlotPort() {
		if gs.dockPage != dockPageMenu {
			return "Ready to sail", "Esc returns to the quay to check your sailing orders."
		}
		return "Leave port", "Esc returns to your ship. Use N to sail to the marked port."
	}
	if gs.hold.Cargo.Amount(good) == 0 {
		if gs.dockPage != dockPageMerchant {
			return "Train your navigator", fmt.Sprintf("%s needs 1 XP to plot a course. Buy one %s for %dg at the Merchant (M) to give them.", h.Name, good, gs.dockTown.Market().BuyPrice(good))
		}
		price := gs.dockTown.Market().BuyPrice(good)
		if gs.dockTown.Market().Stock(good) == 0 {
			return "Out of stock", "Try another port or plot waypoints on the chart to sail without training."
		}
		if gs.hold.Cargo.FreeSpace() == 0 {
			return "Make room in the hold", "Select spare goods with the arrows and sell with V to free gold and space."
		}
		if gs.spendableGold() < price {
			if gs.hold.Gold >= price {
				return "Gold set aside for wages", gs.purchaseReason(price)
			}
			return fmt.Sprintf("Short %dg for %s", price-gs.hold.Gold, good), "Sell spare goods with V or plot waypoints on the chart without buying anything."
		}
		if economy.AllGoods[gs.merchantSel] != good {
			return "Choose " + good.String(), "Use the up and down arrows to select " + good.String() + " for the favor."
		}
		return "Buy one " + good.String(), "Select quantity 1 and press B to buy. Give it to your navigator to earn 1 XP each."
	}
	if gs.dockPage == dockPageRecruit {
		return "Crew requests", "Open Crew requests (C) to help " + h.Name + "."
	}
	if gs.dockPage != dockPageRequests {
		return "Help " + h.Name, "Open Recruit (H), then Crew requests (C) to give your officer one " + good.String() + "."
	}
	if gs.heroIndex != 0 {
		return "Choose your officer", "Use Previous or Next to select " + h.Name + "."
	}
	return "Train your navigator", "Give one " + good.String() + " with F. Your navigator earns 1 XP and can plot a course."
}

func (gs *GameState) guideRect() image.Rectangle {
	r := image.Rect(18, 542, 487, 688)
	if ViewType == world.ViewTypeDock {
		r = image.Rect(36, 310, 505, 456)
		if !gs.scenicPage() {
			r = image.Rect(20, 250, 316, 396)
		}
	}
	_, detail := gs.firstVoyageHint()
	r.Max.Y = r.Min.Y + 82 + 22*len(wrapTextPixels(detail, r.Dx()-32, gfx.FaceMedium()))
	return r
}

func (gs *GameState) drawGuide(dst *ebiten.Image) {
	if !gs.showGuide() {
		return
	}
	r := gs.guideRect()
	title, detail := gs.firstVoyageHint()
	fillRoundedRect(dst, r, 8, colorNoticeBg)
	strokeRoundedRect(dst, r, 8, 1.3, colorBrass)
	drawTextFace(dst, title, r.Min.X+16, r.Min.Y+12, menuLabel, menuGold)
	drawTextRight(dst, "End guide (Z)", r.Max.X-15, r.Max.Y-28, gfx.FaceSmall(), colorHeading)
	for i, line := range wrapTextPixels(detail, r.Dx()-32, gfx.FaceMedium()) {
		drawTextFace(dst, line, r.Min.X+16, r.Min.Y+42+i*22, gfx.FaceMedium(), colorText)
	}
}
