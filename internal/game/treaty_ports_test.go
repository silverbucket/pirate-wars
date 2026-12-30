package game

import (
	"os"
	"slices"
	"strings"
	"testing"
)

func TestTreatyPortJointTrial(t *testing.T) {
	g := witnessOffice(t)
	touch(t, g, endorseSearch)
	touch(t, g, fileStatement)
	press(g, "Escape", "Escape")
	waitForWitnessTalks(t, g)
	if path := os.Getenv("PATROL_SAVE"); path != "" {
		if err := g.saveVoyage(path); err != nil {
			t.Fatal(err)
		}
	}
	reloadBlockade(t, g)
	press(g, "Enter", "F")
	checkPatrolReplies(t, g)
	before, mark := g.diplomacy, g.markedLead
	s := g.audienceSpeech()
	if !strings.Contains(s.words, "done your part") || !strings.Contains(s.advice, "Spanish and Dutch") ||
		strings.Contains(s.advice, "tiles") || g.buttons[0].label != "Back to town (Esc)" || g.buttons[0].style != btnPrimary {
		t.Fatal("the first visit should announce the reward and let the captain leave", s)
	}
	press(g, "Tab", "Enter")
	if g.dockPage != dockPageMenu || before != g.diplomacy || mark != g.markedLead {
		t.Fatal("returning to town should keep the treaty and chart intact")
	}
	press(g, "F")
	touch(t, g, askWatch)
	press(g, "L", "Escape")
	checkPatrolReplies(t, g, "Spanish", "Dutch")
	if g.markedLead != mark || before != g.diplomacy || g.course.Active {
		t.Fatal("asking for directions should not give an order")
	}
	touch(t, g, markWatch+"Spanish")
	if p := g.markedPort(); p == nil || p.GetName() != "Gull Point" || !strings.Contains(g.audienceSpeech().advice, p.GetName()) {
		t.Fatal("expected to see which mark would be replaced", g.markedLead)
	}
	touch(t, g, markWatch+"Dutch")
	if p := g.markedPort(); p == nil || p.GetName() != "Saint Orla" || before != g.diplomacy {
		t.Fatal("both navies should still protect the captain", g.markedLead, g.diplomacy)
	}
}

func checkPatrolReplies(t *testing.T, g *GameState, flags ...string) {
	t.Helper()
	checkAudienceFit(t, g)
	var got []string
	for _, b := range g.buttons {
		if flag := patrolFlag(b); flag != "" {
			got = append(got, flag)
			if _, _, bound := splitButtonLabel(b.label); bound {
				t.Fatal("dialogue shortcut", b)
			}
		}
	}
	if !slices.Equal(got, flags) {
		t.Fatalf("got patrols %v, want %v", got, flags)
	}
}

func TestTreatyPortMark(t *testing.T) {
	g := witnessOffice(t)
	touch(t, g, endorseSearch)
	press(g, "Escape", "Escape")
	waitForWitnessTalks(t, g)
	press(g, "Enter", "F")
	checkPatrolReplies(t, g)
	touch(t, g, askWatch)
	checkPatrolReplies(t, g, "Dutch")
	if g.markedPort() != g.dockTown || !strings.Contains(g.audienceSpeech().advice, "Port Indigo") {
		t.Fatal("lost the old mark or failed to warn", g.markedLead, g.buttons[0])
	}
	touch(t, g, markWatch+"Dutch")
	checkPatrolReplies(t, g, "Dutch")
	p := g.markedPort()
	if p == nil || p.GetName() != "Saint Orla" || g.buttons[0].enabled || g.course.Active || !strings.Contains(g.buttons[0].hint, "gold ring") {
		t.Fatal("expected a confirmed chart mark and no sailing order", g.markedLead, g.buttons[0])
	}
	press(g, "Escape", "Escape")
	mark := g.markedLead
	reloadBlockade(t, g)
	press(g, "Enter", "F")
	checkPatrolReplies(t, g)
	touch(t, g, askWatch)
	checkPatrolReplies(t, g, "Dutch")
	if g.markedLead != mark || g.buttons[0].enabled {
		t.Fatal("lost the chart mark after reload", g.markedLead)
	}
}

func TestTreatyPortChoices(t *testing.T) {
	g := powderCrossing(t)
	press(g, "Enter", "F")
	touch(t, g, mediateReply)
	checkPatrolReplies(t, g)
	press(g, "Escape", "Escape")
	g.paused = false
	g.processTick()
	press(g, "Enter", "F")
	checkPatrolReplies(t, g)
	press(g, "Tab", "Tab", "Tab", "Enter")
	checkPatrolReplies(t, g, "English", "French")
	press(g, "Tab", "Enter")
	if p := g.markedPort(); p == nil || p.GetFlag() != "English" {
		t.Fatal("first reply should mark English protection", g.markedLead)
	}
	touch(t, g, markWatch+"French")
	p := g.markedPort()
	if p == nil || p.GetFlag() != "French" {
		t.Fatal("failed to change the mark", g.markedLead)
	}
	slices.Reverse(g.buyers)
	if g.nearestWatch("French") != p {
		t.Fatal("a change in freight ranking changed the closest harbour")
	}
	g.offices.Posts = map[string]stamp{p.GetID(): {Score: hostileScore}}
	if next := g.nearestWatch("French"); next == p {
		t.Fatal("the collector recommended a hostile port")
	}
	g.mail.Reports = []demandReport{{Guard: "French", Tick: g.clock.CurrentTick()}}
	press(g, "Escape", "F")
	touch(t, g, askWatch)
	checkPatrolReplies(t, g, "English")
	if strings.Contains(g.audienceSpeech().words, "French") || g.markedPort() != p {
		t.Fatal("lost the old mark or promised protection after an attack")
	}
	g.mail.Reports = append(g.mail.Reports, demandReport{Guard: "English", Tick: g.clock.CurrentTick()})
	press(g, "Escape", "F")
	checkPatrolReplies(t, g)
	if !strings.Contains(g.audienceSpeech().advice, "None") {
		t.Fatal("collector promised an unavailable patrol", g.audienceSpeech())
	}
}
