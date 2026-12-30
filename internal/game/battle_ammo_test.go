package game

import (
	"path/filepath"
	"strings"
	"testing"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/world"
)

func TestAmmoVoyageRestart(t *testing.T) {
	gs := seaBattle(t)
	press(gs, "Space", "Space")
	gs.stepDuel()
	if v := gs.duel.now; len(v.Shots) == 0 || v.You.Ammo.Rounds != 33 || gs.roundsAboard() != 36 {
		t.Fatal("expected three rounds in flight and an unchanged voyage")
	}
	path := filepath.Join(t.TempDir(), "battle")
	if err := gs.saveVoyage(path); err != nil {
		t.Fatal(err)
	}
	if err := gs.loadVoyage(path); err != nil {
		t.Fatal(err)
	}
	if d := gs.duel; d.now.Step != 0 || d.now.You.Ammo.Rounds != 36 || gs.hold.Cargo.Used() != 1 {
		t.Fatal("reload charged for an unfinished battle")
	}
	press(gs, "Space", "Space")
	gs.stepDuel()
	press(gs, "Y", "Y")
	runDuel(gs, 20)
	if !gs.duel.fight.Done() || gs.roundsAboard() != 33 {
		t.Fatal("striking with a volley in flight lost the debit")
	}
	reload(t, gs)
}

func TestAmmoVoyageTwoBattles(t *testing.T) {
	gs := openWater(t, ship.Brig)
	const ammo = economy.GoodAmmunition
	gs.hold.Cargo.Add(ammo, 1)
	gs.quarry().SetOpenRounds(36)
	id := gs.quarry().GetID()
	gs.duel = gs.newBattle(gs.quarry())
	r := endResult(gs, func(you, them *rules.After) { you.RoundsUsed, them.RoundsUsed = 7, 5 })
	gs.settleBattle(r)
	if gs.duel.opened != 1 {
		t.Fatal("the gunner failed to report the broken seal")
	}
	gs.closeBattle()
	again, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	gs = again
	if gs.roundsAboard() != 29 || gs.hold.Cargo.Amount(ammo) != 0 || gs.hold.Cargo.Used() != 1 {
		t.Fatalf("the open crate should occupy one space with 29 rounds, got %+v and %d", gs.hold.Cargo, gs.roundsAboard())
	}
	gs.spendRest()
	foe := gs.npcs.GetByID(id)
	gs.hailShip(foe)
	gs.startBattle()
	if !gs.fighting() || gs.duel.now.You.Ammo.Rounds != 29 || gs.duel.fight.View(rules.B).You.Ammo.Rounds != 31 {
		t.Fatal("either the rematch or its remaining ammunition was lost")
	}
	gs.settleBattle(r)
	if !gs.fighting() {
		t.Fatal("a stale result ended the rematch")
	}
	endBattle(gs, func(you, them *rules.After) {
		you.RoundsUsed, them.RoundsUsed, them.Outcome = 27, 8, rules.Captured
	})
	readScene(gs)
	gs.handleKeyPress("4")
	if len(gs.prizes) != 1 || ViewType != world.ViewTypeShips {
		t.Fatal("could not take the prize")
	}
	p := gs.prizes[0]
	if gs.roundsAboard() != 2 || p.Vessel.OpenRounds != 23 || p.cargoView().free() != p.hold()-p.Cargo.Used()-1 {
		t.Fatalf("unexpected stores after capture: %d and %+v", gs.roundsAboard(), p)
	}
	reload(t, gs)
	if why := gs.commandReason(p); why != "" {
		t.Fatal(why)
	}
	gs.takeCommand(p)
	if gs.flagship.OpenRounds != 23 || p.Vessel.OpenRounds != 2 || !gs.hold.Cargo.OpenCrate {
		t.Fatal("ammunition followed the captain instead of the ship")
	}
	reload(t, gs)
	gs.takeCommand(p)
	gs.spendRounds(2)
	if gs.roundsAboard() != 0 || gs.hold.Cargo.Used() != 0 || p.Vessel.OpenRounds != 23 {
		t.Fatal("the last two rounds should release exactly one space on the sloop")
	}
	reload(t, gs)
}

func TestAmmoVoyageEmpty(t *testing.T) {
	gs := pirateDuel(t)
	d := gs.duel
	if !d.now.You.Ammo.Empty() || d.fight.View(rules.B).You.Ammo.Rounds != 36 {
		t.Fatal("rum should leave the guns empty against an armed pirate")
	}
	press(gs, "Space", "Space")
	gs.stepDuel()
	if !d.now.You.Ammo.Empty() || d.now.You.Pieces() != 0 {
		t.Fatal("fired an empty gun")
	}
	press(gs, "B")
	if d.duty() != rules.BoardHer {
		t.Fatal("empty guns prevented boarding")
	}
	endBattle(gs, func(_, them *rules.After) { them.RoundsUsed = 36 })
	again, err := gs.snapshot().restore(gs.logger)
	if err != nil || again.pirate.Ship.Condition().OpenRounds != 0 || again.hold.Cargo.FreeSpace() != 0 {
		t.Fatalf("escaping or reloading replenished the pirate or consumed rum: %v", err)
	}
}

