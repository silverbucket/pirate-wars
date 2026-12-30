package game

import (
	"fmt"
	"strings"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/town"
)

func TestMarketRequest(t *testing.T) {
	g := harbourStart(t, true)
	press(g, "Enter", "M", "3")
	p := g.dockTown
	h := &p.Harbour
	h.Warehouse = town.Idle
	i := p.Industry()
	h.Opening = p.Market().Stock(i.Demand) - 2
	h.Supplied, h.Months = 2, 5
	before, gold := *p.Market(), g.hold.Gold
	s := g.dockMerchantScreen(p)
	req := s.rows[len(s.rows)-4]
	if len(req.buttons) != 1 || !strings.Contains(req.buttons[0].label, "Sell 3 crates of ammunition") || *p.Market() != before || g.hold.Gold != gold {
		t.Fatal("missing or destructive quote", req)
	}
	press(g, "F", "F")
	if g.merchantQty != -1 || p.StillNeeded() != 0 || g.hold.Cargo.Amount(i.Demand) != 7 || p.Market().Stock(i.Demand) != before.Stock(i.Demand)+3 || !strings.Contains(g.tradeReceipt, fmt.Sprintf("for %d gold", g.hold.Gold-gold)) {
		t.Fatal("wrong shipment or repeat order", g.tradeReceipt, g.hold)
	}
	press(g, "I")
	if !strings.Contains(g.workRequest(p).detail, "open the warehouse") || h.Warehouse != town.Idle {
		t.Fatal("settlement preview", g.workRequest(p))
	}
	press(g, "Right")
	h.ExportOpening = p.Market().Stock(i.Product)
	buy := g.workRequest(p)
	if len(buy.buttons) != 1 || !strings.Contains(buy.buttons[0].label, "Buy 5 bales of cloth") {
		t.Fatal(buy)
	}
	buy.buttons[0].do()
	if p.StillToLoad() != 0 || g.hold.Cargo.Amount(i.Product) != 5 || g.merchantQty != -1 {
		t.Fatal("lost order", g.tradeReceipt)
	}
	press(g, "Left")
	h.Opening = p.Market().Stock(i.Demand)
	g.hold.Cargo.Set(i.Demand, 5)
	// Each risk should leave the decision with the counter, even on a hotkey.
	for _, risk := range []string{"customs", "buyer", "debt"} {
		g.hold.Cargo.SetStolen(i.Demand, 0)
		g.contrabandOpen = false
		switch risk {
		case "customs":
			g.hold.Cargo.SetStolen(i.Demand, 5)
		case "buyer":
			g.contrabandOpen = true
		case "debt":
			g.debt = rescueDebt{Owed: 60}
		}
		if len(g.workRequest(p).buttons) != 0 || len(g.quayRow(p).buttons) != 0 {
			t.Fatal("offered risky shipment", risk)
		}
		press(g, "F", "Escape", "F", "I")
		if g.hold.Cargo.Amount(i.Demand) != 5 {
			t.Fatal("forced sale", risk)
		}
	}
}

func TestAnchorageQuote(t *testing.T) {
	g := harbourStart(t, false)
	p := g.offshorePort()
	press(g, "Enter")
	before, hold, debt := *p.Market(), g.hold, g.debt
	s := g.offshoreScreen()
	if !strings.Contains(s.rows[0].text, "47 gold") {
		t.Fatal("wrong whole load", s.rows)
	}
	targets := g.overlayCardTargets(s)
	targets[2].action()
	if !g.orderBoat.Buy || g.orderBoat.Good != economy.GoodCloth || !strings.Contains(g.boatQuote(p), "44 gold") {
		t.Fatal("buy quote", g.orderBoat, g.boatQuote(p))
	}
	press(g, "B", "2")
	if g.orderBoat.Buy || g.orderBoat.Units != 10 || g.orderBoat.Good != economy.GoodPowder || before != *p.Market() || hold != g.hold || debt != g.debt {
		t.Fatal("loading a boat changed the voyage", g.orderBoat)
	}
	g.debt = rescueDebt{Owed: 60, Quarters: 3}
	market := before
	want, _ := g.debt.split(sloopSale(&market, g.economyCfg, g.orderBoat.Good, 10))
	if !strings.Contains(g.boatQuote(p), fmt.Sprintf("%d gold", want)) || g.debt.Owed != 60 {
		t.Fatal("rescue debt preview", g.boatQuote(p))
	}
	g.hold.Cargo.SetStolen(g.orderBoat.Good, 1)
	if !strings.Contains(g.boatQuote(p), "stolen") {
		t.Fatal("missing reason")
	}
	press(g, "Enter")
	if g.boatAway() {
		t.Fatal("sent a stolen lot")
	}
}

