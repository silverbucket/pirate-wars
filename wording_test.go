package main

import (
	"strings"
	"testing"

	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/gfx"
	payload "pirate-wars/cmd/hail"
	"pirate-wars/cmd/npc"
	"pirate-wars/cmd/world"

	"go.uber.org/zap"
)

// Full sentences are longer than the shorthand they replaced. Check that real
// port and captain names still fit, with every tavern offer on the table.
func TestPlainWordingFits(t *testing.T) {
	keepView(t)
	deals := 0
	for seed := range uint64(16) {
		ViewType = world.ViewTypeMainMap
		gs := newVoyage(zap.NewNop().Sugar(), seed)
		gs.handleKeyPress("Enter")
		if gs.dockTown == nil {
			continue
		}
		for _, page := range []dockPage{dockPageBuyers, dockPageFlags, dockPageShipwright, dockPageMerchant} {
			gs.openDockPage(page)
			checkChoiceLayout(t, gs, gs.dockOverlayScreen())
		}
		gs.contrabandOpen = true
		gs.openTavern()
		checkChoiceLayout(t, gs, gs.dockOverlayScreen())
		lead := gs.tavernRumor
		if lead.Deal == "" {
			continue
		}
		deals++
		row := func() overlayRow {
			for _, r := range gs.dockOverlayScreen().rows {
				if r.text == lead.Deal {
					return r
				}
			}
			t.Fatalf("seed %d doesn't explain %q", seed, lead.Text)
			return overlayRow{}
		}
		if r := row(); !strings.HasPrefix(r.subtext, "Seen ") || !strings.HasSuffix(r.subtext, lead.Detail) || !strings.Contains(r.detail, gs.towns.GetByID(lead.TownID).GetName()) {
			t.Fatalf("seed %d: %+v", seed, r)
		}
		gs.markRumor()
		checkChoiceLayout(t, gs, gs.dockOverlayScreen())
		if r := row(); !strings.Contains(r.detail, "Marked") {
			t.Fatalf("seed %d doesn't show the mark: %q", seed, r.detail)
		}
		// The helm shows two lines.
		if lines := wrapTextPixels(lead.HelmNote(gs.clock), sidePanelRect.Dx()-40, gfx.FaceSmall()); len(lines) > 2 {
			t.Errorf("seed %d helm note cuts off: %q", seed, lines)
		}
	}
	if deals == 0 {
		t.Fatal("no seed produced a priced rumour")
	}
}

func TestPlainEncounterWordingFits(t *testing.T) {
	keepView(t)
	visit := func() (*GameState, *npc.Npc) {
		ViewType = world.ViewTypeMainMap
		gs := newVoyage(zap.NewNop().Sugar(), 42)
		return gs, stageTrader(t, gs, 12)
	}
	hail := func(gs *GameState, ship *npc.Npc, want string) {
		t.Helper()
		ViewType = world.ViewTypeHail
		gs.hailData = payload.PayloadFromNPC(ship)
		checkChoiceLayout(t, gs, gs.hailOverlayScreen())
		if text := gs.demandRow(ship).subtext + gs.demandRow(ship).detail; !strings.Contains(text, want) {
			t.Errorf("got %q, want %q", text, want)
		}
	}
	gs, ship := visit()
	hail(gs, ship, "+10 infamy")
	gs.commission = "French"
	hail(gs, ship, "lose your letter")
	gs.issueLetter("English")
	hail(gs, ship, "no infamy (your letter)")
	gs.changeStanding("French", -40)
	hail(gs, ship, "−12 French standing")

	gs, ship = visit()
	ship.AnswerDemand(99)
	hail(gs, ship, "only do this once")

	gs, ship = visit()
	ship.AnswerDemand(0)
	gs.clock = economy.ClockAt(2*economy.TicksPerMonth - 1)
	gs.trip.Due = gs.clock.CurrentTick() + 1
	hail(gs, ship, "Payday passes. Recalls your shore party.")

	// Sloop reports use the same rows at the fleet page.
	gs, _ = visit()
	gs.handleKeyPress("Enter")
	gs.openDockPage(dockPageFleet)
	f := &gs.fleet
	reports := overlayScreen{title: "Fleet"}
	for _, r := range []tradeSloop{
		{},
		{RaidIssuer: "English"},
		{RaidIssuer: "English", Delivered: true},
		{RaidIssuer: "English", RaidShip: "x"},
		{RaidIssuer: "English", RaidShip: "x", Units: 5},
		{RaidIssuer: "English", RaidShip: "x", Units: 5, Delivered: true, Proceeds: 40},
	} {
		*f = r
		reports.rows = append(reports.rows, gs.raidReport(6)[0])
		if len(reports.rows) == 3 {
			checkChoiceLayout(t, gs, reports)
			reports.rows = nil
		}
	}
	for _, m := range []tradeSloop{{}, {Delivered: true, Proceeds: 10}, {ReturnPort: "x"}} {
		*f = m
		reports.rows = append(reports.rows, gs.patrolRow(6))
	}
	checkChoiceLayout(t, gs, reports)
}
