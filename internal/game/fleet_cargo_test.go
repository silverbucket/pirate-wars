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
)

func cargoConvoy(t *testing.T, fight bool) *GameState {
	t.Helper()
	gs := mixedCrossing(t, economy.Silver, fight)
	gs.hold.Cargo.Add(economy.GoodRum, 3)
	gs.company.Hands = 19
	for i, name := range []string{"Kestrel", "Marigold", "Swallow"} {
		p := &prizeShip{ID: gs.shipIDs.Next(), Vessel: ship.New([]ship.HullID{ship.Brig, ship.Sloop, ship.Sloop}[i])}
		gs.manPrize(p, "a test")
		p.Name, p.Hands = name, 1
		gs.countPrizeHands()
	}
	first, away := gs.prizes[0], gs.prizes[2]
	first.Cargo = economy.Manifest{0, 3, 7}
	first.Stolen = economy.Manifest{0, 2, 0}
	away.Order = berthed
	for _, port := range gs.towns.GetTowns() {
		if port.GetID() != gs.adjacentDockTown().GetID() {
			away.Port = port.GetID()
			break
		}
	}
	reload(t, gs)
	return gs
}

func resumeCargo(t *testing.T, gs *GameState) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "split.sav")
	if err := gs.saveVoyage(path); err != nil {
		t.Fatal(err)
	}
	if err := gs.loadVoyage(path); err != nil {
		t.Fatal(err)
	}
	ViewType = gs.seaView()
	readScene(gs)
}

func TestShipmentConvoy(t *testing.T) {
	gs := cargoConvoy(t, false)
	if path := os.Getenv("CONVOY_SAVE"); path != "" {
		if err := gs.saveVoyage(path); err != nil {
			t.Fatal(err)
		}
	}
	press(gs, "H", "Down", "Enter", "Down", "Enter")
	if gs.scene.Kind != tollScene {
		t.Fatalf("full flagship blocked a toll: %+v", gs.hailedTrader())
	}
	readScene(gs)
	press(gs, "Right", "E", "Right", "E", "3", "Right", "2", "Right", "Right", "Right")
	s := &gs.scene
	a, b, away := gs.prizes[0], gs.prizes[1], gs.prizes[2]
	if s.Order.Size() != 0 || s.Orders[a.ID].Goods[economy.GoodPowder] != 1 || !s.Orders[b.ID].Seal || s.totalOrder().Size() != 4 {
		t.Fatalf("bad split %+v", s)
	}
	press(gs, "E")
	if s.Target != "" {
		t.Fatal("selected a remote ship")
	}
	press(gs, "M", "Left", "Enter", "2", "Right")
	if len(s.Moves) != 1 || s.totalOrder().Size() != 4 || gs.hold.Cargo.Total() != 20 {
		t.Fatal("did not preserve the toll", s)
	}
	for name, spoil := range map[string]func(*scene){
		"remote":       func(s *scene) { s.Target = away.ID },
		"two seals":    func(s *scene) { s.Orders[a.ID] = npc.CargoOrder{Seal: true} },
		"over toll":    func(s *scene) { s.Order.Goods[economy.GoodPowder] = 1 },
		"empty source": func(s *scene) { s.Moves[0].From = b.ID },
		"twice":        func(s *scene) { s.Orders[b.ID] = npc.CargoOrder{Goods: economy.Manifest{0, 2, 0}} },
	} {
		save := gs.snapshot()
		spoil(save.Scene)
		if _, err := save.restore(gs.logger); err == nil {
			t.Errorf("accepted %s", name)
		}
	}
	resumeCargo(t, gs)
	press(gs, "Enter")
	a, b, away = gs.prizes[0], gs.prizes[1], gs.prizes[2]
	if gs.hold.Cargo.Total() != 19 || a.Cargo != (economy.Manifest{1, 4, 7}) || a.Stolen[1] != 3 || b.Cargo != (economy.Manifest{0, 0, 2}) || !b.Parcel.Stolen || b.Parcel.Kind != economy.Silver || away.goods() != 0 || gs.hailedTrader().LoadSize() != 5 {
		t.Fatal("bad landing", a, b, away, gs.hold)
	}
	reload(t, gs)
}

func TestShipmentFleetCargo(t *testing.T) {
	gs := cargoConvoy(t, false)
	a, b := gs.prizes[0], gs.prizes[1]
	a.Parcel = economy.Parcel{Ship: a.ID, Buyer: gs.adjacentDockTown().GetID(), Kind: economy.Wine, Stolen: true}
	press(gs, "Y", "M")
	readScene(gs)
	press(gs, "E", "D", "2", "Right", "4", "Right")
	if gs.scene.Source != a.ID || gs.scene.Target != b.ID || len(gs.scene.Moves) != 2 || b.goods() != 0 {
		t.Fatal("expected a pending transfer between escorts", gs.scene)
	}
	press(gs, "R")
	if len(gs.scene.Moves) > 0 {
		t.Fatal("reset failed")
	}
	press(gs, "2", "Right", "4", "Right")
	resumeCargo(t, gs)
	press(gs, "Enter")
	a, b = gs.prizes[0], gs.prizes[1]
	if ViewType != world.ViewTypeShips || a.goods() != 9 || b.goods() != 2 || b.Stolen[1] != 1 || a.Stolen[1] != 1 || !b.Parcel.Stolen || a.Parcel.Space() != 0 || gs.hold.Cargo.Total() != 20 {
		t.Fatal("lost cargo", a, b)
	}
	press(gs, "M")
	readScene(gs)
	press(gs, "D", "E", "2", "Right", "Escape")
	if gs.shownShip() != a || b.goods() != 2 {
		t.Fatal("cancel changed holdings or lost the selected ship")
	}
	reload(t, gs)
}

