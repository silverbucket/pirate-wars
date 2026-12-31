package game

import (
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"
)

const rendezvousTrial = "../../docs/plan/evidence/fleet-rendezvous.sav"

func TestMeetPrizeWithLetter(t *testing.T) {
	keepView(t)
	gs := atTitle(t, t.TempDir(), 42)
	if err := gs.openTrial(rendezvousTrial); err != nil {
		t.Fatal(err)
	}
	p := gs.shownShip()
	press(gs, "Enter", "Y")
	offers := gs.shipsButtons()
	first := gs.job
	if first.destination == p.Port || gs.courierPaid != 10 || first.accepted {
		t.Fatal("expected another offer", first)
	}
	press(gs, "Escape")
	if gs.job != first || gs.course.Active {
		t.Fatal("looking changed orders")
	}
	press(gs, "Y")
	clickWatch(t, gs, "Sail with the 8g letter")
	if !gs.job.accepted || gs.job.destination != p.Port || gs.course.PortID != p.Port || !gs.course.Active || gs.paused || ViewType != world.ViewTypeMainMap || p.Sale != (prizeSale{Good: economy.GoodIndigo, Units: 2}) {
		t.Fatal("orders", gs.job, gs.course.PortID, p.Sale)
	}
	restored, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	gs.replaceVoyage(restored)
	p = gs.shownShip()
	press(gs, "Y")
	underway := gs.shipsButtons()
	if len(offers) != len(underway) {
		t.Fatal("departure changed the chart controls")
	}
	for i, b := range underway {
		if b.rect != offers[i].rect || !b.enabled && b.disabledReason == "" {
			t.Fatal("moved or unexplained order", b.label)
		}
	}
	press(gs, "Escape", "Space")
	for range 560 {
		if gs.adjacentDockTown() == gs.markedPort() {
			break
		}
		sailTick(gs)
	}
	if !gs.alongside(p) || p.Sale.Units != 0 || p.goods() != 0 {
		t.Fatal("missed the meeting", p.Name, p.Order, p.Sale)
	}
	press(gs, "Enter")
	if gs.courierPaid != 8 || gs.hold.Gold != 169 || gs.stores.Arrears != 0 {
		t.Fatal("wrong settlement", gs.courierPaid, gs.hold.Gold)
	}
	press(gs, "Y", "W")
	if p.Order != withYou {
		t.Fatal("could not rejoin")
	}
}
