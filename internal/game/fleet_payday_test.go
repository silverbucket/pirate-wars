package game

import (
	"os"
	"path/filepath"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/world"
)

const paydayTrial = "../../docs/plan/evidence/fleet-payday.sav"

// Start with the same capture. Give Red Bluff the full opening reports
// available in a new career, then pay for relief at the helm and a second lot.
func TestFleetPayday(t *testing.T) {
	keepView(t)
	if path := os.Getenv("FLEET_PAYDAY_SAVE"); path != "" {
		gs := atTitle(t, t.TempDir(), 42)
		if err := gs.openTrial(seasonTrial); err != nil {
			t.Fatal(err)
		}
		here := gs.adjacentDockTown().GetID()
		gs.news[here] = npc.OpenNews(gs.towns, 0)[here]
		press(gs, "Y", "G", "Enter", "Enter")
		gs.signHero(true)
		press(gs, "M")
		gs.chooseGoods(int(economy.GoodCloth))
		press(gs, "A", "V")
		gs.chooseGoods(int(economy.GoodIndigo))
		press(gs, "Right", "B", "Escape", "Escape", "Y", "R", "H", "O")
		gs.setPost(0, navigator)
		press(gs, "Enter")
		if err := gs.saveVoyage(path); err != nil {
			t.Fatal(err)
		}
		return
	}
	dir := os.Getenv("FLEET_PAYDAY_FRAMES")
	if dir == "" {
		t.Skip("set FLEET_PAYDAY_FRAMES to replay the crossings")
	}
	for _, run := range []string{"indigo", "rum", "local", "solo", "sell"} {
		t.Run(run, func(t *testing.T) {
			gs := atTitle(t, t.TempDir(), 42)
			if err := gs.openTrial(paydayTrial); err != nil {
				t.Fatal(err)
			}
			save := func(name string) {
				t.Helper()
				if err := gs.saveVoyage(filepath.Join(dir, name+".sav")); err != nil {
					t.Fatal(err)
				}
			}
			start := gs.clock.CurrentTick()
			buyer := gs.markedPort()
			press(gs, "Y")
			switch run {
			case "indigo":
				press(gs, "J", "J", "L", "Enter")
			case "rum":
				press(gs, "J", "V", "J", "L", "Enter")
			case "sell":
				press(gs, "G", "X", "X")
			default:
				press(gs, "G", "Enter")
			}
			press(gs, "Enter", "M")
			if run != "rum" {
				press(gs, "A", "V")
			}
			manual := run == "solo" || run == "sell"
			if run == "rum" || run == "local" {
				press(gs, "Up", "A", "V")
			}
			press(gs, "Escape")
			if !manual {
				press(gs, "O")
			}
			press(gs, "J", "Escape", "M", "N")
			if !gs.job.accepted || !gs.course.Active {
				t.Fatal("no letter or course", gs.job, gs.course)
			}
			if run == "indigo" {
				save("course")
			}
			arrival, landed := 0, 0
			for elapsed := 1; elapsed <= 3*economy.TicksPerMonth; elapsed++ {
				if ViewType != world.ViewTypeMainMap {
					t.Fatalf("stopped at %d on screen %d (%s)", elapsed, ViewType, gs.scene.Kind)
				}
				gs.paused = false
				sailTick(gs)
				if gs.scene.Kind == askBeach {
					gs.sceneAge = gs.currentScenePage().revealed()
					gs.chooseScene(2)
				}
				if gs.job.accepted && gs.adjacentDockTown() == gs.markedPort() {
					arrival = elapsed
					press(gs, "Enter")
					t.Log("delivered", gs.dockTown.GetName(), arrival, gs.courierPaid)
					if manual {
						press(gs, "M", "Up", "A", "V", "Escape")
					}
					press(gs, "Escape")
					if run == "indigo" {
						save("mail")
					}
				}
				if p := gs.shownShip(); p != nil && p.Port == buyer.GetID() && !p.atSea() && landed == 0 {
					landed = elapsed
					if run == "indigo" {
						save("paid")
					}
				}
			}
			if arrival == 0 || gs.hold.Cargo.Total() != 0 || gs.clock.CurrentTick() != start+3*economy.TicksPerMonth || gs.stores.Arrears != 0 || gs.rations() != 1 || gs.company.Hands != 12 {
				t.Fatal("unsettled voyage", gs.hold, gs.stores, arrival, gs.clock.CurrentTick())
			}
			if p := gs.shownShip(); p != nil && (p.atSea() || p.goods() != 0) {
				t.Fatal("cargo outstanding", p)
			}
			want := map[string]int{"local": 150, "rum": 151, "indigo": 160, "solo": 160, "sell": 238}[run]
			if gs.hold.Gold != want || ((run == "indigo" || run == "rum") != (landed > 0)) {
				t.Fatal("unexpected settlement", landed, gs.hold.Gold, gs.history)
			}
			t.Log("brig landing", landed, "cash", gs.hold.Gold)
			save(run)
		})
	}
}

// The most expensive load abroad need not beat the merchant at home.
// Comparing bids must never move cargo or change a confirmed sailing order.
func TestPrizeSaleMixedLoads(t *testing.T) {
	keepView(t)
	gs := atTitle(t, t.TempDir(), 42)
	if err := gs.openTrial(paydayTrial); err != nil {
		t.Fatal(err)
	}
	p := gs.shownShip()
	const rum, indigo = economy.GoodRum, economy.GoodIndigo
	press(gs, "Y")
	clickWatch(t, gs, "Trade (J)")
	if gs.ships.offer.lot != (prizeSale{indigo, 2}) {
		t.Fatal(gs.ships.offer)
	}
	clickWatch(t, gs, "Other (V)")
	if gs.ships.offer.lot != (prizeSale{rum, 8}) || p.atSea() || p.goods() != 10 {
		t.Fatal(gs.ships.offer, p)
	}
	clickWatch(t, gs, "Sell load (J)")
	if p.Sale != (prizeSale{rum, 8}) {
		t.Fatal("ordered the wrong lot", p.Sale)
	}
	p.Stolen[indigo] = 1
	press(gs, "L")
	if p.Cargo[indigo] != 2 {
		t.Fatal("took stolen cargo")
	}
	p.Stolen[indigo] = 0
	clickWatch(t, gs, "Bring back 2 bales")
	press(gs, "L")
	if p.Cargo[indigo] != 0 || gs.hold.Cargo.Amount(indigo) != 2 || p.Cargo[rum] != 8 || !p.atSea() || p.Sale.Units != 8 {
		t.Fatal("lost the order or the other cargo", p, gs.hold)
	}
	reload(t, gs)
}
