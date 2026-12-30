package game

import (
	"os"
	"strings"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"
)

func envoyVoyage(t *testing.T) *GameState {
	t.Helper()
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := oldSea(3)
	berthAtFlag(t, gs, "English")
	stageTrader(t, gs, 6).AppointCaptain("Ada Reed")
	gs.company.Officers[0].XP = 1
	gs.changeStanding("English", 20)
	gs.changeStanding("French", 10)
	gs.record(logEntry{Event: "A French crew survived the wreck. The collector needs a captain at the Port Office."})
	return gs
}

func TestEnvoyPassage(t *testing.T) {
	gs := envoyVoyage(t)
	if out := os.Getenv("ENVOY_SAVE"); out != "" {
		if err := gs.saveVoyage(out); err != nil {
			t.Fatal(err)
		}
	}
	press(gs, "Enter")
	checkWaterfront(t, gs)
	press(gs, "F")
	if gs.envoyPort == "" || gs.canMediate() {
		t.Fatal("no passage or premature talks")
	}
	checkAudienceFit(t, gs)
	checkChoiceLayout(t, gs, gs.flagsScreen())
	touch(t, gs, carryRoll)
	checkAudienceFit(t, gs)
	start := gs.dockTown.GetID()
	id := gs.diplomacy.Channel.Roll
	if gs.markedLead.TownID != id || gs.markedPort().GetFlag() != "French" || !gs.pledged("French") {
		t.Fatal("missing destination or pledge")
	}
	t.Log("crossing", gs.dockTown.GetName(), gs.markedPort().GetName(), len(gs.portRoute(id, false)))
	gs.takeCommission()
	gs.bountyAction()
	if gs.commission != "" || gs.bounty.Ship != "" {
		t.Fatal("took sides on a protected voyage")
	}
	press(gs, "Escape", "Escape")
	gs = reloaded(t, gs)
	press(gs, "Enter", "F")
	touch(t, gs, sailRoll)
	if ViewType != world.ViewTypeMainMap || gs.course.PortID != id || gs.dockTown != nil {
		t.Fatal("no departure", gs.activeNotice())
	}
	if gs.paused {
		press(gs, "Space")
	}
	sailToMarkedBuyer(t, gs)
	t.Log("arrival", gs.clock.Date().Full(), gs.stores.Food)
	press(gs, "Enter")
	if gs.dockFocus != dockPageFlags || !strings.Contains(gs.portOffice().story, "prisoner") {
		t.Fatal("families missing on arrival")
	}
	checkWaterfront(t, gs)
	press(gs, "F", "1", "2", "D")
	if gs.diplomacy.Channel.Envoy {
		t.Fatal("stray key delivered the list")
	}
	checkAudienceFit(t, gs)
	touch(t, gs, deliverRoll)
	gs.handOverRoll()
	checkAudienceFit(t, gs)
	if !gs.canMediate() || gs.markedPort() != nil || gs.standing("English").Score != 30 || gs.standing("French").Score != 20 {
		t.Fatal("bad receipt", gs.relations, gs.diplomacy)
	}
	press(gs, "Escape", "Escape")
	gs = reloaded(t, gs)
	press(gs, "Enter", "F")
	if gs.envoyPort != "" || !gs.canMediate() {
		t.Fatal("delivery did not survive reload")
	}
	cover := func(want bool) {
		t.Helper()
		for _, p := range []string{start, id} {
			if gs.portProtects(gs.towns.GetByID(p), gs.player.GetID()) != want {
				t.Fatal("unexpected protection at", p, gs.diplomacy)
			}
		}
	}
	cover(false)
	touch(t, gs, mediateReply)
	checkAudienceFit(t, gs)
	press(gs, "Escape", "Escape")
	gs = reloaded(t, gs)
	cover(true)
	saved := gs.snapshot()
	gs.breakPledge("French")
	cover(false)
	var err error
	gs, err = saved.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	advanceTreaties(gs, firstTalks-1)
	if !gs.WarState("English").AtWar {
		t.Fatal("early truce")
	}
	advanceTreaties(gs, firstTalks)
	if !gs.diplomacy.Channel.Truce || gs.diplomacy.Channel.Envoy {
		t.Fatal("did not settle at talks")
	}
	cover(true)
	advanceTreaties(gs, gs.diplomacy.Channel.Next)
	cover(false)
}

func TestEnvoyLapses(t *testing.T) {
	for _, action := range []string{"break", "late", "return"} {
		t.Run(action, func(t *testing.T) {
			gs := envoyVoyage(t)
			press(gs, "Enter", "F")
			touch(t, gs, carryRoll)
			switch action {
			case "break":
				press(gs, "Escape", "Escape", "H")
				if !strings.Contains(gs.demandRow(gs.hailedTrader()).detail, "prisoner list") {
					t.Fatal("no warning")
				}
				press(gs, "D", "Enter")
				if gs.diplomacy.Channel.Broken || !gs.canDemand() {
					t.Fatal("an unfocused hail order broke the pledge")
				}
				press(gs, "Down", "Enter", "Escape")
				if !gs.diplomacy.Channel.Broken {
					t.Fatal("demand went unpunished")
				}
			case "late":
				press(gs, "Escape", "Escape")
				advanceTreaties(gs, firstTalks)
				if gs.diplomacy.Channel.Truce {
					t.Fatal("late list secured peace")
				}
			case "return":
				touch(t, gs, returnRoll)
				touch(t, gs, signReply)
				if gs.commission != "English" {
					t.Fatal("could not take sides")
				}
				press(gs, "Escape", "Escape")
			}
			gs = reloaded(t, gs)
			if f := gs.diplomacy.Channel; f.Roll != "" || f.Envoy || gs.markedPort() != nil || gs.pledged("English") {
				t.Fatal("list still active", f)
			}
		})
	}
}