func TestShipmentConvoyBoards(t *testing.T) {
	gs := cargoConvoy(t, true)
	press(gs, "H", "Down", "Enter", "Down", "Enter")
	if !gs.fighting() {
		t.Fatal("expected refusal")
	}
	endBattle(gs, func(_, them *rules.After) { them.Outcome = rules.Captured })
	readScene(gs)
	press(gs, "E", "2", "Right", "Right", "E", "3", "Right", "4", "Right", "Enter")
	if len(gs.prizes) != 4 || gs.prizes[0].Cargo[2] != 9 || gs.prizes[1].Parcel.Kind != economy.Silver || gs.prizes[3].goods() != 6 || gs.prizes[3].Parcel.Space() != 0 {
		t.Fatalf("incorrect prize split %+v", gs.scene)
	}
	reload(t, gs)
}

func TestShipmentRoster(t *testing.T) {
	gs := cargoConvoy(t, false)
	for range 4 {
		p := gs.manPrize(&prizeShip{ID: gs.shipIDs.Next(), Vessel: ship.New(ship.Sloop)}, "a test")
		p.Hands = 1
		gs.countPrizeHands()
	}
	press(gs, "Y", "M")
	readScene(gs)
	press(gs, "F", "Right", "2", "0", "7")
	if gs.scene.roster != 2 || gs.scene.Target != gs.prizes[0].ID || gs.sceneButtons()[1].enabled {
		t.Fatal("remote roster choice accepted")
	}
	clickOn(gs, gs.sceneButtons()[0].rect)
	if gs.scene.roster != 0 || gs.scene.Target != gs.prizes[6].ID {
		t.Fatal("second page selected wrong ship")
	}
	press(gs, "Right", "F", "1")
	if gs.scene.Source != gs.prizes[6].ID || gs.scene.Target != "" {
		t.Fatal("did not swap columns")
	}
	press(gs, "Enter")
	if gs.shownShip() != gs.prizes[6] || gs.prizes[6].Cargo[0] != 1 {
		t.Fatal("lost destination")
	}
	reload(t, gs)
}

func TestShipmentSingleLotInCompany(t *testing.T) {
	gs := cargoConvoy(t, false)
	s := gs.snapshot()
	s.Traders[0].Extra = economy.Manifest{}
	s.Traders[0].Parcel = economy.Parcel{}
	var err error
	gs, err = s.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	gs.saves.dir = t.TempDir()
	press(gs, "H", "Down", "Enter", "Down", "Enter")
	readScene(gs)
	press(gs, "F", "2", "Right", "F", "3", "Right", "Enter")
	if gs.prizes[0].Cargo[2] != 8 || gs.prizes[1].Cargo[2] != 1 || gs.hailedTrader().LoadSize() != 4 {
		t.Fatal("single lot lost in company")
	}
	reload(t, gs)
}

func TestShipmentWeightedTransfer(t *testing.T) {
	gs := cargoConvoy(t, false)
	s := gs.snapshot()
	p := &s.Traders[0]
	p.Good = economy.GoodTimber
	p.Extra = economy.Manifest{economy.GoodMedicine: 2}
	s.Cargo[economy.GoodRum] = 17
	var err error
	gs, err = s.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	press(gs, "H", "Down", "Enter", "Down", "Enter")
	readScene(gs)
	clickFleet(gs, "Take Timber")
	// Another timber is too bulky. A case of medicine fits alongside.
	press(gs, "Right")
	if gs.scene.Order.Size() != 1 {
		t.Fatal("too much timber")
	}
	clickFleet(gs, "Take Medicine")
	if gs.plannedHolds()[0].free() != 0 {
		t.Fatal("incorrect reserved space")
	}
	clickFleet(gs, "Crew & cargo")
	clickFleet(gs, "Leave Rum")
	clickFleet(gs, "Back to loot (Enter)")
	clickFleet(gs, "Take Silver bars")
	resumeCargo(t, gs)
	press(gs, "Enter")
	h := gs.hold.Cargo
	if h.Used() != 20 || h.Total() != 19 || h.Amount(economy.GoodMedicine) != 1 || h.Amount(economy.GoodTimber) != 1 || h.Parcel.Kind != economy.Silver || gs.prizes[0].Cargo[0] != 1 || gs.hailedTrader().LoadSize() != 6 {
		t.Fatal("wrong weighted transfer", h, gs.scene)
	}
	reload(t, gs)
}

func TestShipmentBulkSeal(t *testing.T) {
	gs := cargoConvoy(t, false)
	p := gs.prizes[0]
	p.Cargo = economy.Manifest{}
	p.Stolen = economy.Manifest{}
	p.Parcel = economy.Parcel{Ship: p.ID, Buyer: gs.adjacentDockTown().GetID(), Kind: economy.GoldBars}
	gs.hold.Cargo.Remove(economy.GoodRum, 20)
	gs.hold.Cargo.Add(economy.GoodTimber, 10)
	gs.takeGoods(p)
	if p.goods() != 1 {
		t.Fatal("seal entered a hold full of timber")
	}
	gs.hold.Cargo.Remove(economy.GoodTimber, 1)
	if gs.takeLoad(p).count() != 1 {
		t.Fatal("seal missing from preview")
	}
	gs.takeGoods(p)
	if p.goods() != 0 || gs.hold.Cargo.Used() != 19 {
		t.Fatal("seal did not move")
	}
	gs.giveGoods(p)
	if gs.hold.Cargo.Total() != 0 || p.Parcel.Kind != economy.GoldBars || p.Cargo.Used() != 18 {
		t.Fatal("wrong return trip")
	}
	reload(t, gs)
}
