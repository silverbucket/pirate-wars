package game

import (
	"fmt"
	"strings"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestRescueDebtQuarterAndPayoff(t *testing.T) {
	for _, bad := range []rescueDebt{{-1, 0}, {121, 0}, {0, 1}, {1, -1}, {1, 4}} {
		if bad.valid() {
			t.Fatalf("accepted invalid rescue debt %+v", bad)
		}
	}
	start := rescueDebt{Owed: 120}
	d := start
	purse := 0
	for gross := 1; gross <= 500; gross++ {
		paid, next := d.split(1)
		purse += paid
		d = next
		batch, once := start.split(gross)
		if !d.valid() || d != once || purse != batch || purse != gross-min(120, gross/4) {
			t.Fatalf("after %dg: purse %d, debt %+v, batch %d %+v", gross, purse, d, batch, once)
		}
	}
	if d != (rescueDebt{}) {
		t.Fatal("paid-off debt still collects", d)
	}
}

func TestRescueDebtMerchantAndPrize(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	press(gs, "Enter", "M")
	gs.debt = rescueDebt{Owed: 60, Quarters: 3}
	const good = economy.GoodRum
	gs.hold.Cargo.Add(good, 1)
	market := gs.dockTown.Market()
	price := market.SellPrice(good, gs.economyCfg)
	cut := (price + 3) / 4
	before := gs.hold.Gold
	s := gs.dockMerchantScreen(gs.dockTown)
	row := s.rows[len(s.rows)-1]
	if !strings.Contains(row.buttons[1].label, fmt.Sprintf("+%dg", price-cut)) || !strings.Contains(screenText(s), fmt.Sprintf("%dg to rescue debt", cut)) || gs.debt != (rescueDebt{60, 3}) {
		t.Fatal("merchant preview changed debt or hid payment", row.buttons[1].label, screenText(s), gs.debt)
	}
	row.buttons[1].do()
	if gs.hold.Gold != before+price-cut || gs.debt != (rescueDebt{60 - cut, (price + 3) % 4}) {
		t.Fatal("wrong sale balance", gs.hold.Gold, gs.debt)
	}
	if len(gs.history) < 2 || !strings.Contains(string(gs.history[len(gs.history)-2].Event), "withheld") {
		t.Fatal("deduction missing from log", gs.history)
	}
	gs.bounty = bounty{Won: true, Port: gs.dockTown.GetID()}
	gs.collectBounty()
	gs.collectBounty()
	total := price + bountyPay
	cut = (total + 3) / 4
	if gs.hold.Gold != before+total-cut || gs.debt != (rescueDebt{60 - cut, (total + 3) % 4}) {
		t.Fatal("wrong prize payment", gs.hold.Gold, gs.debt)
	}
	gs.debt = rescueDebt{Owed: gs.debt.Owed, Quarters: 2}
	press(gs, "Escape", "Escape")
	next, err := gs.snapshot().restore(gs.logger)
	if err != nil || next.debt != gs.debt {
		t.Fatal("lost debt or fractional share on reload", err)
	}
}

func TestRescueDebtSmuggling(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	press(gs, "Enter", "T")
	gs.debt = rescueDebt{Owed: 60}
	gs.contrabandOpen = true
	good := gs.dockTown.Industry().Demand
	gs.hold.Cargo.Add(good, contrabandLot)
	gross := gs.lotValue(*gs.dockTown.Market(), good) + contrabandPremium
	before := gs.hold.Gold
	tryLuck(t, gs, true)
	press(gs, "R")
	if gs.hold.Gold != before+gross-gross/4 || gs.debt != (rescueDebt{60 - gross/4, gross % 4}) {
		t.Fatal("expected one deduction on sale plus premium", gs.hold.Gold, gs.debt)
	}
}
