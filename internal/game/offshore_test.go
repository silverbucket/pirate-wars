package game

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func harbourStart(t *testing.T, deep bool) *GameState {
	t.Helper()
	keepView(t)
	ViewType = world.ViewTypeMainMap
	g := newVoyage(zap.NewNop().Sugar(), 42)
	g.saves.dir = t.TempDir()
	g.flagship = ship.New(ship.Frigate)
	g.company.Hands = 64
	g.company.Officers[0].XP = 1
	g.company.Captain = "Ada North"
	g.stowHold()
	loc, id := at(148, 323), "t145327"
	if deep {
		loc, id = at(98, 101), "t097102"
	}
	port := g.towns.GetByID(id)
	if port.Deep() != deep || !g.world.DeepApproach(loc) {
		t.Fatal("the geography changed")
	}
	port.Harbour.Facilities = town.Facilities{Warehouse: town.Developed, Quay: town.Developed, Boatyard: town.Developed}
	if deep {
		port.Harbour.DeepQuay, port.Harbour.Shipyard = town.Developed, town.Developed
	}
	g.player.SetPos(loc)
	g.player.SetHeading(common.FacingS)
	g.player.SetSail(sailing.SailFurled)
	g.hold.Cargo.Add(port.Industry().Demand, 10)
	g.prizes = []*prizeShip{
		{ID: g.shipIDs.Next(), Name: "Tern", Vessel: ship.New(ship.Sloop), Hands: 7, Position: at(loc.X-1, loc.Y), Heading: common.FacingSW},
		{ID: g.shipIDs.Next(), Name: "Swift", Vessel: ship.New(ship.Brig), Hands: 16, Position: at(loc.X+1, loc.Y-1), Heading: common.FacingSW},
	}
	g.countPrizeHands()
	return g
}

func TestHarbourTrade(t *testing.T) {
	for _, deep := range []bool{false, true} {
		g := harbourStart(t, deep)
		p := g.towns.GetByID("t145327")
		if deep {
			p = g.towns.GetByID("t097102")
			if g.adjacentDockTown() != p || g.offshorePort() != nil {
				t.Fatal("the frigate cannot dock")
			}
			press(g, "Enter", "M")
			if g.dockTown != p || g.dockPage != dockPageMerchant {
				t.Fatalf("direct trade failed, view %d", ViewType)
			}
			press(g, "Down", "Right", "Right", "Right", "Right", "V")
			if g.hold.Cargo.Total() != 5 || g.hold.Gold <= 50 || g.boatAway() {
				t.Fatal("no direct sale")
			}
			continue
		}
		if g.adjacentDockTown() != nil || g.offshorePort() != p {
			t.Fatal("missing offshore trade")
		}
		start := g.player.GetPos()
		gold, stock := g.hold.Gold, p.Market().Stock(economy.GoodPowder)
		press(g, "Enter")
		if ViewType != world.ViewTypeOffshore {
			t.Fatalf("view %d", ViewType)
		}
		checkChoiceLayout(t, g, g.offshoreScreen())
		press(g, "Tab", "Tab", "Up", "Right", "Left", "Enter")
		if !g.boatAway() || g.prizes[0].Hands != 8 || g.prizes[0].goods() != 5 || g.hold.Cargo.Total() != 5 || g.hold.Gold != gold {
			t.Fatalf("launch %v %v %v", g.crossing, g.prizes, ViewType)
		}
		t.Log("started", g.prizes[0].Route)
		for _, returning := range []bool{false, true} {
			if g.alongside(g.prizes[0]) || g.boatAway() && g.crossing.Returning != returning {
				t.Fatal("wrong leg")
			}
			if !returning && p.Market().Stock(economy.GoodPowder) != stock {
				t.Fatal("unloaded offshore")
			}
			if returning && (g.hold.Gold <= gold || p.Market().Stock(economy.GoodPowder) != stock+5 || p.StillNeeded() != 0 || g.imports[p.GetID()] != 5) {
				t.Fatal("the market did not get the shipment")
			}
			path := filepath.Join(g.saves.dir, "leg.sav")
			if err := g.saveVoyage(path); err != nil {
				t.Fatal(err)
			}
			if err := g.openTrial(path); err != nil {
				t.Fatal(err)
			}
			g.paused = false
			p = g.towns.GetByID(p.GetID())
			for i := 0; i < 120 && g.boatAway() && g.crossing.Returning == returning; i++ {
				g.player.SetSail(sailing.SailFull)
				sailTick(g)
				if g.player.GetPos() != start {
					t.Fatal("anchor dragged")
				}
			}
			t.Log(g.clock.CurrentTick(), g.hold.Gold, g.crossing, g.prizes[0].Position, ViewType)
		}
		if g.boatAway() || !g.alongside(g.prizes[0]) || g.prizes[0].goods() != 0 || g.company.prizeHands != 24 {
			t.Fatal("did not return")
		}
		press(g, "Enter", "B", "Enter")
		if !g.boatAway() || !g.crossing.Buy {
			t.Fatal("no purchase")
		}
		for range 120 {
			sailTick(g)
			if !g.boatAway() {
				break
			}
		}
		if g.hold.Cargo.Amount(economy.GoodCloth) != 5 || g.boatAway() {
			t.Fatal("did not bring cloth aboard")
		}
	}
}

