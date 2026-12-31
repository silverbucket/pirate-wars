package game

import (
	"testing"

	"pirate-wars/internal/economy"
)

func TestSettlementHarbourCombat(t *testing.T) {
	for _, key := range []string{"Q", "E"} {
		t.Run(key, func(t *testing.T) {
			gs := termsTrial(t, "sable-cove")
			p := gs.linePort()
			flag, enemy := p.GetFlag(), gs.navy.flag
			if key == "E" {
				flag, enemy = enemy, flag
			}
			before, rival := gs.standing(flag).Score, gs.standing(enemy).Score
			deadline := gs.navy.Line.Deadline
			rounds := gs.roundsAboard()
			for wave := range 2 {
				tick := gs.clock.CurrentTick()
				if !gs.landingOrders() {
					t.Fatal("missing orders", gs.navy.Line, gs.atBattlements(), gs.activeNotice(), gs.heldNotice, gs.lineReport, gs.battleUnavailable())
				}
				press(gs, key, key)
				h := gs.harbourFight
				if h == nil || !h.briefing || h.Time != 0 || h.East != (wave == 1) || h.Defend != (key == "Q") || h.attacker != "French" || h.defender != "English" || h.port != p.GetName() {
					t.Fatal("wrong plan", h)
				}
				press(gs, "Escape")
				if gs.standing(enemy).Score != rival-wave*reliefStanding || gs.atLanding() || gs.roundsAboard() != rounds {
					t.Fatal("preview committed")
				}
				if wave == 1 {
					opposite := "Q"
					if key == "Q" {
						opposite = "E"
					}
					press(gs, opposite)
					if gs.atLanding() {
						t.Fatal("changed allegiance")
					}
				}
				if wave == 0 {
					buttons := gs.lineButtons()
					clickOn(gs, buttons[map[string]int{"Q": 1, "E": 2}[key]].rect)
					clickOn(gs, startLandingButton)
				} else {
					press(gs, key, "Enter")
				}
				if !gs.atLanding() || gs.harbourFight.briefing || gs.harbourFight.Defend != (key == "Q") {
					t.Fatal("the captain’s order did not start combat")
				}
				sailLanding(gs, 2400, 2, false)
				h = gs.harbourFight
				if h.Stopped() != 2 {
					t.Fatal("landing", wave, h.Hits, h.Hull, h.Rounds)
				}
				gs.endLanding()
				if gs.roundsAboard() != h.Rounds || gs.roundsAboard() >= rounds || gs.flagship.H != h.Hull || gs.clock.CurrentTick() != tick || gs.navy.Line.Deadline != deadline || gs.standing(flag).Score != before+(wave+1)*3 || gs.standing(enemy).Score != rival-reliefStanding {
					t.Fatal("lost costs or credit", gs.navy.Line, gs.standing(flag), gs.standing(enemy))
				}
				rounds = h.Rounds
				gs = reloadScene(t, gs)
				press(gs, key)
				if gs.atLanding() || gs.navy.Line.Landings.Stopped[wave] != 2 {
					t.Fatal("replayed landing after reload")
				}
				// A normal delivery would drive off the brig. Losing two
				// batteries must actually change the outcome at this port.
				if wave == 0 && key == "E" {
					gs.linePort().Market().SetStock(economy.GoodAmmunition, reliefLot, gs.economyCfg)
				}
				for range reliefWatch {
					gs.worldTick()
				}
			}
			gs = reloadScene(t, gs)
			if gs.clock.CurrentTick() != deadline || gs.linePort() != nil || gs.towns.GetByID(p.GetID()).GetFlag() != flag || gs.standing(flag).Score != before+6 {
				t.Fatal("wrong settlement", gs.accords, gs.standing(flag))
			}
		})
	}
}

func TestSettlementLandingWithdrawal(t *testing.T) {
	gs := termsTrial(t, "sable-cove")
	p := gs.linePort()
	press(gs, "Q", "Enter")
	sailLanding(gs, 1200, 1, false)
	gs.endLanding()
	if gs.navy.Line.fortNeed() != 2 || p.Market().Stock(economy.GoodAmmunition) != 0 {
		t.Fatal("partial defence", gs.navy.Line)
	}
	press(gs, "Enter", "F", "Tab", "Enter")
	if gs.merchantQty != 2 {
		t.Fatal("wrong market shortfall", gs.merchantQty)
	}
	press(gs, "V", "Escape", "Escape")
	for range reliefWatch {
		gs.worldTick()
	}
	if gs.linePort() != nil || gs.lineReport != fortSaved || gs.navy.Line.Rewarded || gs.navy.Line.Landings != (careerLandings{}) {
		t.Fatal("wrong supply credit", gs.navy.Line)
	}
}
