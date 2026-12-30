package game

import (
	"encoding/json"
	"strings"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestHarbourWorks(t *testing.T) {
	g := harbourStart(t, true)
	p := g.adjacentDockTown()
	at, _ := p.Waterfront()
	channel := false
	for _, d := range common.Directions {
		c := common.AddDirection(at, d)
		if g.world.DeepApproach(c) && g.towns.AdjacentTown(c, g.world) == p {
			channel = true
		}
	}
	if !channel {
		t.Fatal("crane is behind a shoal")
	}
	p.Harbour.DeepQuay = town.Idle
	if g.adjacentDockTown() != nil || g.offshorePort() != p {
		t.Fatal("large ship used an idle deepwater quay")
	}
	press(g, "Enter")
	if ViewType != world.ViewTypeOffshore {
		t.Fatal("no way to trade from anchor")
	}
	press(g, "Escape")
	p.Harbour.DeepQuay = town.Developed
	press(g, "Enter", "M", "Down", "Right", "Right", "Right", "Right", "V", "I")
	if g.dockPage != dockPageWorks {
		t.Fatal("missing harbour panel")
	}
	checkChoiceLayout(t, g, g.worksScreen())
	for _, word := range []string{"Warehouse", "Cargo quay", "Deepwater quay", "Boatyard", "Shipyard", "Each ship comes without a crew"} {
		if !strings.Contains(screenText(g.worksScreen()), word) {
			t.Fatal("missing", word, screenText(g.worksScreen()), p.Harbour)
		}
	}
	n, gold := len(g.prizes), g.hold.Gold
	press(g, "4")
	if len(g.prizes) != n || gold != g.hold.Gold {
		t.Fatal("overdrew the purse")
	}
	press(g, "Left", "1", "Enter", "Right", "1", "1")
	if len(g.prizes) != n || gold != g.hold.Gold || !strings.Contains(screenText(g.worksScreen()), "Buy a sloop for 80 gold?") {
		t.Fatal("purchase bypassed the yard or confirmation")
	}
	press(g, "Escape", "Enter", "1", "Enter")
	boat := g.shownShip()
	if ViewType != world.ViewTypeShips || boat == nil || boat.Vessel.Hull != ship.Sloop || boat.Port != p.GetID() || boat.Order != berthed || boat.Hands != 0 || g.hold.Gold != gold-sloopValue {
		t.Fatal("consort was not delivered empty at the quoted price")
	}
	press(g, "Right", "W", "Enter")
	if boat.Hands != 1 || boat.Order != withYou {
		t.Fatal("cannot crew and sail the new boat")
	}
	g.hold.Gold = 1000
	press(g, "3", "Enter", "Right", "Right", "3", "Enter")
	if g.shownShip().Vessel.Hull != ship.Merchantman || len(g.prizes) != n+2 || g.hold.Gold != 700 {
		t.Fatal("shipyard failed to build a merchantman")
	}
	if _, err := g.snapshot().restore(g.logger); err != nil {
		t.Fatal(err)
	}
}

func TestHarbourShallowYard(t *testing.T) {
	g := harbourStart(t, false)
	p := g.offshorePort()
	g.player.SetPos(berthAt(t, g, p.GetID()))
	g.flagship = ship.New(ship.Sloop)
	g.stowHold()
	g.hold.Gold = 1000
	press(g, "Enter", "S", "I")
	if g.dockPage != dockPageWorks {
		t.Fatal("missing shipwright link")
	}
	checkChoiceLayout(t, g, g.worksScreen())
	if text := screenText(g.worksScreen()); strings.Contains(text, "Shipyard") || strings.Contains(text, "Deepwater") {
		t.Fatal(text)
	}
	press(g, "3", "4")
	if len(g.prizes) != 2 || g.hold.Gold != 1000 {
		t.Fatal("ordered a large hull in shallow water")
	}
	press(g, "2", "Enter")
	if len(g.prizes) != 3 || g.shownShip().Vessel.Hull != ship.Brig || g.hold.Gold != 880 {
		t.Fatal("no brig at the boatyard")
	}
}

func TestHarbourOldBooks(t *testing.T) {
	g := harbourStart(t, true)
	s := g.snapshot()
	for _, id := range []string{"t145327", "t097102"} {
		var h town.Harbour
		if err := json.Unmarshal([]byte(`{"Quay":1,"Opening":9,"Months":2,"Supplied":1}`), &h); err != nil {
			t.Fatal(err)
		}
		s.Harbours[id] = h
	}
	next, err := s.restore(g.logger)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"t145327", "t097102"} {
		p := next.towns.GetByID(id)
		h := p.Harbour
		if h.Quay != town.Developed || h.Warehouse != town.Developed || (h.DeepQuay == town.Developed) != p.Deep() || h.LegacyQuay != town.Landing || h.Supplied != 1 || h.Months != 2 {
			t.Fatal("old books lost benefits", h)
		}
		was := npc.Sighting(p, "Ada", 1)
		p.Harbour.Warehouse = town.Idle
		p.Harbour.Quay = town.Idle
		if !strings.Contains(g.tradeReport(p, was.Facilities), "were open") {
			t.Fatal("sighting changed")
		}
	}
	id := "t145327"
	for _, bad := range []town.Harbour{
		{Facilities: town.Facilities{Shipyard: town.Developed}},
		{Facilities: town.Facilities{DeepQuay: town.Idle}},
		{Facilities: town.Facilities{Warehouse: 99}},
		{Months: 1, Loaded: 2},
	} {
		s.Harbours[id] = bad
		if _, err := s.restore(g.logger); err == nil {
			t.Fatal("accepted impossible works", bad)
		}
	}
}