func TestAnchorageDuringInspection(t *testing.T) {
	g := harbourStart(t, false)
	p := g.offshorePort()
	g.player.SetSail(sailing.SailFull)
	g.navy = newNavalPatrol(p, g.prizes[0].Position)
	g.navy.flag = "English"
	g.navy.Line = lineOrders{Port: p.GetID(), Month: g.month(), Good: p.Industry().Demand, Inspection: inspectionTicks}
	if g.tryOpenDock() || g.player.GetSail() != sailing.SailFull {
		t.Fatal("anchoring surrendered the cargo during a search")
	}
	g.navy.Line.Inspection = 0
	if !g.tryOpenDock() || ViewType != world.ViewTypeOffshore {
		t.Fatal("the captain cannot anchor after the search")
	}
}

func TestHarbourDepth(t *testing.T) {
	g := harbourStart(t, false)
	port := g.offshorePort()
	for _, p := range []*town.Town{port, g.towns.GetByID("t097102")} {
		p.Harbour.Quay = town.Developed
		p.Harbour.Warehouse = town.Developed
		if !strings.Contains(g.quayRow(p).subtext, "warehouse") || !strings.Contains(g.quayRow(p).text, "quay") {
			t.Fatal("development changed port depth")
		}
	}
	start := g.player.GetPos()
	for _, h := range []ship.HullID{ship.Frigate, ship.Merchantman, ship.Brig, ship.Sloop} {
		g.flagship = ship.New(h)
		g.flagship.Fittings.Special = ship.CopperSheathing
		g.player.SetPos(start)
		g.player.SetSail(sailing.SailFull)
		for range 60 {
			g.resolvePlayerMovement(g.buildOccupancy())
			if g.player.GetPos() != start {
				break
			}
		}
		if (g.player.GetPos() == start) != deepDraught(h) || h == ship.Brig && g.player.GetSail() != sailing.SailHalf {
			t.Fatalf("bad shoal crossing %v", h)
		}
	}
}

func TestHarbourInterrupted(t *testing.T) {
	g := harbourStart(t, false)
	p := g.offshorePort()
	gold, stock := g.hold.Gold, p.Market().Stock(economy.GoodPowder)
	press(g, "Enter", "Tab", "Enter")
	if !g.boatAway() || g.crossing.Boat != g.prizes[1].ID {
		t.Fatal("the selected brig did not sail")
	}
	for _, damage := range []func(voyageSave){
		func(s voyageSave) { s.Crossing.Load[economy.GoodRum] = -1 },
		func(s voyageSave) { s.Crossing.Homeward[0] = at(-1, 0) },
		func(s voyageSave) { s.Crossing.Boat = s.Prizes[0].ID },
		func(s voyageSave) { s.Prizes[1].Cargo[economy.GoodPowder]++ },
	} {
		s := g.snapshot()
		damage(s)
		if _, err := s.restore(g.logger); err == nil {
			t.Fatal("accepted a damaged manifest")
		}
	}
	g.changeStanding(p.GetFlag(), -100)
	for range 120 {
		sailTick(g)
		if !g.boatAway() {
			break
		}
	}
	if g.boatAway() || g.hold.Gold != gold || g.hold.Cargo.Amount(economy.GoodPowder) != 10 || p.Market().Stock(economy.GoodPowder) != stock {
		t.Fatal("a closed port must send the goods back")
	}
}

