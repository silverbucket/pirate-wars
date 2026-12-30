package game

import (
	"strings"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
)

func TestAudienceReplies(t *testing.T) {
	gs := powderCrossing(t)
	press(gs, "Enter", "F")
	s := gs.audienceSpeech()
	if !strings.Contains(s.words, "Ada Reed") || !strings.Contains(s.words, gs.reliefPort().GetName()) || gs.audienceDate() != "Peace talks tomorrow" {
		t.Fatal("Missing the ship, relief port or deadline", s, gs.audienceDate())
	}
	checkAudienceFit(t, gs)
	touch(t, gs, "Port ledger")
	if gs.audience != audienceLedger || len(gs.buttons) != 1 {
		t.Fatal("ledger exposes unrelated buttons")
	}
	press(gs, "Escape")
	touch(t, gs, "Leave without signing")
	if gs.dockPage != dockPageMenu || gs.pledged("English") || gs.commission != "" {
		t.Fatal("reading the ledger committed the captain")
	}
	press(gs, "F")
	touch(t, gs, "Accept")
	touch(t, gs, "Take bounty")
	s = gs.audienceSpeech()
	if gs.commission != "English" || gs.bounty.Captain != "Ada Reed" || !strings.Contains(s.advice, "press H to hail") || !strings.Contains(s.advice, "proof") {
		t.Fatal("missing instructions after signing", s)
	}
	checkAudienceFit(t, gs)
	touch(t, gs, "Abandon")
	touch(t, gs, "Return")
	if gs.commission != "" || gs.bounty.Ship != "" {
		t.Fatal("could not return the commission or abandon the bounty")
	}
}

func TestAudienceSafePassage(t *testing.T) {
	gs := powderCrossing(t)
	press(gs, "Enter", "F")
	touch(t, gs, "Mediate")
	gs.paused = false
	if strings.Contains(gs.audienceSpeech().advice, "Space") {
		t.Fatal("the clock is running already")
	}
	gs.paused = true
	s := gs.audienceSpeech()
	if !gs.pledged("English") || len(gs.buttons) != 2 || !strings.Contains(s.words, "both navies") || !strings.Contains(s.advice, "Space") {
		t.Fatal("bad pledge response", s)
	}
	press(gs, "L")
	touch(t, gs, "Return")
	if gs.audience != 0 || gs.dockPage != dockPageFlags {
		t.Fatal("ledger should return to conversation")
	}
}

func TestAudienceRelief(t *testing.T) {
	gs := powderCrossing(t)
	layAlongside(gs, gs.reliefPort())
	gs.hold.Cargo.Add(economy.GoodCloth, reliefCloth)
	press(gs, "Enter", "F")
	checkAudienceFit(t, gs)
	press(gs, "D")
	if gs.diplomacy.Channel.Relief {
		t.Fatal("a key handed over the cargo")
	}
	touch(t, gs, "Give cloth")
	if !gs.diplomacy.Channel.Relief || !strings.Contains(gs.audienceSpeech().words, "French relief ships") {
		t.Fatal("no reply to the cloth shipment")
	}
	checkAudienceFit(t, gs)
}

func checkAudienceFit(t *testing.T, gs *GameState) {
	t.Helper()
	s := gs.audienceSpeech()
	end := audienceOrigin().Y + 129 + 26*len(wrapTextPixels("“"+s.words+"”", 707, gfx.FaceStory())) + 12 + 23*len(wrapTextPixels(s.advice, 707, gfx.FaceTitle()))
	limit := gs.buttons[0].rect.Min.Y
	if gs.treatyVisit() && gs.audience&showHarbours == 0 {
		end = audienceOrigin().Y + 129 + 26*len(wrapTextPixels("“"+s.words+"”", 707, gfx.FaceStory()))
		limit = audienceOrigin().Y + 242
		if len(wrapTextPixels(s.advice, 379, gfx.FaceStory())) > 6 {
			t.Fatal("reward text overflows the harbour", s.advice)
		}
	} else if patrolFlag(gs.buttons[0]) != "" {
		limit -= 47
	}
	if end > limit {
		t.Fatalf("instructions reach %d, next section starts at %d", end, limit)
	}
	for i, b := range gs.buttons {
		for _, other := range gs.buttons[:i] {
			if b.rect.Overlaps(other.rect) {
				t.Fatal("overlapping replies", b.label, other.label)
			}
		}
		if b.rect.Overlaps(actionBarRect) {
			t.Fatal("unreachable reply", b.label)
		}
		if b.displayLabel == "" {
			continue
		}
		if w := b.rect.Dx() - 101; gfx.TextWidthFace(b.displayLabel, menuLabel) > w || len(wrapTextPixels(b.hint, w, gfx.FaceBody())) > 2 {
			t.Fatal("reply too long", b.displayLabel, b.hint)
		}
	}
}

func TestAudienceRequiresDeliberateReply(t *testing.T) {
	gs := powderCrossing(t)
	press(gs, "Enter", "F", "P", "C", "B")
	if gs.pledged("English") || gs.commission != "" || gs.bounty.Ship != "" || gs.activeNotice() != "" {
		t.Fatal("a stray key answered the official or invoked another room")
	}
	for _, b := range gs.buttons {
		if _, _, bound := splitButtonLabel(b.label); bound && b.displayLabel != "" {
			t.Fatal("shortcut on reply", b.label)
		}
	}
	press(gs, "L", "P", "C", "B")
	if gs.audience != audienceLedger || gs.pledged("English") || gs.commission != "" || gs.bounty.Ship != "" {
		t.Fatal("an order was given from the ledger")
	}
	press(gs, "Escape", "Tab", "Tab", "Enter", "R")
	if gs.commission != "English" || gs.pledged("English") {
		t.Fatal("could not select and keep a commission")
	}
	press(gs, "Escape", "M", "Right")
	if gs.dockPage != dockPageMerchant || gs.tradeBatchSize() != 2 {
		t.Fatal("lost town or trade shortcuts")
	}
}
