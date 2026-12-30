package game

import (
	"strings"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/world"
)

// The same English station, Spanish ally and loaded flagship on either
// side of the March treaty. Crane is already on an intercept.
func navyCrossing(t *testing.T) *GameState {
	t.Helper()
	keepView(t)
	ViewType = world.ViewTypeMainMap
	g := oldSea(42)
	onlyPirate(g, g.pirates[busiestLane])
	g.player.SetPos(at(111, 18))
	g.player.SetHeading(common.FacingS)
	g.player.SetSail(sailing.SailFurled)
	g.hold.Cargo.Add(economy.GoodRum, 12)
	g.changeStanding("Spanish", 60)
	advanceTreaties(g, 11)
	g.diplomacy.Channel.Relief = true // Only the French owe direct truce cover.
	g.clock = economy.ClockAt(12*economy.TicksPerMonth - 1)
	p := g.pirate
	p.Ship.SetPos(at(115, 17))
	p.Mode, p.Target, p.Seen, p.Heading = "close", g.player.GetID(), g.player.GetPos(), g.player.GetFacing()
	return g
}

func TestNavalAllianceTurnsCrane(t *testing.T) {
	g := navyCrossing(t)
	g.navyTick()
	if g.navy != nil || !g.pirateClosing() {
		t.Fatal("premature protection")
	}
	next, err := g.snapshot().restore(g.logger)
	if err != nil {
		t.Fatal(err)
	}
	next.paused = false
	next.processTick()
	if next.navy == nil || next.navy.flag != "English" || next.navy.Escort != next.player.GetID() || next.pirate.Target != "" || next.hold.Cargo.Total() != 12 {
		t.Fatalf("missing escort %+v %+v", next.navy, next.pirate)
	}
	s := next.snapshot()
	escort, err := s.restore(next.logger)
	if err != nil || escort.navy.Navigation() != next.navy.Navigation() {
		t.Fatal("escort missing on reload", err)
	}
	escort.paused = false
	for range 120 {
		escort.processTick()
	}
	if escort.navy != nil {
		t.Fatal("escort never returned", escort.navy, escort.clock.CurrentTick(), escort.paused, escort.notice.text, escort.pirate.Mode)
	}
	s.Navy.Nav.Position = s.Player.Position
	if _, err = s.restore(g.logger); err == nil {
		t.Fatal("stacked naval patrol restored")
	}
}

func TestNavyDoesNotJoinDuelOrHelpHostileShip(t *testing.T) {
	g := navyCrossing(t)
	g.changeStanding("English", -50)
	g.calendarAndMarkets()
	g.navyTick()
	if g.navy != nil {
		t.Fatal("hostile station intervened")
	}
	g.changeStanding("English", 110)
	g.pirate.Mode = "fight"
	g.navyTick()
	if g.navy != nil || g.pirate.Mode != "fight" {
		t.Fatal("patrol entered a duel")
	}
}

func TestNavyProtectsTraderAtSignal(t *testing.T) {
	g := navyCrossing(t)
	g.player.SetPos(at(110, 17))
	p := g.pirate
	n := stageShipment(t, g, &g.towns.GetTowns()[0], at(111, 18), "Dutch", economy.GoodCloth, 8)
	onlyPirate(g, p)
	p.Ship.SetPos(at(112, 18))
	p.Mode, p.Target, p.ResolveTick = "signal", n.GetID(), g.clock.CurrentTick()
	g.navyTick()
	g.traderContact()
	if g.navy == nil || g.navy.Escort != n.GetID() || n.TraderAmount() != 8 || p.Target != "" {
		t.Fatal("protected trader robbed")
	}
	g.calendarAndMarkets()
	g.navyTick()
	if g.navy != nil && g.navy.Escort != "" {
		t.Fatal("obsolete alliance retained")
	}
}

func TestNavyReplacesSameTickWarning(t *testing.T) {
	g := navyCrossing(t)
	g.pirate.Mode, g.pirate.Target = "cruise", ""
	g.paused = false
	g.processTick()
	if g.navy == nil || !g.paused || !strings.Contains(g.notice.text, "Escorting your ship") || g.pirateClosing() {
		t.Fatal(g.notice.text)
	}
}