func TestHarbourApproach(t *testing.T) {
	g := harbourStart(t, false)
	for _, deep := range []bool{false, true} {
		g.player.SetPos(at(149, 317))
		port := g.towns.GetByID("t145327")
		if deep {
			g.player.SetPos(at(104, 96))
			port = g.towns.GetByID("t097102")
		}
		for _, route := range [][]common.Coordinates{g.portRoute(port.GetID(), false), g.shortPortRoute(port.GetID(), false)} {
			if len(route) == 0 {
				t.Fatal("no passage to", port.GetName())
			}
			for _, step := range route {
				if !g.world.DeepApproach(step) {
					t.Fatal("plotted a passage over a shoal", step)
				}
			}
			end := route[len(route)-1]
			if deep && g.towns.AdjacentTown(end, g.world) != port || !deep && g.anchorages()[end] != port {
				t.Fatal("wrong destination", end)
			}
		}
	}
}

func TestAnchorageFreight(t *testing.T) {
	// A timber bundle counts twice for bulk and a case of medicine twice
	// for weight. Both ships must be able to carry the whole order.
	for _, good := range []economy.Good{economy.GoodTimber, economy.GoodMedicine} {
		g := harbourStart(t, false)
		p := g.offshorePort()
		p.Market().SetStock(good, 40, g.economyCfg)
		g.hold.Gold = 1000
		press(g, "Enter", "B", fmt.Sprint(int(good)+1), "A")
		if g.orderBoat.Units != 10 {
			t.Fatal("sloop overloaded", g.orderBoat)
		}
		press(g, "Tab", "A")
		if g.orderBoat.Units != 20 {
			t.Fatal("brig failed to take the larger load", g.orderBoat)
		}
		press(g, "Tab")
		other := economy.GoodMedicine
		if good == other {
			other = economy.GoodTimber
		}
		g.hold.Cargo.Add(other, 21) // Ten ammunition plus 21 of the opposite cargo.
		press(g, "A")
		if g.orderBoat.Units != 8 || g.hold.Cargo.Fits(good) != 8 {
			t.Fatal("ignored the flagship's load", g.orderBoat)
		}
		before := g.hold
		market, after, gold := *p.Market(), before.Cargo, before.Gold
		if n := economy.BuyFromTown(&market, &after, &gold, g.economyCfg, good, 8); n != 8 || !strings.Contains(g.boatQuote(p), fmt.Sprintf("%d gold", before.Gold-gold)) || g.hold != before {
			t.Fatal("bad whole-load estimate", g.boatQuote(p), gold)
		}
		press(g, "Enter")
		bad := g.snapshot()
		bad.Crossing.Load[good] = 11
		if _, err := bad.restore(g.logger); err == nil {
			t.Fatal("accepted a weighted overload")
		}
		reloaded := false
		for range 120 {
			sailTick(g)
			if !g.boatAway() {
				break
			}
			if !reloaded && g.crossing.Returning {
				reloaded = true
				if _, err := g.snapshot().restore(g.logger); err != nil {
					t.Fatal("could not resume the laden boat", err)
				}
			}
		}
		if !reloaded || g.boatAway() || !g.hold.Cargo.SameGoods(after) || g.hold.Cargo.Bought()[good] != 8 || g.hold.Gold != gold {
			t.Fatal("order did not arrive as quoted", g.hold, after, gold)
		}
		g.hold.Cargo.Remove(other, 21)
		g.hold.Cargo.Add(good, 9)
		press(g, "Enter", fmt.Sprint(int(good)+1), "A", "Enter")
		if !g.boatAway() || g.crossing.Buy || g.prizes[0].Cargo[good] != 10 || g.hold.Cargo.Amount(good) != 7 {
			t.Fatal("sale exceeded the sloop's hold", g.crossing)
		}
		if _, err := g.snapshot().restore(g.logger); err != nil {
			t.Fatal(err)
		}
	}
}

func TestAnchorageWatchAndFood(t *testing.T) {
	g := harbourStart(t, false)
	g.stores.Food = 0
	g.hold.Cargo.Add(economy.GoodProvisions, g.rationsFor(1))
	p := g.prizes[0]
	before, pace := g.company.readyHands(), g.prizePace(p)
	press(g, "Enter", "W", "W", "4", "A")
	if p.Hands != p.watch() || g.company.readyHands() != before-1 || g.prizePace(p) <= pace || g.galleyHands() != 64 || g.mealsLeft() != 1 {
		t.Fatal("failed to fill the watch or lost a mouth to feed", p.Hands, g.galleyHands(), g.mealsLeft())
	}
	if !strings.Contains(g.boatStores(), "short of food for 64 hands") {
		t.Fatal("no food warning", g.boatStores())
	}
	press(g, "B", "4")
	if !strings.Contains(g.boatStores(), "feed 64 hands") {
		t.Fatal("no food forecast", g.boatStores())
	}
	press(g, "Down")
	if g.company.readyHands() != before {
		t.Fatal("failed to recall hand")
	}
	p.Capstan = true
	press(g, "W")
	if p.Hands != 7 || p.watch() != 6 || p.berths() != 12 {
		t.Fatal("recalled crew from an already full watch")
	}
}

