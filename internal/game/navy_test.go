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
