package game

import (
	"os"
	"path/filepath"
	"testing"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

// This trial starts a hail away from a real berth. Only the ship, its
// load and the space in our hold are staged.
func mixedCrossing(t *testing.T, kind string, fight bool) *GameState {
	t.Helper()
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	for i := range gs.towns.GetTowns() {
		port := &gs.towns.GetTowns()[i]
		if !gs.hasCustoms(port) && !gs.portClosed(port) {
			layAlongside(gs, port)
			break
		}
	}
	stageTrader(t, gs, 6)
	s := gs.snapshot()
	p := &s.Traders[0]
	p.Name = "Ada Bell"
	p.Extra[economy.GoodPowder] = 2
	p.Parcel = economy.Parcel{Ship: p.Ship.ID, Voyage: p.Shipment, Buyer: p.Destination, Kind: kind}
	if fight {
		p.Vessel = ship.New(ship.Brig)
	}
	s.Cargo[economy.GoodRum] = gs.hold.Cargo.Capacity() - 3
	gs, err := s.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	gs.saves.dir = t.TempDir()
	return gs
}

func TestShipmentCrossing(t *testing.T) {
	gs := mixedCrossing(t, economy.Silver, false)
	if path := os.Getenv("SHIPMENT_SAVE"); path != "" {
		if err := gs.saveVoyage(path); err != nil {
			t.Fatal(err)
		}
	}
	press(gs, "H", "Down", "Enter", "Down", "Enter")
	if gs.scene.Kind != tollScene {
		t.Fatalf("missing toll %v %+v", ViewType, gs.hailedTrader())
	}
	readScene(gs)
	press(gs, "Right", "R")
	if gs.scene.Order.Size() != 0 {
		t.Fatal("could not clear the order")
	}
	press(gs, "Down", "Right", "Right", "Right", "Right")
	if gs.scene.Order.Goods[economy.GoodCloth] != 3 {
		t.Fatal("exceeded three free spaces", gs.scene.Order)
	}
	press(gs, "Left")
	clickOn(gs, gs.sceneButtons()[2].rect)
	if gs.scene.Order.Goods[economy.GoodCloth] != 1 {
		t.Fatal("left must return just one crate")
	}
	press(gs, "Up", "Right")
	clickOn(gs, gs.sceneButtons()[5].rect)
	before := gs.hold
	if gs.scene.Order.Size() != 3 || !gs.scene.Order.Seal || gs.hold.Cargo.FreeSpace() != 3 || gs.hailedTrader().LoadSize() != 9 {
		t.Fatal("preview moved cargo or mouse missed", gs.scene.Order)
	}
	path := filepath.Join(t.TempDir(), "toll.sav")
	resume := func() {
		t.Helper()
		if err := gs.saveVoyage(path); err != nil {
			t.Fatal(err)
		}
		if err := gs.loadVoyage(path); err != nil {
			t.Fatal(err)
		}
		ViewType = gs.seaView()
		gs.sceneAge = 1000
	}
	resume()
	press(gs, "Enter")
	if gs.scene.Page != 1 {
		t.Fatal("failed to confirm")
	}
	resume()
	n := gs.hailedTrader()
	gs.collectManifest()
	if n.LoadSize() != 6 || n.Response() != npc.Claimed || n.Manifest() != (economy.Manifest{0, 1, 5}) || n.Parcel().Space() != 0 ||
		gs.hold.Cargo.FreeSpace() != 0 || gs.hold.Cargo.TotalStolen() != 3 || gs.hold.Cargo.Parcel.Kind != economy.Silver || gs.hold.Gold != before.Gold || gs.banked != 0 {
		t.Fatal("bad transfer", gs.hold, n.Passage())
	}
	press(gs, "Enter", "Enter", "M")
	if gs.dockTown == nil || gs.atCustoms() || gs.dockPage != dockPageMerchant {
		t.Fatalf("cannot sell here %d", ViewType)
	}
	press(gs, "E", "E")
	if gs.hold.Gold != before.Gold+16 || gs.banked != 0 || gs.hold.Cargo.FreeSpace() != 1 || gs.hold.Cargo.TotalStolen() != 2 {
		t.Fatal("incorrect exchange", gs.hold)
	}
	resume()
	if gs.hold.Cargo.Parcel.Space() != 0 || gs.hold.Gold != before.Gold+16 {
		t.Fatal("sale rolled back")
	}
}

func TestShipmentBoardingOrPrize(t *testing.T) {
	for _, whole := range []bool{false, true} {
		gs := mixedCrossing(t, economy.GoldBars, true)
		gs.hold.Cargo.Remove(economy.GoodRum, 17)
		press(gs, "H", "Down", "Enter", "Down", "Enter")
		if !gs.fighting() {
			t.Fatal("expected a refusal")
		}
		endBattle(gs, func(_, them *rules.After) { them.Outcome = rules.Captured })
		readScene(gs)
		if path := os.Getenv("BOARDING_SAVE"); path != "" && whole {
			if err := gs.saveVoyage(path); err != nil {
				t.Fatal(err)
			}
		}
		if gs.lootLimit(gs.hailedTrader()) != 9 {
			t.Fatal("boarding only offered a toll")
		}
		press(gs, "Right", "3", "Right")
		reload(t, gs)
		if whole {
			press(gs, "Down", "Right", "Left", "Right")
			if !gs.scene.TakeHull || gs.hold.Cargo.Total() != 0 {
				t.Fatal("hull selection settled early")
			}
			gs = reloaded(t, gs)
			ViewType = gs.seaView()
			readScene(gs)
			press(gs, "Enter")
			if len(gs.prizes) != 1 || gs.hold.Cargo.Total() != 2 || len(gs.npcs.GetList()) != 0 {
				t.Fatal("duplicate ship or load")
			}
			p := gs.prizes[0]
			if p.goods() != 7 || p.Cargo != (economy.Manifest{0, 1, 6}) || p.Parcel.Space() != 0 || gs.hold.Cargo.Parcel.Kind != economy.GoldBars || !gs.hold.Cargo.Parcel.Stolen || p.Stolen != p.Cargo {
				t.Fatal(p)
			}
			reload(t, gs)
			gs.takeGoods(p)
			gs.takeGoods(p)
			if p.goods() != 0 || gs.hold.Cargo.TotalStolen() != 9 {
				t.Fatal("prize failed to transfer", p, gs.hold)
			}
			gs.giveGoods(p)
			gs.takeCommand(p)
			if p.goods() != 0 || gs.hold.Cargo.Total() != 9 || gs.hold.Cargo.Parcel.Kind != economy.GoldBars {
				t.Fatal("hold changed on command")
			}
			reload(t, gs)
		} else {
			press(gs, "2", "Right", "Right", "Right", "Right", "Enter")
			n := gs.hailedTrader()
			if gs.hold.Cargo.Total() != 6 || n.LoadSize() != 3 || n.Manifest() != (economy.Manifest{0, 1, 2}) {
				t.Fatal("incorrect post-boarding manifest", gs.hold, n.Passage())
			}
			reload(t, gs)
		}
	}
}

func TestShipmentKeepLoadedPrize(t *testing.T) {
	gs := mixedCrossing(t, economy.GoldBars, true)
	press(gs, "H", "Down", "Enter", "Down", "Enter")
	// A toll requires space at the hail. Stage a full hold at surrender.
	gs.hold.Cargo.Load(economy.GoodRum, 3, 0)
	endBattle(gs, func(_, them *rules.After) { them.Outcome = rules.Struck })
	readScene(gs)
	press(gs, "Right", "Up", "Right")
	if !gs.scene.TakeHull || gs.scene.Order.Size() != 0 {
		t.Fatal("a full hold must only block cargo")
	}
	buttons := gs.sceneButtons()
	clickOn(gs, buttons[len(buttons)-1].rect)
	if len(gs.prizes) != 1 || gs.prizes[0].goods() != 9 || gs.prizes[0].Parcel.Kind != economy.GoldBars ||
		gs.hold.Cargo.Parcel.Space() != 0 || gs.hold.Cargo.Total() != 20 {
		t.Fatal("the prize should keep its full manifest")
	}
	reload(t, gs)
}

func TestShipmentReleaseAndCustoms(t *testing.T) {
	gs := mixedCrossing(t, economy.Wine, false)
	press(gs, "H", "Down", "Enter", "Down", "Enter")
	readScene(gs)
	press(gs, "3", "Right", "Left", "Enter")
	if gs.hailedTrader().Response() != npc.SafePassage || gs.hailedTrader().LoadSize() != 9 || gs.hold.Cargo.Parcel.Space() != 0 {
		t.Fatal("safe passage must cancel the order")
	}
	reload(t, gs)
	gs = plunderer(t, true, 0, 0)
	n := &gs.npcs.GetList()[0]
	gs.hold.Cargo.Parcel = economy.Parcel{Ship: n.GetID(), Buyer: gs.dockTown.GetID(), Kind: economy.Wine, Stolen: true}
	saleLuck(t, gs, false)
	press(gs, "E")
	if gs.scene.Kind != customsScene || gs.scene.Battle.Crates != 1 || gs.hold.Gold != 20 {
		t.Fatal("selling a stolen seal bypassed customs")
	}
	readScene(gs)
	clickOn(gs, gs.sceneButtons()[0].rect)
	if gs.hold.Cargo.Total() != 0 || gs.hold.Cargo.TotalStolen() != 0 {
		t.Fatal("customs left the stolen seal aboard")
	}
	reload(t, gs)
}

func TestShipmentWreck(t *testing.T) {
	for _, kind := range []string{economy.Wine, economy.GoldBars} {
		gs := mixedCrossing(t, kind, true)
		press(gs, "H", "Down", "Enter", "Down", "Enter")
		sinkAt(t, gs, true)
		gs = reloaded(t, gs)
		if len(gs.sunk) != 1 || gs.sunk[0].crates() > 3 || (gs.sunk[0].Parcel.Kind == economy.Wine) != (kind == economy.Wine) {
			t.Fatal(gs.sunk)
		}
		press(gs, "3", "Enter")
		if len(gs.sunk) != 0 || gs.hold.Cargo.TotalStolen() != gs.hold.Cargo.Total()-17 {
			t.Fatal(gs.sunk, gs.hold)
		}
		if kind == economy.Wine {
			c := gs.hold.Cargo.Parcel
			if c.Kind != kind || parcelBid(c, c.Buyer) != 18 || parcelBid(c, "elsewhere") != 6 {
				t.Fatal("lost the seal", c)
			}
		}
		reload(t, gs)
	}
}

func TestShipmentValidation(t *testing.T) {
	gs := mixedCrossing(t, economy.Wine, false)
	for name, corrupt := range map[string]func(*voyageSave){
		"copy":     func(s *voyageSave) { s.Parcel = s.Traders[0].Parcel },
		"overload": func(s *voyageSave) { s.Traders[0].Extra[0] = 100 },
		"negative": func(s *voyageSave) { s.Traders[0].Extra[0] = -1 },
		"overlap":  func(s *voyageSave) { s.Traders[0].Extra[s.Traders[0].Good] = 1 },
		"buyer":    func(s *voyageSave) { s.Traders[0].Parcel.Buyer = "nowhere" },
		"serial":   func(s *voyageSave) { s.Traders[0].Parcel.Voyage++ },
	} {
		s := gs.snapshot()
		corrupt(&s)
		if _, err := s.restore(gs.logger); err == nil {
			t.Errorf("accepted %s", name)
		}
	}
}

// Count departures, not sightings of the same slow ship.
func TestShipmentTraffic(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 1)
	gs.months.remaining = 1 << 20
	loaded, mixed, sealed := 0, 0, 0
	for range 12 * economy.TicksPerMonth {
		gs.worldTick()
		for _, call := range gs.npcs.PortCalls() {
			n := gs.npcs.GetByID(call.Ship)
			if n.LoadSize() == 0 {
				continue
			}
			if n.Manifest().Used()+n.Parcel().Space() > n.Condition().Specs().Hold {
				t.Fatal("overloaded merchant", n.Passage())
			}
			loaded++
			if n.Passage().Extra != (economy.Manifest{}) {
				mixed++
			}
			if n.Parcel().Space() != 0 {
				sealed++
			}
		}
	}
	t.Logf("Chart 1 in twelve months: %d loaded departures, %d with two ordinary goods, %d with a seal.", loaded, mixed, sealed)
	if mixed == 0 || sealed == 0 || sealed >= loaded {
		t.Fatal("missing shipment variety")
	}
}