func TestAmmoVoyageCrates(t *testing.T) {
	gs := newsVisit(t, 42)
	press(gs, "M", "Down", "B")
	const ammo = economy.GoodAmmunition
	if gs.hold.Cargo.Amount(ammo) != 1 || gs.roundsAboard() != 36 || !strings.Contains(screenText(gs.dockOverlayScreen()), "board or run") {
		t.Fatal("expected a warning about selling the last crate")
	}
	gs.hold.Cargo.Load(ammo, 2, 1)
	gs.spendRounds(37)
	c := &gs.hold.Cargo
	if c.Stolen(ammo) != 0 || c.Amount(ammo) != 1 || c.Used() != 2 || gs.roundsAboard() != 71 {
		t.Fatal("crossing two seals lost ammunition or duplicated stolen cargo")
	}
	press(gs, "V", "V")
	if gs.roundsAboard() != 35 || c.Used() != 1 || c.Amount(ammo) != 0 {
		t.Fatal("sold an open crate")
	}
	checkChoiceLayout(t, gs, gs.dockOverlayScreen())
	reload(t, gs)
	c.Add(economy.GoodTimber, 9)
	if c.FreeSpace() != 1 || c.Fits(economy.GoodTimber) != 0 || c.Pack(economy.Manifest{ammo: 3})[ammo] != 1 {
		t.Fatal("a transfer would overfill the hold")
	}
	gs.spendRounds(35)
	if c.Used() != 18 || c.Fits(economy.GoodTimber) != 1 {
		t.Fatal("an exhausted crate still occupied space")
	}
	for _, n := range []int{-1, ship.RoundsPerCrate + 1} {
		s := gs.snapshot()
		s.Flagship.OpenRounds = n
		if _, err := s.restore(gs.logger); err == nil {
			t.Fatalf("accepted %d rounds in one open crate", n)
		}
	}
}

// Replay the desktop opening, including the turn to break contact. An
// empty gunner can make the very same escape without opening another crate.
func TestAmmoVoyageBreakAway(t *testing.T) {
	for _, rounds := range []int{36, 0} {
		gs := seaBattle(t)
		if rounds == 0 {
			gs.spendRounds(36)
			gs.duel = gs.newBattle(gs.quarry())
		}
		press(gs, "Space", "Space")
		runDuel(gs, 5)
		press(gs, "A", "A", "A", "C")
		runDuel(gs, 110)
		r := gs.duel.fight.Result()
		if !gs.duel.fight.Done() || r.Cause != rules.Escaped || gs.fighting() || r.Ships[rules.A].RoundsUsed != min(rounds, 3) {
			t.Fatalf("opening with %d rounds, got %s after %d discharges", rounds, r.Cause, r.Ships[rules.A].RoundsUsed)
		}
		press(gs, "Enter")
		gs.spendRest()
		again, err := gs.snapshot().restore(gs.logger)
		if err != nil || again.roundsAboard() != max(0, rounds-3) {
			t.Fatalf("ammunition changed after returning to sea: %v", err)
		}
	}
}

func TestAmmoVoyageOldHold(t *testing.T) {
	keepView(t)
	gs := atTitle(t, t.TempDir(), 9)
	if err := gs.openTrial("../../docs/plan/evidence/career-hold.sav"); err != nil {
		t.Fatal(err)
	}
	if gs.roundsAboard() != 36 || gs.flagship.OpenRounds != 0 || gs.hold.Cargo.Used() != 3 {
		t.Fatal("gave an old captain a second crate or moved the existing one")
	}
	gs.spendRounds(3)
	if gs.roundsAboard() != 33 || gs.hold.Cargo.Amount(economy.GoodAmmunition) != 0 || gs.hold.Cargo.Used() != 3 {
		t.Fatal("opening the old crate changed the load")
	}
	reload(t, gs)
}

func TestAmmoVoyageTransfer(t *testing.T) {
	gs, p := take(t, ship.Brig)
	p.Order, p.Port, p.Route = withYou, "", nil
	p.Vessel.OpenRounds = 1
	p.Cargo = economy.Manifest{economy.GoodCloth: p.hold() - 2}
	p.Stolen = economy.Manifest{}
	gs.hold.Cargo.Add(economy.GoodAmmunition, 2)
	gs.spendRounds(5)
	if gs.giveLoad(p).count() != 1 || p.cargoView().free() != 1 {
		t.Fatal("expected room for one sealed crate")
	}
	gs.giveGoods(p)
	if p.cargoView().free() != 0 || p.Cargo[economy.GoodAmmunition] != 1 || p.Vessel.OpenRounds != 1 || gs.roundsAboard() != 31 {
		t.Fatal("the transfer mixed open crates or ignored space")
	}
	if gs.giveLoad(p).count() != 0 || gs.hold.Cargo.Used() != 1 {
		t.Fatal("the open crate was offered for transfer")
	}
	reload(t, gs)
}