func TestAnchorageProvisionOrder(t *testing.T) {
	g := harbourStart(t, false)
	before := g.hold
	press(g, "Enter", "P")
	if !g.orderBoat.Buy || g.orderBoat.Good != economy.GoodProvisions || g.orderBoat.Units != 2 || g.hold != before || g.mealsLeft() != 0 {
		t.Fatal("wrong order for 64 hands", g.orderBoat)
	}
	clock := g.clock
	g.clock = economy.ClockAt(economy.TicksPerMonth - 1)
	if note := g.boatStores(); !strings.Contains(note, "too late") {
		t.Fatal("counted food before the boat returns", note)
	}
	g.clock = clock
	press(g, "Enter")
	for range 120 {
		sailTick(g)
		if !g.boatAway() {
			break
		}
	}
	if g.boatAway() || g.mealsLeft() != 1 || g.hold.Cargo.Amount(economy.GoodProvisions) != 2 || g.hold.Gold >= before.Gold {
		t.Fatal("the food did not come aboard", g.hold)
	}
}

func TestAnchorageWithoutBoat(t *testing.T) {
	g := harbourStart(t, false)
	g.prizes = nil
	g.countPrizeHands()
	press(g, "Enter")
	port := g.towns.GetByID(g.orderBoat.Haven)
	if ViewType != world.ViewTypeOffshore || !hasDeepQuay(port) || g.portClosed(port) {
		t.Fatal("no open deepwater quay offered")
	}
	checkChoiceLayout(t, g, g.offshoreScreen())
	press(g, "Enter", "M")
	if ViewType != world.ViewTypeMainMap || g.markedLead.TownID != port.GetID() || g.boatAway() {
		t.Fatal("could not mark the quay")
	}
}

func TestAnchorageMixedLoad(t *testing.T) {
	g := harbourStart(t, false)
	p := g.offshorePort()
	g.hold.Gold = 1000
	market := p.Market()
	market.SetStock(economy.GoodTimber, 40, g.economyCfg)
	market.SetStock(economy.GoodMedicine, 30, g.economyCfg)
	g.company.Profile.Background = "Merchant"
	opening := *market
	want := economy.Manifest{economy.GoodTimber: 5, economy.GoodMedicine: 7}
	for _, buy := range []bool{true, false} {
		before, gold := *market, g.hold.Gold
		press(g, "Enter")
		if g.orderBoat.Buy != buy {
			press(g, "B")
		}
		press(g, "5", "L", "7")
		if buy {
			press(g, "1", "Left", "Left", "Left", "Left", "Left")
			if g.orderBoat.load() != (economy.Manifest{economy.GoodTimber: 5, economy.GoodMedicine: 5}) {
				t.Fatal("removing rum lost a second stack", g.orderBoat)
			}
			press(g, "7")
		}
		press(g, "A")
		checkChoiceLayout(t, g, g.offshoreScreen())
		if g.orderBoat.load() != want || *market != before || g.hold.Gold != gold {
			t.Fatalf("bad preview %+v", g.orderBoat)
		}
		press(g, "Enter")
		if !g.boatAway() || g.crossing.Load != want || g.crossing.Buy != buy {
			t.Fatal("boat failed to launch")
		}
		for range 120 {
			sailTick(g)
			if !g.boatAway() {
				break
			}
		}
		if g.boatAway() || g.prizes[0].goods() != 0 || (buy && g.hold.Gold >= gold) || (!buy && g.hold.Gold <= gold) {
			t.Fatal("trade did not settle")
		}
		if buy && g.careerProgress() != 0 || !buy && (g.careerProgress() != 1 || g.progress.SalePorts[0] != p.GetID()) {
			t.Fatal("wrong sale credit", g.progress.SalePorts)
		}
		for i, n := range want {
			if n == 0 {
				continue
			}
			good := economy.Good(i)
			if !buy {
				n = 0
			}
			if g.hold.Cargo.Amount(good) != n || market.Stock(good)+n != opening.Stock(good) {
				t.Fatalf("cargo mismatch for %s", good)
			}
		}
	}
}