func TestEnvoySave(t *testing.T) {
	gs := envoyVoyage(t)
	save := gs.snapshot()
	for _, f := range []front{
		{Next: firstTalks, Roll: "missing"},
		{Next: firstTalks, Roll: gs.adjacentDockTown().GetID(), Envoy: true},
		{Next: firstTalks, Roll: gs.adjacentDockTown().GetID(), Mediated: true},
		{Next: season + mobilisation, Truce: true, Envoy: true},
	} {
		save.Diplomacy.Channel = f
		if _, err := save.restore(gs.logger); err == nil {
			t.Fatal("invalid list accepted", f)
		}
	}
	gs.clock = economy.ClockAt(season * economy.TicksPerMonth)
	press(gs, "Enter", "F")
	if gs.envoyPort != "" {
		t.Fatal("new voyage offered after normal mediation opened")
	}
}

func TestEnvoyPatrol(t *testing.T) {
	gs := navyCrossing(t)
	gs.diplomacy.Channel = front{Next: firstTalks, Envoy: true}
	gs.changeStanding("Spanish", -60)
	gs.changeStanding("English", 20)
	gs.changeStanding("French", 20)
	gs = reloaded(t, gs)
	gs.navyTick()
	if gs.navy != nil || !gs.pirateClosing() {
		t.Fatal("delivery alone sent a patrol")
	}
	gs.diplomacy.Channel.Mediated = true
	gs = reloaded(t, gs)
	gs.navyTick()
	if gs.navy == nil || gs.navy.Escort != gs.player.GetID() || gs.pirate.Target != "" || !gs.WarState("English").AtWar {
		t.Fatal("the English patrol did not drive Crane off during war")
	}
}

func TestEnvoyKeepsMail(t *testing.T) {
	gs := envoyVoyage(t)
	press(gs, "Enter", "J", "F")
	mail := gs.job
	if !mail.accepted {
		t.Fatal("no paid letter")
	}
	touch(t, gs, carryRoll)
	press(gs, "Escape", "Escape")
	gs = reloaded(t, gs)
	press(gs, "Enter", "F")
	touch(t, gs, returnRoll)
	if gs.markedLead != mail.mark() || gs.job != mail {
		t.Fatal("mission lost the captain’s mail", gs.job, mail)
	}
}

func TestEnvoyOtherFront(t *testing.T) {
	gs := envoyVoyage(t)
	advanceTreaties(gs, season+mobilisation)
	berthAtFlag(t, gs, "Dutch")
	gs.changeStanding("Dutch", 10)
	press(gs, "Enter", "F")
	checkAudienceFit(t, gs)
	touch(t, gs, carryRoll)
	if gs.markedPort().GetFlag() != "Spanish" || !gs.pledged("Spanish") || gs.pledged("French") {
		t.Fatal("wrong front")
	}
	gs.breakPledge("French")
	press(gs, "Escape", "Escape")
	gs = reloaded(t, gs)
	layAlongside(gs, gs.markedPort())
	press(gs, "Enter", "F")
	checkAudienceFit(t, gs)
	touch(t, gs, deliverRoll)
	checkAudienceFit(t, gs)
	if !strings.Contains(gs.audienceSpeech().words, "bells") {
		t.Fatal("the pilot never got word home")
	}
	if gs.canMediate() || gs.standing("Spanish").Score != 10 || gs.standing("Dutch").Score != 20 {
		t.Fatal("bypassed trust requirement")
	}
	gs.changeStanding("Spanish", 10)
	if !gs.canMediate() {
		t.Fatal("did not recognize new trust")
	}
	gs.mediate()
	if !gs.envoyCover("Dutch") || gs.envoyCover("French") {
		t.Fatal("protected the wrong ships")
	}
}

func TestEnvoyManualCourse(t *testing.T) {
	gs := envoyVoyage(t)
	gs.company.Officers[0].XP = 0
	press(gs, "Enter", "F")
	touch(t, gs, carryRoll)
	checkAudienceFit(t, gs)
	if !strings.Contains(gs.audienceSpeech().advice, "chart") {
		t.Fatal("no steering advice")
	}
	port := gs.markedPort()
	gs.markedLead = gs.job.mark()
	gs.refreshActionBar()
	touch(t, gs, markRoll)
	if gs.markedPort() != port {
		t.Fatal("did not restore the mark")
	}
	press(gs, "Escape", "Escape")
	gs = reloaded(t, gs)
	advanceTreaties(gs, season)
	press(gs, "Enter", "F")
	if gs.canMediate() {
		t.Fatal("the list is still at sea")
	}
	touch(t, gs, returnRoll)
	if gs.canCarryRoll() {
		t.Fatal("reissued the list after the season")
	}
}
