package main

import (
	"strings"
	"testing"
)

func TestHarbourProtector(t *testing.T) {
	gs := postCrossing(t)
	gs.changeStanding("English", 59)
	for range 3 {
		gs.honour("English")
	}
	gs.changeStanding("Dutch", 60)
	for range 2 {
		gs.honour("Dutch")
	}
	if gs.patentLabel("English") != "" || gs.patentLabel("Dutch") != "" {
		t.Fatal("a patent needs three deeds and +60 with the same flag")
	}
	gs.changeStanding("English", 1)
	gs.honour("Dutch")
	if gs.patentLabel("English") != "Harbour Protector" || gs.patentLabel("Dutch") != "Harbour Protector" {
		t.Fatal("award missing when standing or service qualified last")
	}
	gs.changeStanding("English", -1)
	next, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(next.patentLabel("English"), "suspended") || next.patentLabel("Dutch") != "Harbour Protector" {
		t.Fatal("only the English privilege should lapse on reload")
	}
	before := len(next.history)
	next.clock.Tick()
	next.changeStanding("English", 1)
	next.honour("English")
	if next.patentLabel("English") != "Harbour Protector" || len(next.history) != before || next.patents[factionIndex("English")].Granted != 1 {
		t.Fatal("restoration should resume the original patent")
	}
	next.ending = retiredCareer
	for _, row := range next.careerScreen().rows {
		if row.text == "English · Harbour Protector · 1 March 1690" {
			return
		}
	}
	t.Fatal("missing dated patent on retirement")
}

func TestInvalidPatent(t *testing.T) {
	gs := postCrossing(t)
	gs.changeStanding("French", 60)
	for _, p := range []patent{{Service: -1}, {Service: 4}, {Service: 2, Granted: 1}, {Service: 3}, {Service: 3, Granted: 2}} {
		gs.patents[factionIndex("French")] = p
		if _, err := gs.snapshot().restore(gs.logger); err == nil {
			t.Fatalf("restored invalid patent %+v", p)
		}
	}
}

func TestProtectorCountsRedeemedProofOnce(t *testing.T) {
	gs := postCrossing(t)
	port := gs.adjacentDockTown()
	flag := port.GetFlag()
	gs.changeStanding(flag, 50)
	gs.papers.Receipts = []prizeReceipt{
		{Issuer: flag, Serial: 1, Taken: true},
		{Issuer: flag, Serial: 2},
		{Issuer: "French", Serial: 3, Taken: true},
	}
	gs.enterDock(port)
	gs.closeDock()
	gs.enterDock(port)
	if gs.patents[factionIndex(flag)].Service != 1 || gs.patents[factionIndex("French")].Service != 0 {
		t.Fatal("a pending, foreign or previously redeemed receipt counted as service")
	}
}
