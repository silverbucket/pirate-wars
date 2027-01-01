package game

import (
	"os"
	"testing"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/world"
)

func huntTrial(t *testing.T, stocked bool) *GameState {
	t.Helper()
	gs := lastPowder(t)
	s := gs.snapshot()
	p := &s.Traders[0]
	s.Player.Position = at(61, 30)
	s.Pirate.Nav.Position = at(60, 30)
	p.Name = "Lark"
	p.Good = economy.GoodProvisions
	p.Amount = 3
	p.Extra[economy.GoodPowder] = 3
	p.Parcel = economy.Parcel{Ship: p.Ship.ID, Voyage: p.Shipment, Buyer: p.Destination, Kind: economy.Silver}
	s.Tick = 28 * economy.TicksPerDay
	s.Siege.Run = powderRun{Ship: p.Ship.ID, Name: p.Name, Voyage: p.Shipment}
	s.Siege.Deadline = 41 * economy.TicksPerDay
	s.Pirate.Mode = "close"
	s.Pirate.ResolveTick = 0
	s.Flagship = ship.New(ship.Brig)
	s.Company.Hands = 25
	s.Company.Spyglass = 1
	s.Stores.Food = 0
	s.Cargo = economy.Manifest{economy.GoodRum: 37}
	if stocked {
		s.Stores.Food = 1
		p.Extra[economy.GoodPowder] = 4
		s.Pirate.Nav.Position = at(61, 29)
	}
	gs, err := s.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	gs.saves.dir = t.TempDir()
	port := gs.markedPort()
	port.Market().SetStock(economy.GoodPowder, 24, gs.economyCfg)
	gs.sightings = map[string]npc.Report{port.GetID(): npc.Sighting(port, "", s.Tick)}
	gs.paused = true
	ViewType = world.ViewTypeMainMap
	return gs
}

func TestHuntForecastFollowsTreaty(t *testing.T) {
	gs := huntTrial(t, false)
	gs.diplomacy.Channel.Truce = true
	if stock, _ := gs.reportedPowder(); stock != 10 {
		t.Fatalf("the peacetime draw should leave 10 crates, got %d", stock)
	}
	gs.diplomacy.Channel.Truce = false
	if stock, _ := gs.reportedPowder(); stock != 3 || gs.markedPort().Market().Stock(economy.GoodPowder) != 24 {
		t.Fatalf("the wartime draw should leave 3 crates without touching live stock, got %d", stock)
	}
}

// Use the real hail, transfer, duel, navigation and market inputs. Each
// run starts from the same wind and keeps the monthly market tick.
func TestHunt(t *testing.T) {
	for _, path := range []string{"leave", "provisions", "escort", "both", "powder", "spare", "hull"} {
		t.Run(path, func(t *testing.T) {
			gs := huntTrial(t, path == "spare")
			id := gs.pirate.Target
			if stock, _ := gs.reportedPowder(); stock != 3 || gs.markedPort().Market().Stock(economy.GoodPowder) != 24 {
				t.Fatal("the estimate must leave the 1 April draw to the market")
			}
			if file := os.Getenv("HUNT_SAVE"); file != "" && (path == "leave" || path == "spare") {
				if path == "spare" {
					file += "-spare"
				}
				if err := gs.saveVoyage(file + ".sav"); err != nil {
					t.Fatal(err)
				}
			}
			if path == "hull" {
				press(gs, "H")
				checkChoiceLayout(t, gs, gs.hailOverlayScreen())
				touch(t, gs, "Demand ship")
				if gs.hailedTrader().Response() != npc.ShipRefused || !gs.siege.Run.Threatened {
					t.Fatal("Lark should refuse and withhold her endorsement")
				}
				press(gs, "Escape")
			}
			if path == "provisions" || path == "both" || path == "powder" {
				press(gs, "H", "Down", "Enter", "Down", "Enter")
				readScene(gs)
				if path == "powder" {
					press(gs, "1", "Right", "Right", "3", "Right")
				} else {
					press(gs, "2", "Right", "Right", "Right")
				}
				press(gs, "Enter")
				readScene(gs)
				press(gs, "Enter")
				if gs.npcs.GetByID(id).Response() != npc.Claimed || gs.pirate.Mode != "close" {
					t.Fatal("lost toll or pursuit")
				}
				next, err := gs.snapshot().restore(gs.logger)
				if err != nil {
					t.Fatal(err)
				}
				gs = next
				gs.saves.dir = t.TempDir()
				ViewType = world.ViewTypeMainMap
			}
			if path == "powder" {
				press(gs, "N")
			}
			for range 150 {
				if gs.paused {
					press(gs, "Space")
				}
				sailTick(gs)
				if gs.canDivertPirate() && (path == "both" || path == "escort" || path == "hull") {
					next, err := gs.snapshot().restore(gs.logger)
					if err != nil || next.pirate.ResolveTick != gs.pirate.ResolveTick {
						t.Fatalf("signal reload: %v", err)
					}
					gs = next
					gs.saves.dir = t.TempDir()
					sailPastCrane(gs, func(v rules.View) bool { return false })
					if gs.duel.relief == nil || !gs.duel.relief.clear || gs.siege.Landed || gs.portScore(gs.markedPort()) > 20 {
						t.Fatal("failed cover or premature reward")
					}
					press(gs, "Enter")
					gs.spendRest()
				}
				if path == "powder" && gs.adjacentDockTown() == gs.markedPort() && gs.hold.Cargo.Amount(economy.GoodPowder) > 0 {
					port := gs.markedPort().GetID()
					imports := gs.imports[port]
					press(gs, "Enter", "M", "Down", "3", "V")
					if gs.imports[port] != imports+2 {
						t.Fatal("the port should count both stolen crates as imports exactly once")
					}
					if gs.siege.Run.Resold != 2 || gs.siege.Supplied != 0 || gs.hold.Cargo.Parcel.Kind != economy.Silver || gs.hold.Gold != 70 {
						t.Fatal("stolen cargo got relief credit or silver paid twice")
					}
					press(gs, "Escape", "Escape")
				}
				if !gs.siegePending() {
					break
				}
			}
			want, lost, morale := 6, 0, 55
			if path == "leave" || path == "provisions" {
				want, lost = 5, 1
			}
			if path == "spare" {
				want = 7
			}
			if path == "both" || path == "provisions" {
				morale = 75
			}
			s := gs.siege
			if s.Assessed != want || s.Run.DockedAt == 0 || s.Run.Lost != lost || s.Run.Delivered+s.Run.Resold != want-3 || gs.stores.Morale != morale || s.helped() != (path == "escort") || (s.Award == 6) != (path == "escort") {
				t.Fatalf("wrong outcome %+v, morale %d", s, gs.stores.Morale)
			}
			if score, check := map[string]int{"escort": 38, "both": 8, "hull": 2}[path]; check && gs.portScore(gs.markedPort()) != score {
				t.Fatalf("French standing after the rescue was %d, want %d", gs.portScore(gs.markedPort()), score)
			}
			// Her captain's thanks wait for the quay. Driving the pirate off doesn’t.
			// Threaten her first and neither counts.
			if n := map[string]int{"escort": 1}[path]; countFeats(gs, freedShip) != n || countFeats(gs, savedCaptain) != n {
				t.Fatalf("want %d ships freed and captains saved, got %+v", n, gs.feats())
			}
			if next, err := gs.snapshot().restore(gs.logger); err != nil || next.siege != s {
				t.Fatalf("lost verdict on reload: %v", err)
			}
		})
	}
}