func TestHarbourOpeningBerths(t *testing.T) {
	g := newVoyage(zap.NewNop().Sugar(), 69)
	flags := map[string]bool{}
	quays := map[string]int{}
	for _, p := range g.towns.GetTowns() {
		if p.Deep() {
			flags[p.GetFlag()] = true
		}
		if p.Harbour.DeepQuay == town.Developed {
			if !p.Deep() {
				t.Fatal("quay behind shoals", p.GetName())
			}
			quays[p.GetFlag()]++
		}
	}
	if len(flags) == 0 {
		t.Fatal("no open coast")
	}
	for flag := range flags {
		if quays[flag] != 1 {
			t.Fatalf("%s has %d opening deepwater quays", flag, quays[flag])
		}
	}
}

func TestHarbourPrizeNeedsChannel(t *testing.T) {
	g := harbourStart(t, false)
	p := g.prizes[0]
	p.Vessel = ship.New(ship.Merchantman)
	g.pinPort(g.offshorePort())
	if !strings.Contains(g.prizeDispatchReason(p), "deepwater quay") {
		t.Fatal("a merchantman can be ordered across the shoals")
	}
	g.sendToPort(p)
	if p.Order != toPort || !hasDeepQuay(g.towns.GetByID(p.Port)) || len(p.Route) == 0 {
		t.Fatal("no route to an open yard")
	}
	for _, at := range p.Route {
		if !g.world.DeepApproach(at) {
			t.Fatal("detached ship crossed a shoal", at)
		}
	}
}

func TestShoreBoatPledge(t *testing.T) {
	for _, late := range []bool{false, true} {
		g := harbourStart(t, false)
		p := g.offshorePort()
		g.siege = portSiege{Port: p.GetID(), Deadline: lastLanding, Assault: shoreAssault{Active: true}}
		p.Market().SetStock(economy.GoodPowder, 0, g.economyCfg)
		standing := g.standing("English").Score
		press(g, "Enter", "Enter")
		if g.orderBoat.Units != 3 || g.boatAway() || g.siege.Assault.Side != "" || !strings.Contains(g.shoreNews(), "English standing") {
			t.Fatal("missing confirmation for the west battery", g.orderBoat)
		}
		press(g, "Left", "Enter")
		if g.boatAway() {
			t.Fatal("the previous confirmation covered a different load")
		}
		press(g, "Enter")
		if !g.boatAway() || g.siege.Assault.Side != "" {
			t.Fatal("the pledge must wait for landfall")
		}
		if late {
			p.Market().AddStock(economy.GoodPowder, 3)
		}
		for i := 0; i < 120 && g.boatAway(); i++ {
			outbound, before := !g.crossing.Returning, g.imports[p.GetID()]
			sailTick(g)
			if outbound && g.crossing.Returning {
				want := 2
				if late {
					want = 0
				}
				if delta := g.imports[p.GetID()] - before; delta != want {
					t.Fatalf("landed %d imports, want %d", delta, want)
				}
			}
		}
		if g.boatAway() {
			t.Fatal("the boat did not return")
		}
		if late {
			if g.siege.Assault.Side != "" || g.standing("English").Score != standing || g.hold.Cargo.Amount(economy.GoodPowder) != 10 {
				t.Fatal("a full magazine should send the cargo back without penalty")
			}
		} else if g.siege.Assault.Side != "French" || g.standing("English").Score != standing-reliefStanding || g.siege.Supplied != 2 {
			t.Fatal("the fort must count both crates and the pledge once", g.siege, standing, g.standing("English").Score)
		}
	}
}

func TestAnchorageGunnerSpace(t *testing.T) {
	g := harbourStart(t, false)
	sloop := g.prizes[0]
	sloop.Vessel.OpenRounds = 1
	const ammo = economy.GoodAmmunition
	g.hold.Cargo.Set(ammo, 20)
	press(g, "Enter", "A")
	if g.orderBoat.Units != 19 || g.boatLimit() != sloop.cargoView().free() {
		t.Fatal("the gunner needs one space until the last round is fired", g.orderBoat)
	}
	press(g, "Enter")
	if !g.boatAway() || sloop.Cargo[ammo] != 19 || !g.validRun() {
		t.Fatal("failed to dispatch the full boat")
	}
	g.crossing.Load[ammo]++
	sloop.Cargo[ammo]++
	if g.validRun() {
		t.Fatal("accepted a crossing that crowded out the gunner")
	}
	g.crossing.Load[ammo]--
	sloop.Cargo[ammo]--
	for i := 0; i < 120 && g.boatAway(); i++ {
		sailTick(g)
	}
	if g.boatAway() || sloop.Vessel.OpenRounds != 1 || sloop.goods() != 0 || g.hold.Cargo.Amount(ammo) != 1 {
		t.Fatal("the gunner's round and the sealed shipment must stay separate")
	}
}
