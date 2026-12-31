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
	for _, plan := range []struct {
		name string
		cash int
	}{{"indigo", 160}, {"rum", 151}, {"local", 150}, {"solo", 160}, {"sell", 238}, {"via", 163}, {"sell-via", 241}} {
		run := plan.name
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
			home := gs.adjacentDockTown()
			detour := run == "via" || run == "sell-via"
			sold := run == "sell" || run == "sell-via"
			delegated := run == "indigo" || run == "rum"
			press(gs, "Y")
			switch run {
			case "indigo":
				press(gs, "J", "J", "L", "Enter")
			case "rum":
				press(gs, "J", "V", "J", "L", "Enter")
			case "sell", "sell-via":
				press(gs, "G", "X", "X")
			default:
				press(gs, "G", "Enter")
			}
			press(gs, "Enter", "M")
			if run != "rum" {
				press(gs, "A", "V")
			}
			direct := run == "solo" || run == "sell"
			if run == "rum" || run == "local" {
				press(gs, "Up", "A", "V")
			}
			press(gs, "Escape")
			if !direct {
				press(gs, "O")
			}
			press(gs, "J", "Escape", "M", "N")
			if !gs.job.accepted || !gs.course.Active {
				t.Fatal("no letter or course", gs.job, gs.course)
			}
			letter := gs.markedPort()
			if direct && letter != buyer || !direct && letter.GetName() != "Windward" {
				t.Fatal("wrong letter", gs.job)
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
					if direct {
						press(gs, "M", "Up", "A", "V", "Escape")
					}
					press(gs, "Escape")
					if run == "indigo" {
						save("mail")
					}
					if detour {
						press(gs, "M")
						point := gs.chartPoint(gs.chartWaterBounds(), buyer.GetPos())
						gs.tap(point.X, point.Y)
						press(gs, "N")
					}
				} else if detour && gs.hold.Cargo.Total() > 0 && gs.adjacentDockTown() == buyer {
					press(gs, "Enter", "M", "Up", "A", "V", "Escape", "Escape")
					t.Log("sold after Windward", elapsed, gs.hold.Gold)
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
			end := letter
			if detour {
				end = buyer
			}
			berth := home
			if delegated {
				berth = buyer
			}
			if gs.adjacentDockTown() != end || sold != (len(gs.prizes) == 0) {
				t.Fatal("wrong destination or fleet", gs.player.GetPos(), len(gs.prizes))
			}
			if p := gs.shownShip(); p != nil && (p.Order != berthed || p.Port != berth.GetID() || p.goods() != 0 || p.Bill != 0) {
				t.Fatal("unsettled prize", p)
			}
			if gs.hold.Gold != plan.cash || delegated != (landed > 0) {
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
	if gs.ships.offer.lot != (prizeSale{Good: indigo, Units: 2}) {
		t.Fatal(gs.ships.offer)
	}
	clickWatch(t, gs, "Rum (V)")
	if gs.ships.offer.lot != (prizeSale{Good: rum, Units: 8}) || p.atSea() || p.goods() != 10 {
		t.Fatal(gs.ships.offer, p)
	}
	clickWatch(t, gs, "Sell and wait at Needle Rock (J)")
	if p.Sale != (prizeSale{Good: rum, Units: 8}) {
		t.Fatal("ordered the wrong lot", p.Sale)
	}
	p.Stolen[indigo] = 1
	press(gs, "L")
	if p.Cargo[indigo] != 2 {
		t.Fatal("took stolen cargo")
	}
	p.Stolen[indigo] = 0
	// Sign before the transfer. The postmaster counts the heaviest
	// load even if we sell it before leaving Red Bluff.
	press(gs, "Enter", "Enter", "O", "J", "Escape", "Y")
	clickWatch(t, gs, "Bring back 2 bales")
	press(gs, "L")
	if p.Cargo[indigo] != 0 || gs.hold.Cargo.Amount(indigo) != 2 || p.Cargo[rum] != 8 || !p.atSea() || p.Sale.Units != 8 {
		t.Fatal("lost the order or the other cargo", p, gs.hold)
	}
	reload(t, gs)
	press(gs, "Enter", "Enter", "M", "Up", "A", "V")
	if gs.hold.Cargo.Total() != 0 || gs.letterPayout(gs.job) != 8 {
		t.Fatal("selling the returned cargo changed the letter's pay", gs.post, gs.hold)
	}
}
