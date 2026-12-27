package game

import (
	"slices"
	"strings"
	"testing"

	"pirate-wars/internal/economy"
)

func TestPostPaysForDistanceAndReservesGross(t *testing.T) {
	gs := crewVoyage(t, 1)
	gs.handleKeyPress("Enter")
	id := gs.job.destination
	if gs.newLetter(id, 37, navigator).reward != 7 || gs.newLetter(id, 44, navigator).reward != 8 {
		t.Fatal("distance quote")
	}
	gs.hold.Cargo.Set(economy.GoodCloth, 5)
	gs.job = gs.newLetter(id, 44, navigator)
	gs.takeLetter()
	if gs.postPoints() != 480 || gs.letterPayout(gs.job) != 3 {
		t.Fatal("did not reserve gross or include opening cargo")
	}
	gs.takeLetter()
	gs.hold.Cargo.Remove(economy.GoodCloth, 5)
	gs.closeDock()
	saved := gs.snapshot()
	loaded, err := saved.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	loaded.enterDock(loaded.markedPort())
	if loaded.courierPaid != 3 || loaded.postPoints() != 480 {
		t.Fatal("offloading, remarking or reloading reset the cargo fee or reserved points")
	}
	for _, bad := range []postAccount{{Spent: -1}, {Spent: 2401}, {Updated: 1}, {Peak: 21}, {Spent: 1, Peak: 5}} {
		saved.Post = &bad
		if _, err := saved.restore(gs.logger); err == nil {
			t.Fatalf("accepted invalid account %+v", bad)
		}
	}
}

func TestPostCeilingAcrossPortsAndReload(t *testing.T) {
	gs := crewVoyage(t, 1)
	gs.handleKeyPress("Enter")
	paid := 0
	for i := 0; i < 8; i++ {
		for gs.job.destination != "" {
			gs.takeLetter()
			target := gs.markedPort()
			gs.closeDock()
			gs.enterDock(target)
			paid += gs.courierPaid
		}
		if paid != 10+7*i || gs.nextLetterTick() != i*240+35 {
			t.Fatalf("after %d months paid %d, funded %d", i, paid, gs.nextLetterTick())
		}
		rows := gs.courierRows()
		if !strings.Contains(rows[len(rows)-1].text, dueDate(gs.nextLetterTick())) {
			t.Fatal("no funding date")
		}
		gs.takeLetter()
		if gs.job.accepted {
			t.Fatal("accepted an unfunded offer")
		}
		gs.closeDock()
		loaded, err := gs.snapshot().restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		gs = loaded
		gs.clock = economy.ClockAt((i + 1) * 240)
		gs.enterDock(gs.adjacentDockTown())
	}
}

func TestLetterCargoPeakSurvivesSale(t *testing.T) {
	gs := crewVoyage(t, 1)
	gs.handleKeyPress("Enter")
	gs.takeLetter()
	gs.openDockPage(dockPageMerchant)
	gs.merchantQty = 5
	gs.buyGoodAtDock(economy.GoodRum)
	gs.sellGoodAtDock(economy.GoodRum)
	if gs.hold.Cargo.Total() != 0 || gs.post.Peak != 5 || gs.letterPayout(gs.job) != max(1, gs.job.reward-5) {
		t.Fatalf("wrong payout after sale %+v", gs.post)
	}
}

func TestLetterPeakSurvivesSmallerHold(t *testing.T) {
	gs := crewVoyage(t, 1)
	gs.hold.Cargo = economy.NewCargoHold(40)
	gs.hold.Cargo.Add(economy.GoodRum, 35)
	gs.handleKeyPress("Enter")
	gs.takeLetter()
	gs.closeDock()
	if gs.post.Peak != maxLetterGold {
		t.Fatal("opening load did not saturate the fee")
	}
	// The new configuration keeps excess cargo until the captain unloads it.
	loaded, err := gs.snapshot().restore(gs.logger)
	if err != nil || loaded.hold.Cargo.Total() != 35 {
		t.Fatal("lost overloaded hold", err)
	}
	loaded.hold.Cargo.Remove(economy.GoodRum, 35)
	again, err := loaded.snapshot().restore(gs.logger)
	if err != nil || again.post.Peak != maxLetterGold || again.letterPayout(again.job) != 1 {
		t.Fatal("lost peak after sale with a smaller hold", err)
	}
}

func TestPostReservesBrokerShareAndDeclinesUnpaidLetter(t *testing.T) {
	gs := crewVoyage(t, 1)
	h := &gs.company.Officers[0]
	h.Post = quartermaster
	h.Share = 2
	gs.handleKeyPress("Enter")
	dest := gs.offers[theirLetter].destination
	gs.job = gs.newLetter(dest, 44, quartermaster)
	gs.takeLetter()
	if gs.job.reward != 6 || gs.postPoints() != 480 {
		t.Fatal("share was not reserved with the full 8g")
	}
	gs.closeDock()
	gs.enterDock(gs.markedPort())
	if gs.courierPaid != 6 {
		t.Fatal("broker share was charged twice")
	}
	if slices.ContainsFunc(gs.otherLetters(), func(j courierJob) bool { return j.broker != 0 }) {
		t.Fatal("offered a letter that only pays the broker")
	}
}
