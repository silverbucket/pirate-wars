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
	if !strings.Contains(s.words, "Ada Reed") || !strings.Contains(s.words, "gunpowder") || !strings.Contains(gs.englishTalks(), "truce tomorrow") {
		t.Fatal("Missing the ship, cargo or purpose of the meeting", s, gs.englishTalks())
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
	if gs.commission != "English" || gs.bounty.Captain != "Ada Reed" || !strings.Contains(s.advice, "Hail") || !strings.Contains(s.advice, "ammunition") || gs.buttons[0].label != interceptReply {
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
	if meeting := gs.englishTalks(); meeting != "" {
		if w := gfx.TextWidthFace(meeting, gfx.FaceHeading()) + gfx.TextWidthFace(s.title, menuHeading) + 65; w > 699 {
			t.Errorf("meeting overlaps title (%d pixels): %s / %s", w, s.title, meeting)
		}
	}
	limit := gs.buttons[0].rect.Min.Y
	if gs.peaceLetterVisit() {
		limit = audienceOrigin().Y + 278
	} else if gs.watchVisit() {
		limit = audienceOrigin().Y + 272
	} else if gs.hunterVisit() {
		limit = audienceOrigin().Y + 290
	} else if gs.sailmakersVisit() || gs.audience&giftShown != 0 {
		limit = audienceOrigin().Y + 278
	} else if gs.treatyVisit() && gs.audience&showHarbours == 0 {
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

func TestAudienceExplainsEnglishBounty(t *testing.T) {
	gs := englishOffice(t)
	press(gs, "Enter", "F")
	opening := gs.audienceSpeech()
	if !strings.Contains(opening.advice, "written permission") || !strings.Contains(opening.advice, "hand over cargo") || strings.Contains(opening.words, gs.reliefQuay()) {
		t.Fatal("explain the letter without sending Reed to the relief port", opening)
	}
	touch(t, gs, bountyReply)
	unsigned := gs.audienceSpeech()
	if gs.licensed("French") || !strings.Contains(unsigned.advice, "risks infamy") {
		t.Fatal("bounty implied permission", unsigned)
	}
	touch(t, gs, signReply)
	press(gs, "Escape", "Escape")
	reloadBlockade(t, gs)
	press(gs, "Enter", "F")
	signed := gs.audienceSpeech()
	checkAudienceFit(t, gs)
	if !strings.Contains(gs.englishTalks(), "truce tomorrow") || !strings.Contains(signed.words, "Ada Reed") || !strings.Contains(signed.words, "search") || !strings.Contains(signed.advice, "take ammunition") || !strings.Contains(signed.advice, "dock here") {
		t.Fatal("return visit lost the motive or next action", signed)
	}
	touch(t, gs, interceptReply)
	row := gs.demandRow(gs.hailedTrader())
	if !strings.Contains(row.subtext, "3 crates of ammunition") || !strings.Contains(row.subtext, "uses your letter") {
		t.Fatal("wrong cargo or cost", row.subtext)
	}
}

func TestAudienceEnglishClothBounty(t *testing.T) {
	gs := englishOffice(t)
	stageTrader(t, gs, 6).AppointCaptain("Rose Vale")
	gs.diplomacy.Channel.Next = 18
	press(gs, "Enter", "F")
	touch(t, gs, signReply)
	touch(t, gs, bountyReply)
	checkAudienceFit(t, gs)
	s := gs.audienceSpeech()
	if !strings.Contains(gs.englishTalks(), "September 1691") || !strings.Contains(s.words, "Rose Vale") || strings.Contains(s.words, "gunpowder") || strings.Contains(s.advice, "ammunition") {
		t.Fatal("wrong meeting or invented powder", gs.englishTalks(), s)
	}
}

func TestAudienceHailWithoutSailingOrders(t *testing.T) {
	gs := powderCrossing(t)
	press(gs, "Enter", "F")
	touch(t, gs, bountyReply)
	touch(t, gs, signReply)
	if _, ok := gs.bountyOrders(); ok {
		t.Fatal("ordinary posting revealed the route")
	}
	touch(t, gs, interceptReply)
	if gs.dockTown != nil || gs.hailData.NpcID != gs.bounty.Ship || !gs.licensed("French") {
		t.Fatal("hail should open without spending the letter")
	}
}

func TestPeaceLetterChoice(t *testing.T) {
	gs := powderCrossing(t)
	gs.changeStanding("Spanish", 24)
	gs.diplomacy.Channel.Proof = true
	press(gs, "Enter", "F")
	touch(t, gs, signReply)
	press(gs, "Escape", "Escape")
	gs.paused = false
	gs.processTick()
	reloadBlockade(t, gs)
	press(gs, "Enter", "F")
	checkAudienceFit(t, gs)
	serial, french := gs.papers.Serial, gs.standing("French").Score
	if !strings.Contains(gs.buttons[1].hint, "Sable Cove") || gs.licensed("French") {
		t.Fatal("missing offer during the truce", gs.buttons[1].hint)
	}
	press(gs, "Tab", "Enter", "L", "Escape")
	checkAudienceFit(t, gs)
	if gs.commission != "English" || gs.audience != keptLetter || gs.papers.Serial != serial {
		t.Fatal("first reply should keep the original letter")
	}
	press(gs, "Escape", "F")
	gs.pinPort(gs.dockTown)
	give := touch(t, gs, returnReply)
	checkAudienceFit(t, gs)
	if gs.commission != "" || gs.standing("French").Score != french || !gs.truceCover("English") || gs.buttons[0].rect.Overlaps(give.rect) || gs.markedPort() != gs.dockTown {
		t.Fatal("return should preserve standing, cover and chart, even on a double click")
	}
	touch(t, gs, markOffice)
	press(gs, "Escape", "Escape")
	reloadBlockade(t, gs)
	next := gs.markedPort()
	if next == nil || next.GetName() != "Sable Cove" || gs.commission != "" || gs.course.Active {
		t.Fatal("only the chart mark should carry over", gs.markedLead, gs.commission)
	}
	layAlongside(gs, next)
	press(gs, "Enter", "F")
	touch(t, gs, signReply)
	if gs.commission != "Spanish" || gs.papers.Serial != serial+1 || !gs.licensed("Dutch") {
		t.Fatal("could not sign at the recommended office")
	}
}
