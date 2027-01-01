package game

import (
	"fmt"
	"image"
	"math"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
)

// Leave one side of the painting open for the captain and the subject of
// the order. The panel retains its full width, including on small screens.
func (gs *GameState) captainScene() bool {
	switch ViewType {
	case world.ViewTypeDock:
		return gs.dockTown != nil && !gs.atTownPage(dockPageMenu) && !gs.atQuay() && !gs.atTavern() && !gs.atTownPage(dockPageFlags)
	case world.ViewTypeCrew:
		return gs.companyPage != crewPage && gs.companyPage != captainPage && gs.companyPage != yearsPage
	case world.ViewTypeCreator, world.ViewTypeMutiny, world.ViewTypeToll, world.ViewTypePetition:
		return true
	case world.ViewTypeHail:
		return gs.hailedTrader() == nil
	}
	return false
}

// Both broadsides, using the same rounding for damaged guns as combat.
func hailGuns(v ship.Ship) int {
	return 2 * (rules.ShipView{Hull: battleHulls[v.Hull], G: float64(v.G)}).WorkingGuns()
}

func (gs *GameState) drawPlayerCaptain(dst *ebiten.Image, cx, bottom, size int) {
	name, face := gs.company.Captain, gs.face(gs.company.Command.ID)
	if ViewType == world.ViewTypeCreator {
		name, face = gs.creator.name, gs.creator.face
	}
	gs.drawCutout(dst, face, cx-size/2, bottom-size, size, 1, 1)
	half := max(size/2, 126)
	detail := "You  ·  " + gs.flagshipLabel()
	if ViewType == world.ViewTypeHail {
		detail += fmt.Sprintf("  ·  %d guns", hailGuns(gs.flagship))
	}
	drawPlate(dst, image.Rect(cx-half, bottom-size, cx+half, bottom), "Captain "+name, detail, "", menuGold, nil)
}

func (gs *GameState) drawCaptainScene(dst *ebiten.Image, panel image.Rectangle) {
	r := panel.Inset(-12)
	fillRoundedRect(dst, r.Add(image.Pt(4, 7)), 10, nrgba(1, 8, 12, 100))
	fillRoundedRect(dst, r, 10, nrgba(4, 24, 29, 235))
	strokeRoundedRect(dst, r, 10, 1.5, colorBrass)
	strokeRoundedRect(dst, r.Inset(5), 6, 1, colorBrassDim)
	cx, bottom := (r.Min.X-8)/2, actionBarRect.Min.Y
	size := min(376, cx*2-18)
	if ViewType == world.ViewTypeMutiny || ViewType == world.ViewTypeCrew && (gs.companyPage == supperPage || gs.companyPage == talkPage || gs.companyPage == homecomingPage) {
		size = min(216, size)
	}
	lift := 0
	if !gs.settings.ReducedMotion {
		lift = int(3 * math.Sin(float64(ebiten.Tick())/29))
	}
	gs.drawPlayerCaptain(dst, cx, bottom, size)
	base := bottom - size - 8
	if gs.atTownPage(dockPageMerchant) {
		g := economy.AllGoods[gs.merchantSel]
		fillRoundedRect(dst, image.Rect(cx-76, base-232, cx+76, base-80), 68, nrgba(4, 24, 29, 212))
		cargoIcon(g).draw(dst, cx-62, base-216+lift, 124)
		drawPlate(dst, image.Rect(cx-size/2, base-100, cx+size/2, base), g.Label(), fmt.Sprintf("%d aboard  ·  Room for %d more", gs.hold.Cargo.Amount(g), gs.hold.Cargo.Fits(g)), "", colorBrass, nil)
		return
	}
	if ViewType == world.ViewTypeToll {
		fillRoundedRect(dst, image.Rect(cx-141, base-310, cx+141, base-32), 24, nrgba(4, 26, 34, 217))
		drawShip(dst, "quay-sloop.png", float64(cx-129), float64(base-293+lift), 258)
		drawPlate(dst, image.Rect(cx-size/2, base-112, cx+size/2, base), gs.pirate.Ship.GetName(), "Pirate sloop  ·  "+gs.pirateLoad(), "", colorWarn, nil)
		return
	}
	if !gs.atTownPage(dockPageShipwright) && !gs.atTownPage(dockPageStores) {
		return
	}
	// A refit changes the line under the ship as soon as the yard is paid.
	fillRoundedRect(dst, image.Rect(cx-141, base-310, cx+141, base-40), 24, nrgba(5, 30, 40, 179))
	drawShip(dst, "quay-flagship.png", float64(cx-138), float64(base-303+lift), 276)
	rig := "Standard sails"
	if gs.flagship.Fittings.FineSails {
		rig = "Fine sails"
	}
	if gs.company.Capstan {
		rig += "  ·  Geared capstan"
	}
	drawPlate(dst, image.Rect(cx-size/2, base-120, cx+size/2, base), gs.flagshipLabel(), rig, fmt.Sprintf("Hull %d%%  ·  %s", gs.flagship.H, countHands(gs.company.aboardHands())), colorBrass, colorText)
}