func TestHarbourTraffic(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	g := newVoyage(zap.NewNop().Sugar(), 42)
	for season := 1; season <= 14; season++ {
		g.months.remaining = town.SeasonMonths * economy.TicksPerMonth
		for g.months.remaining > 0 {
			g.advanceMonths(g.months.remaining)
		}
		for _, p := range g.towns.GetTowns() {
			h := p.Harbour
			if h.Shipyard == town.Developed && h.Warehouse == town.Developed && h.Quay == town.Developed && h.DeepQuay == town.Developed && h.Boatyard == town.Developed {
				t.Logf("%s has all five facilities after %d months of ordinary traffic", p.GetName(), g.month())
				return
			}
		}
	}
	t.Fatal("no naturally developed deep port")
}

func TestHarbourHandling(t *testing.T) {
	for _, buy := range []bool{false, true} {
		var ready int
		for _, q := range []town.Facility{town.Developed, town.Idle} {
			g := harbourStart(t, false)
			port := g.offshorePort()
			port.Harbour.Quay = q
			press(g, "Enter", "Up")
			if buy {
				press(g, "B")
			}
			press(g, "Enter")
			for i := 0; i < 100 && !g.crossing.Returning; i++ {
				sailTick(g)
			}
			if g.crossing.Traded != 5 {
				t.Fatal("missing trade", g.crossing)
			}
			if q == town.Idle {
				if g.crossing.Handling != economy.TicksPerDay/4 {
					t.Fatal("missing handling time")
				}
				gold := g.hold.Gold
				next, err := g.snapshot().restore(g.logger)
				if err != nil {
					t.Fatal(err)
				}
				g = next
				g.paused = false
				for range economy.TicksPerDay / 4 {
					sailTick(g)
				}
				if g.hold.Gold != gold || g.crossing.Handling != 0 {
					t.Fatal("reload replayed the trade")
				}
			}
			for i := 0; i < 100 && g.boatAway(); i++ {
				sailTick(g)
			}
			if g.boatAway() {
				t.Fatal("failed to return")
			}
			if q == town.Developed {
				ready = g.clock.CurrentTick()
			} else if g.clock.CurrentTick() != ready+economy.TicksPerDay/4 {
				t.Fatal("quay did not save a quarter day")
			}
		}
	}
}