func TestNavyWitnessWithdrawsEscort(t *testing.T) {
	g := navyCrossing(t)
	g.calendarAndMarkets()
	g.navyTick()
	station := g.navy.Station
	n := stageShipment(t, g, g.towns.GetByID(station), at(112, 18), "Spanish", economy.GoodCloth, 8)
	press(g, "H", "Down", "Enter", "Escape")
	if g.navy.Escort != "" || g.navyProtects("English", g.player.GetID()) || g.notoriety != 0 {
		t.Fatal("patrol still protecting aggressor or instant filing")
	}
	g.loseTrader(n)
	next, err := g.snapshot().restore(g.logger)
	if err != nil {
		t.Fatal(err)
	}
	next.navyTick()
	if next.navy != nil || next.notoriety != 10 || next.mail.Reports[0].receipt(station).Witness != "English navy" {
		t.Fatal("missing patrol testimony")
	}
	if next.portProtects(next.towns.GetByID(station), next.player.GetID()) {
		t.Fatal("post instantly forgot attack")
	}
	if _, err = next.snapshot().restore(next.logger); err != nil {
		t.Fatal(err)
	}
}

// The comparison voyage begins nine tiles northwest of Cape Finch with
// Crane five tiles astern. The Spanish truce came from supplying Santa Luz.
func capeFinch(t *testing.T) *GameState {
	t.Helper()
	keepView(t)
	gs := atTitle(t, t.TempDir(), 9)
	if err := gs.openTrial("../../docs/plan/evidence/cf-4-cape-finch.sav"); err != nil {
		t.Fatal(err)
	}
	port := gs.markedPort()
	if port == nil || port.GetName() != "Cape Finch" || !gs.truceCover("Spanish") || !gs.pirateClosing() || gs.navy != nil {
		t.Fatal("expected a pursuit off the Spanish treaty port")
	}
	return gs
}

func TestNavyTreatyPursuit(t *testing.T) {
	gs := capeFinch(t)
	port := gs.markedPort()
	if gs.warshipReach(port) != 14 || tilesApart(gs.pirate.Ship.GetPos(), port.GetPos()) != 14 {
		t.Fatal("the chart should reach the pirate at the edge of treaty waters")
	}
	press(gs, "Space")
	gs.processTick()
	if gs.navy == nil || gs.navy.Station != port.GetID() || gs.navy.Escort != "" || !gs.pirateClosing() {
		t.Fatal("the patrol should have launched but not reached the chase")
	}
	reloadBlockade(t, gs)
	gs.paused = false
	for i := 2; i <= 9; i++ {
		gs.processTick()
		if gs.navy == nil || (gs.navy.Escort == gs.player.GetID()) != (i == 9) {
			t.Fatalf("unexpected intervention on tick %d", i)
		}
	}
	if gs.pirateClosing() || gs.hold.Cargo.Total() != 12 {
		t.Fatal("the escort should have saved the cargo")
	}
}

func TestNavyTreatyBoundaries(t *testing.T) {
	gs := capeFinch(t)
	port := gs.markedPort()
	id := gs.player.GetID()
	atSea, hook := gs.player.GetPos(), gs.pirate.Ship.GetPos()
	outside := at(hook.X-1, hook.Y-1)
	gs.sendGuard(id, atSea, outside)
	gs.sendGuard(id, outside, atSea)
	if gs.navy != nil || gs.watchLimit("Spanish", gs.pirate.Ship.GetID()) != 9 || gs.watchLimit("Dutch", id) != 9 {
		t.Fatal("treaty protection spread to other ships, flags or distant waters")
	}
	gs.diplomacy.Passage.Proof = false
	gs.changeStanding("Spanish", 60)
	gs.sendGuard(id, atSea, hook)
	if !gs.portProtects(port, id) || gs.navy != nil || gs.warshipReach(port) != 9 {
		t.Fatal("ordinary standing should still give nine tiles of cover")
	}
}

func TestNavyTreatyReturn(t *testing.T) {
	gs := capeFinch(t)
	port := gs.markedPort()
	gs.navyTick()
	if gs.navy == nil {
		t.Fatal("missing patrol")
	}
	gs.releasePirate()
	// Put the escort twelve tiles out, with the player one tile farther.
	gs.player.SetPos(at(328, 61))
	gs.navy.SetPos(at(329, 62))
	gs.navy.Escort, gs.navy.Until = gs.player.GetID(), gs.clock.CurrentTick()+60
	reloadBlockade(t, gs)
	gs.navyTick()
	if !gs.underGuard(gs.player.GetID(), gs.player.GetPos()) || gs.navy.Escort == "" {
		t.Fatal("lost the outer escort after reloading")
	}
	gs.diplomacy.Passage = front{Since: gs.month(), Next: gs.month() + firstTalks}
	gs.navyTick()
	if gs.navy == nil || gs.navy.Escort != "" || tilesApart(gs.navy.GetPos(), port.GetPos()) <= 9 {
		t.Fatal("the patrol must leave the captain and return from offshore")
	}
	reloadBlockade(t, gs)
	for i := 0; i < 180 && gs.navy != nil; i++ {
		gs.navyTick()
	}
	if gs.navy != nil {
		t.Fatal("patrol stranded after the truce ended", gs.navy.GetPos())
	}
}
