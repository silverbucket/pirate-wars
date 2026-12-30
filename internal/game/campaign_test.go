package game

import (
	"os"
	"strings"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"
)

const powderTrial = "../../docs/plan/evidence/cf-3-powder.sav"

func powderCrossing(t *testing.T) *GameState {
	t.Helper()
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := oldSea(42)
	berthAtFlag(t, gs, "English")
	stageFreight(t, gs, economy.GoodPowder, 6).AppointCaptain("Ada Reed")
	gs.company.Hands = 14
	gs.changeStanding("English", 24)
	gs.changeStanding("French", 20)
	advanceTreaties(gs, 11)
	gs.clock = economy.ClockAt(12*economy.TicksPerMonth - 1)
	gs.record(logEntry{Event: "The governors meet tomorrow. Visit the Port Office (F) to hear both sides."})
	return gs
}

func TestCampaignCrossing(t *testing.T) {
	gs := powderCrossing(t)
	if out := os.Getenv("CAMPAIGN_SAVE"); out != "" {
		if err := gs.saveVoyage(out); err != nil {
			t.Fatal(err)
		}
	}
	save := gs.snapshot()
	for _, path := range []string{"proof", "mediate", "wait", "break", "late"} {
		t.Run(path, func(t *testing.T) {
			gs, err := save.restore(gs.logger)
			if err != nil {
				t.Fatal(err)
			}
			ViewType = world.ViewTypeMainMap
			press(gs, "Enter", "F")
			checkChoiceLayout(t, gs, gs.flagsScreen())
			if !gs.canMediate() || gs.bountyOffer() == nil {
				t.Fatal("missing choice")
			}
			switch path {
			case "proof", "late":
				touch(t, gs, "Accept")
				touch(t, gs, "Take bounty")
				gs.mediate()
				press(gs, "Escape", "Escape", "H", "Down", "Enter", "Down", "Enter", "Escape")
				if gs.pledged("English") || !gs.bounty.Won || len(gs.papers.Receipts) != 1 || gs.diplomacy.Channel.Proof {
					t.Fatal("unfiled prize changed the talks", gs.papers)
				}
				if path == "proof" {
					press(gs, "Enter", "F")
					checkChoiceLayout(t, gs, gs.flagsScreen())
					if !gs.diplomacy.Channel.Proof || gs.standing("English").Score != 34 || gs.hold.Gold != 60 {
						t.Fatal("lost prize", gs.papers)
					}
					press(gs, "Escape", "Escape")
				}
			case "mediate", "break":
				touch(t, gs, "Mediate")
				gs.takeCommission()
				gs.bountyAction()
				if !gs.pledged("French") || gs.commission != "" || gs.bounty.Ship != "" {
					t.Fatal("pledge failed")
				}
				press(gs, "Escape", "Escape")
				if path == "break" {
					press(gs, "H")
					if !strings.Contains(gs.demandRow(gs.hailedTrader()).detail, "pledge") {
						t.Fatal("missing warning")
					}
					press(gs, "Down", "Enter", "Escape")
					if gs.pledged("English") {
						t.Fatal("unlawful demand kept peace pledge")
					}
				}
			default:
				press(gs, "Escape", "Escape")
			}
			gs, err = gs.snapshot().restore(gs.logger)
			if err != nil {
				t.Fatal(err)
			}
			ViewType = world.ViewTypeMainMap
			gs.paused = false
			gs.processTick()
			gs, err = gs.snapshot().restore(gs.logger)
			if err != nil {
				t.Fatal(err)
			}
			ViewType = world.ViewTypeMainMap
			press(gs, "Enter", "F")
			checkChoiceLayout(t, gs, gs.flagsScreen())
			peace := path == "proof" || path == "mediate"
			s := gs.WarState("English")
			if s.AtWar == peace || gs.portProtects(gs.dockTown, gs.player.GetID()) != peace || gs.portProtects(gs.reliefPort(), gs.player.GetID()) != (path == "mediate") || !peace && s.Talks != 18 {
				t.Fatal("wrong outcome", s, gs.diplomacy)
			}
			if path == "late" && (!gs.diplomacy.Channel.Proof || gs.standing("English").Score != 34) {
				t.Fatal("late filing lost")
			}
			if path == "break" && gs.canMediate() {
				t.Fatal("governors accepted a second pledge after a betrayal")
			}
			t.Log(gs.dockTown.GetName(), gs.reliefPort().GetName(), gs.diplomacy)
		})
	}
}

func TestCampaignRelief(t *testing.T) {
	gs := powderCrossing(t)
	p := gs.reliefPort()
	layAlongside(gs, p)
	gs.hold.Cargo.Add(economy.GoodCloth, 5)
	gs.hold.Cargo.SetStolen(economy.GoodCloth, 3)
	press(gs, "Enter", "F")
	touch(t, gs, "Give cloth")
	if gs.diplomacy.Channel.Relief {
		t.Fatal("accepted stolen relief")
	}
	gs.hold.Cargo.SetStolen(economy.GoodCloth, 2)
	checkChoiceLayout(t, gs, gs.flagsScreen())
	gs.refreshActionBar()
	touch(t, gs, "Give cloth")
	gs.sendRelief()
	press(gs, "Escape", "Escape")
	gs.calendarAndMarkets()
	if gs.hold.Cargo.Amount(economy.GoodCloth) != 2 || gs.hold.Cargo.Stolen(economy.GoodCloth) != 2 || !gs.truceCover("French") || gs.truceCover("English") {
		t.Fatal(gs.diplomacy)
	}
}