func TestTradeScenesFit(t *testing.T) {
	g := harbourStart(t, true)
	press(g, "Enter", "M")
	p := g.dockTown
	for _, stage := range []town.Facility{town.Landing, town.Idle, town.Developed} {
		h := &p.Harbour
		h.Warehouse, h.Quay, h.Boatyard, h.DeepQuay, h.Shipyard = stage, stage, stage, stage, stage
		h.Opening = p.Market().Stock(p.Industry().Demand)
		h.ExportOpening = p.Market().Stock(p.Industry().Product)
		for _, qty := range []int{1, 5, -1} {
			g.merchantQty = qty
			s := g.dockMerchantScreen(p)
			checkChoiceLayout(t, g, s)
			if len(wrapTextPixels(g.quayRow(p).subtext, 608, gfx.FaceStory())) > 3 {
				t.Error(g.quayRow(p).subtext)
			}
			for _, r := range s.rows[1 : 1+economy.GoodCount] {
				if gfx.TextWidthFace(r.text, gfx.FaceTitle())+gfx.TextWidthFace(r.badge, gfx.FaceHeading()) > 209 || gfx.TextWidthFace(r.subtext, gfx.FaceBody()) > 212 || gfx.TextWidthFace(r.detail, gfx.FaceHeading()) > 212 {
					t.Error(r.text, r.badge)
				}
			}
		}
		for j := range harbourSites(p) {
			g.visitSite(j)
			s := g.worksScreen()
			checkChoiceLayout(t, g, s)
			r := g.workRequest(p)
			if len(wrapTextPixels(r.subtext, 861, gfx.FaceStory())) > 2 || len(wrapTextPixels(r.detail, 860, gfx.FaceTitle())) > 2 || len(wrapTextPixels(r.badge, 775, gfx.FaceHeading())) > 2 {
				t.Error(r)
			}
			for _, b := range s.trade.buttons {
				for _, target := range s.trade.targets {
					if b.rect.Overlaps(target.rect) {
						t.Error("site covers button", b.label)
					}
				}
			}
		}
	}
}

func TestMarketDoubleTapKeepsTheReturnCargoAshore(t *testing.T) {
	g := harbourStart(t, true)
	p := g.adjacentDockTown()
	i := p.Industry()
	p.Harbour.Opening = p.Market().Stock(i.Demand)
	p.Harbour.ExportOpening = p.Market().Stock(i.Product)
	press(g, "Enter", "M")
	if !g.merchantDelivery {
		t.Fatal("the merchant ignored the cargo we brought")
	}
	press(g, "F", "F")
	if p.StillNeeded() != 0 || p.StillToLoad() != town.SupplyLot || g.hold.Cargo.Amount(i.Product) != 0 {
		t.Fatal("second press reversed the trade")
	}
	press(g, "Escape", "M", "F")
	if p.StillToLoad() != 0 {
		t.Fatal("no return cargo on the next visit")
	}
}

func TestTradeScenesAllCargo(t *testing.T) {
	g := harbourStart(t, true)
	press(g, "Enter", "M")
	for i, good := range economy.AllGoods {
		clickOn(g, marketCard(i))
		s := g.dockMerchantScreen(g.dockTown)
		r := s.rows[i+1]
		if g.merchantSel != i || !r.selected || r.icon != cargoIcon(good) || !strings.Contains(r.subtext, fmt.Sprintf("%d fit", g.hold.Cargo.Fits(good))) {
			t.Fatal("missing goods at the counter", good, r)
		}
	}
	g = harbourStart(t, false)
	press(g, "Enter")
	for _, buy := range []bool{false, true} {
		for i, good := range economy.AllGoods {
			j := i
			if !buy {
				j += economy.GoodCount
			}
			clickOn(g, freightRect(j))
			if g.orderBoat.Good != good || g.orderBoat.Buy != buy {
				t.Fatal("selected the wrong cargo", j, g.orderBoat)
			}
			press(g, "G", fmt.Sprint(i+1))
			if g.orderBoat.Good != good || g.orderBoat.Buy != buy {
				t.Fatal("key and card disagree", j, g.orderBoat)
			}
		}
	}
}

func TestShoreMagazineRequest(t *testing.T) {
	g := shoreTrial(t)
	press(g, "N")
	untilLanding(t, g, 30)
	press(g, "Enter", "M", "I", "F", "F")
	p := g.dockTown
	request := g.quayRow(p)
	if g.dockPage != dockPageMerchant || g.merchantSel != int(economy.GoodPowder) || g.merchantQty != 3 || !strings.Contains(request.subtext, "3 crates") || len(request.buttons) != 0 {
		t.Fatal("the harbourmaster should show the west battery's actual order", request)
	}
	press(g, "V", "F")
	if g.siege.Assault.Side != "" || g.confirmDelivery != 3 || g.siege.Supplied != 0 {
		t.Fatal("the shortcut accepted or changed a pending pledge")
	}
	press(g, "V", "F")
	if g.siege.Assault.Side != "French" || g.siege.Supplied != 3 || g.imports[p.GetID()] != 3 || len(g.quayRow(p).buttons) != 0 {
		t.Fatal("the west magazine should close after three crates", g.siege)
	}
}

func TestMarketGunnerSpace(t *testing.T) {
	g := harbourStart(t, true)
	const ammo = economy.GoodAmmunition
	g.hold.Cargo.Set(ammo, 5)
	p := g.adjacentDockTown()
	p.Harbour.Opening = p.Market().Stock(ammo)
	press(g, "Enter", "M", "F", "F")
	if g.hold.Cargo.Amount(ammo) != 5 || g.merchantSel != int(ammo) || !strings.Contains(g.quayRow(p).detail, "empty our guns") {
		t.Fatal("the last ammunition needs a decision at the counter")
	}
	press(g, "V")
	if g.roundsAboard() != 0 {
		t.Fatal("the captain can still choose to sell the last crate")
	}
	g.flagship.OpenRounds = 2
	g.stowHold()
	g.hold.Cargo.Set(ammo, 5)
	p.Harbour.Opening = p.Market().Stock(ammo) + 1 // One crate was sold ashore before our delivery.
	press(g, "F")
	s := g.dockMerchantScreen(p)
	if g.roundsAboard() != 2 || !strings.Contains(g.quayRow(p).detail, "no sealed crates") || !strings.Contains(s.rows[1+ammo].subtext, "0 sealed") || !strings.Contains(screenText(s), "open crate") {
		t.Fatal("the gunner's open crate is not for sale", g.roundsAboard(), s.rows[1+ammo].subtext)
	}
}
