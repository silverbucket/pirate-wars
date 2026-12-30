package game

import (
	"os"
	"strings"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"
)

// Rose Cay issued the warrant. The captain catches up with the merchant
// off Old Lantern, a second Spanish port, before she can unload.
func spanishWarrantVoyage(t *testing.T) *GameState {
	t.Helper()
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := oldSea(8)
	advanceTreaties(gs, 17)
	gs.changeStanding("Spanish", 50)
	gs.company.Hands = 14
	gs.company.Officers[0].XP = 1
	port := func(name string) *town.Town {
		return findPort(t, gs, name, func(p *town.Town) bool { return p.GetFlag() == "Spanish" && p.GetName() == name })
	}
	home, away := port("Rose Cay"), port("Old Lantern")
	layAlongside(gs, away)
	at := gs.player.GetPos()
	n := stageTrader(t, gs, 6)
	stageShipment(t, gs, home, n.GetPos(), "Dutch", economy.GoodCloth, 6).AppointCaptain("Elske Vos")
	layAlongside(gs, home)
	press(gs, "Enter", "F")
	checkAudienceFit(t, gs)
	touch(t, gs, "Take bounty")
	checkAudienceFit(t, gs)
	press(gs, "Escape", "Escape")
	gs.player.SetPos(at)
	gs.record(logEntry{Event: "Elske Vos is alongside. Ask at the Port Office in Old Lantern about the bounty from Rose Cay."})
	return reloaded(t, gs)
}

func TestSpanishCourt(t *testing.T) {
	gs := spanishWarrantVoyage(t)
	if out := os.Getenv("COURT_SAVE"); out != "" {
		if err := gs.saveVoyage(out); err != nil {
			t.Fatal(err)
		}
	}
	press(gs, "Enter")
	checkWaterfront(t, gs)
	if gs.dockFocus != dockPageFlags || !strings.Contains(gs.portOffice().story, "Rose Cay") {
		t.Fatal("missing lead on arrival", gs.portOffice())
	}
	press(gs, "F")
	if !strings.Contains(gs.audienceSpeech().words, "+60") {
		t.Fatal("missing route to ally standing", gs.audienceSpeech())
	}
	checkAudienceFit(t, gs)
	touch(t, gs, "Accept")
	checkAudienceFit(t, gs)
	press(gs, "Escape")
	checkWaterfront(t, gs)
	press(gs, "Escape", "H", "Down", "Enter", "Down", "Enter")
	if !strings.Contains(gs.activeNotice(), "any Spanish port") {
		t.Fatal("wrong collection instructions", gs.activeNotice())
	}
	press(gs, "Escape")
	if !gs.bounty.Won || gs.standing("Spanish").Score != 50 || gs.hold.Cargo.Amount(economy.GoodCloth) != 3 {
		t.Fatal("wrong seizure", gs.bounty, gs.standing("Spanish"), gs.hold.Cargo)
	}
	gold := gs.hold.Gold
	gs = reloaded(t, gs)
	press(gs, "Enter")
	if gs.standing("Spanish").Score != 60 || !gs.diplomacy.Passage.Proof || gs.bounty.Won || gs.hold.Gold != gold+bountyPay {
		t.Fatal("filing proof should let an ally collect here", gs.bounty, gs.standing("Spanish"), gs.hold.Gold, gs.activeNotice())
	}
	press(gs, "Escape")
	gs = reloaded(t, gs)
	press(gs, "Enter")
	if gs.hold.Gold != gold+bountyPay {
		t.Fatal("bounty paid twice")
	}
}

func TestSpanishCourtOnePointShort(t *testing.T) {
	gs := spanishWarrantVoyage(t)
	gs.changeStanding("Spanish", -1)
	press(gs, "Enter", "F")
	checkAudienceFit(t, gs)
	touch(t, gs, signReply)
	press(gs, "Escape", "Escape", "H", "Down", "Enter", "Down", "Enter", "Escape", "Enter")
	if !gs.bounty.Won || gs.portScore(gs.dockTown) != 59 {
		t.Fatal("collector should keep the warrant open", gs.bounty, gs.standing("Spanish"))
	}
	checkWaterfront(t, gs)
	press(gs, "F")
	checkAudienceFit(t, gs)
	checkChoiceLayout(t, gs, gs.flagsScreen())
	touch(t, gs, sailBounty)
	if gs.paused {
		press(gs, "Space")
	}
	sailToMarkedBuyer(t, gs)
	gold := gs.hold.Gold
	press(gs, "Enter")
	if gs.dockTown.GetName() != "Rose Cay" || gs.bounty.Won || gs.hold.Gold < gold+bountyPay || gs.markedLead.TownID != "" {
		t.Fatal("issuing port should pay and retire the course mark", gs.hold.Gold, gold, gs.markedLead, gs.bounty)
	}
}

func TestSpanishCourtAfterTruce(t *testing.T) {
	gs := spanishWarrantVoyage(t)
	gs.company.Officers[0].XP = 0
	press(gs, "H", "Down", "Enter", "Down", "Enter", "Escape")
	if !gs.bounty.Won {
		t.Fatal("missing prize")
	}
	gs.diplomacy.Passage.Proof = true
	advanceTreaties(gs, 20)
	gs = reloaded(t, gs)
	press(gs, "Enter", "F")
	if !gs.truceCover("Spanish") || !gs.bounty.Won {
		t.Fatal("patrol cover alone cannot cash a warrant", gs.bounty, gs.diplomacy.Passage)
	}
	checkAudienceFit(t, gs)
	touch(t, gs, markBounty)
	press(gs, "Escape", "Escape")
	gs = reloaded(t, gs)
	if gs.markedLead != gs.bounty.mark() {
		t.Fatal("lost chart mark")
	}
	gs.changeStanding("Spanish", 10)
	gs.debt = rescueDebt{Owed: 12}
	gold := gs.hold.Gold
	press(gs, "Enter")
	if gs.bounty.Won || gs.markedLead.TownID != "" || gs.hold.Gold != gold+8 || gs.debt.Owed != 10 {
		t.Fatal("truce payment or debt incorrect", gs.bounty, gs.hold.Gold, gold, gs.debt, gs.markedLead)
	}
}

func TestSpanishCourtChecksBothFlagsAndLocalRegister(t *testing.T) {
	gs := spanishWarrantVoyage(t)
	gs.bounty.Won = true
	home := gs.towns.GetByID(gs.bounty.Port)
	away := gs.adjacentDockTown()
	other := findPort(t, gs, "English", func(p *town.Town) bool { return p.GetFlag() == "English" })
	gs.changeStanding("English", 60)
	gs.decideStanding("Spanish", 10, home.GetID())
	gs.dockTown = away
	gs.collectBounty()
	if !gs.bounty.Won {
		t.Fatal("paid before the office learned of our standing")
	}
	gs.changeStanding("Spanish", 1)
	gs.dockTown = other
	gs.collectBounty()
	if !gs.bounty.Won {
		t.Fatal("English court redeemed Spanish bounty")
	}
	gs.bounty.Port = other.GetID()
	gs.dockTown = away
	gs.collectBounty()
	if !gs.bounty.Won {
		t.Fatal("Spanish court redeemed English bounty")
	}
}