func TestCampaignMigration(t *testing.T) {
	gs := powderCrossing(t)
	save := gs.snapshot()
	save.Diplomacy = diplomacy{}
	for m := range 12 {
		save.Tick = m * economy.TicksPerMonth
		save.History = nil
		next, err := save.restore(gs.logger)
		if err != nil {
			t.Fatal(m, err)
		}
		if next.WarState("English").AtWar != (m%6 < 4) || next.WarState("Spanish").AtWar != ((m+1)%6 < 4) || (next.WarState("English").Partner == "Spanish") != (m >= 6) {
			t.Fatal(m, next.diplomacy)
		}
	}
	save = gs.snapshot()
	for _, bad := range []front{{Next: 6}, {Next: 13}, {Since: 12, Next: 24}, {Truce: true, Since: 9, Next: 14}} {
		save.Diplomacy.Channel = bad
		if _, err := save.restore(gs.logger); err == nil {
			t.Fatal("accepted impossible treaty", bad)
		}
	}
}

func TestCampaignTrial(t *testing.T) {
	keepView(t)
	gs := atTitle(t, t.TempDir(), 42)
	if err := gs.openTrial(powderTrial); err != nil {
		t.Fatal(err)
	}
	press(gs, "Enter", "F")
	for _, b := range gs.buttons {
		if strings.HasPrefix(b.label, "Mediate") {
			gs.tap(b.rect.Min.X+10, b.rect.Min.Y+10)
			break
		}
	}
	if !gs.pledged("French") {
		t.Fatal("no mediation by mouse")
	}
	press(gs, "Escape", "Escape", "Space")
	gs.processTick()
	if !gs.truceCover("English") || !gs.truceCover("French") {
		t.Fatal("no treaty")
	}
}

func TestCampaignPrizeFromAnEarlierWar(t *testing.T) {
	gs := powderCrossing(t)
	press(gs, "Enter", "F")
	touch(t, gs, "Accept")
	touch(t, gs, "Take bounty")
	press(gs, "Escape", "Escape", "H", "Down", "Enter", "Escape")
	gs.diplomacy.Channel.Relief = true
	advanceTreaties(gs, 12)
	press(gs, "H", "Down", "Enter", "Escape")
	if gs.bounty.Ship != "" || len(gs.papers.Receipts) != 1 || !gs.papers.Receipts[0].Taken || gs.hold.Cargo.Stolen(economy.GoodPowder) != 0 {
		t.Fatal("truce changed the surrender or kept an unearned bounty", gs.papers)
	}
	gs.passMonths(gs.diplomacy.Channel.Next-gs.month(), "Wait out the truce")
	for gs.months.remaining > 0 {
		gs.advanceMonths(120)
	}
	next, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	ViewType = world.ViewTypeMainMap
	press(next, "Enter", "Escape", "Enter")
	if next.diplomacy.Channel.Proof || next.standing("English").Score != 34 || len(next.papers.Receipts) != 0 {
		t.Fatal("old proof reopened a claim or influenced a later war")
	}
}

func TestCampaignPassage(t *testing.T) {
	gs := powderCrossing(t)
	berthAtFlag(t, gs, "Spanish")
	n := stageTrader(t, gs, 6)
	stageShipment(t, gs, gs.adjacentDockTown(), n.GetPos(), "Dutch", economy.GoodCloth, 6)
	gs.changeStanding("Spanish", 24)
	press(gs, "Enter", "F")
	touch(t, gs, "Accept")
	press(gs, "Escape", "Escape", "H", "Down", "Enter", "Down", "Enter", "Escape", "Enter")
	if !gs.diplomacy.Passage.Proof || gs.diplomacy.Channel.Proof {
		t.Fatal("wrong prize court", gs.papers, gs.diplomacy)
	}
	advanceTreaties(gs, 20)
	if !gs.truceCover("Spanish") || gs.truceCover("Dutch") || !gs.WarState("English").AtWar {
		t.Fatal(gs.diplomacy)
	}

	gs = robberyCrossing(t, 6, false)
	s := gs.snapshot()
	s.Traders[0].Flag = "Dutch"
	s.Diplomacy.Passage = front{Next: firstTalks}
	gs, err := s.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	ViewType = world.ViewTypeMainMap
	press(gs, "H")
	if !gs.fighting() {
		t.Fatal("no rescue duel")
	}
	gs.finishRescueDuel(true)
	advanceTreaties(gs, 12)
	if !gs.truceCover("Dutch") || gs.truceCover("Spanish") {
		t.Fatal("no convoy rights", gs.diplomacy)
	}
}

func TestCampaignMobilisation(t *testing.T) {
	gs := powderCrossing(t)
	gs.diplomacy.Channel.Proof = true
	advanceTreaties(gs, 12)
	next := gs.diplomacy.Channel.Next
	advanceTreaties(gs, next-2)
	press(gs, "Enter", "F")
	gs.takeCommission()
	gs.bountyAction()
	checkChoiceLayout(t, gs, gs.flagsScreen())
	if gs.WarState("English").Declaration != next || gs.commission != "" || gs.bounty.Ship != "" {
		t.Fatal("premature orders")
	}
	advanceTreaties(gs, next)
	gs.refreshActionBar()
	touch(t, gs, "Accept")
	if !gs.licensed("French") || gs.truceCover("English") || gs.licensed(gs.WarState("French").Partner) {
		t.Fatal("wrong protection after renewal")
	}
}
