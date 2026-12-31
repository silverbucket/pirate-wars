package game

import (
	"fmt"
	"image"

	"pirate-wars/internal/gfx"
	"pirate-wars/internal/town"

	"github.com/hajimehoshi/ebiten/v2"
)

// The answer lasts for this conversation. Only the actual commission
// and any chart mark belong in the voyage.
const (
	keptLetter     = 64
	returnedLetter = 128
	keepReply      = "Keep letter"
	markOffice     = "Mark Port Office"
)

func (gs *GameState) peaceLetterVisit() bool {
	if gs.audience&(keptLetter|returnedLetter) != 0 {
		return true
	}
	p := gs.dockTown
	return p != nil && gs.commission != "" && gs.commission == p.GetFlag() && !gs.WarState(gs.commission).AtWar &&
		gs.bounty.Ship == "" && !gs.portClosed(p) && !gs.localTerms()
}

func (gs *GameState) peaceLetterSpeech() audienceSpeech {
	flag := gs.dockTown.GetFlag()
	war := gs.WarState(flag)
	switch {
	case gs.audience&returnedLetter != 0:
		words := "I’ve crossed your name off the list, Captain."
		if p := gs.nearestOffice(gs.canIssueLetter); p != nil {
			words += " You’re free to sail for another flag. The " + p.GetFlag() + " at " + p.GetName() + " need captains to stop " + rivalFlag(p.GetFlag()) + " ships."
		}
		return audienceSpeech{"Letter returned", words, "You no longer hold a letter of marque. Returning it didn’t restore the standing you lost with the " + war.Rival + ".", scrollIcon}
	case gs.audience&keptLetter != 0:
		words := "Back in your sea chest with it, then. If we go to war again, you won’t have to sail back here for my seal."
		if war.Declaration != 0 {
			words = "Keep it close, Captain. On " + monthStart(war.Declaration).Full() + " that seal will carry my authority again, wherever you are."
		}
		return audienceSpeech{"Letter aboard", words, "Once war resumes, you can demand cargo from one " + war.Rival + " ship without gaining infamy. The letter won’t excuse a battle.", letterIcon}
	}
	words := "I used to pay captains to stop " + war.Rival + " ships. Now we’ve signed a truce and I must let them pass. Will you keep your letter or give it back?"
	if flag == "English" && gs.diplomacy.Channel.Proof && gs.diplomacy.Channel.Exhibit.Port == "" {
		words = "That gunpowder you brought us helped win a truce, Captain. Leave the French ships to our navy now. Will you keep your letter or give it back?"
	}
	if war.Declaration != 0 {
		words = "Our fleet sails against the " + war.Rival + " on " + monthStart(war.Declaration).Full() + ". Until then the truce holds. Will you keep your letter or give it back?"
	}
	return audienceSpeech{"Keep the letter?", words, "You can hold only one letter of marque. Replacing this one later would cost you another 10 points of " + war.Rival + " standing.", letterIcon}
}

func (gs *GameState) peaceLetterButtons() []button {
	o := audienceOrigin()
	footer := gs.audienceFooter("Back to town (Esc)")
	if gs.audience&keptLetter != 0 {
		return footer
	}
	if gs.audience&returnedLetter != 0 {
		p := gs.nearestOffice(gs.canIssueLetter)
		if p == nil || gs.markedPort() == p {
			return footer
		}
		// Keep the chart order clear of the return button, even on a double click.
		hint := p.GetName() + " lies " + tilesAway(gs.player.GetPos(), p.GetPos()) + " of here. You’ll stay in port until you choose to sail."
		if gs.markedPort() != nil || len(gs.course.Points) > 0 {
			hint = "This replaces your chart mark and clears any plotted course. Visit the Port Office when you arrive."
		}
		return append([]button{{label: markOffice, displayLabel: "Mark " + p.GetName() + " on my chart.", hint: hint, icon: anchorIcon, enabled: true, rect: image.Rect(505, 438, 1212, 530).Add(o), action: func() { gs.pinPort(p) }}}, footer...)
	}

	keep := "When war resumes, you can order one " + gs.papers.Enemy + " captain to hand over cargo without gaining infamy. Even a refusal uses the letter."
	give := "You give up this letter for good."
	raid := gs.raidAwaitingTarget()
	if raid {
		keep = "If your sloop is still hunting when war resumes, her captain can use the letter to demand cargo from one " + gs.papers.Enemy + " ship."
		give = "You give up this letter for good and cancel your sloop’s raid."
	}
	if p := gs.nearestOffice(gs.canIssueLetter); p != nil {
		war := gs.WarState(p.GetFlag())
		give += " Signing with the " + p.GetFlag() + " at " + p.GetName() + " costs 10 " + war.Rival + " standing."
		if !raid {
			give += " Peace talks are set for " + monthStart(war.Talks).Full() + "."
		}
	} else {
		give += " No other port can offer you a letter today."
	}
	return append([]button{
		{label: keepReply, displayLabel: "I’ll keep it in my sea chest.", hint: keep, icon: letterIcon, enabled: true, rect: image.Rect(505, 438, 1212, 530).Add(o), action: func() { gs.audience |= keptLetter }},
		{label: returnReply, displayLabel: "Here’s your letter back.", hint: give, icon: scrollIcon, enabled: true, rect: image.Rect(505, 540, 1212, 632).Add(o), action: func() {
			gs.surrenderLetter()
			if gs.commission == "" {
				gs.audience |= returnedLetter
			}
		}},
	}, footer...)
}

func (gs *GameState) letterHarbour() (*town.Town, string, string) {
	flag := gs.dockTown.GetFlag()
	title := fmt.Sprintf("%s letter of marque #%d", flag, gs.papers.Serial)
	detail := "You can’t use this letter during the truce. You can still return it later."
	switch {
	case gs.audience&returnedLetter != 0:
		if p := gs.nearestOffice(gs.canIssueLetter); p != nil {
			name := p.GetName()
			detail = fmt.Sprintf("Your standing at %s is %+d. You need +20 to sign a letter there.", name, gs.portScore(p))
			if gs.markedPort() == p {
				when := monthStart(gs.WarState(p.GetFlag()).Talks).Full()
				detail = "Look for the gold ring around " + name + " on your chart. Ask at the Port Office while the war lasts. The two sides will discuss a truce on " + when + "."
			}
			return p, name, detail
		}
		title = "Your next commission"
		detail = "To earn a new letter, build up +20 standing at a port whose nation is at war."
		if score := gs.portScore(gs.dockTown); score >= 20 {
			detail = fmt.Sprintf("Your standing here is %+d. That’s enough for another letter. ", score)
			if when := gs.WarState(flag).Declaration; when != 0 {
				detail += "Come back to this office when war resumes on " + monthStart(when).Full() + "."
			} else {
				detail += "If war resumes, come back to this office to sign."
			}
		}
		for _, side := range []string{"English", "Spanish"} {
			if gs.pledged(side) {
				detail = "You’ve pledged to help the " + side + " and " + rivalFlag(side) + " make peace. Neither side will issue you a letter while that pledge holds."
			}
		}
	case gs.audience&keptLetter != 0:
		detail = "Your letter is safe in your sea chest. You can still return it at a Port Office. If the " + rivalFlag(flag) + " hear you demanded cargo under this letter, you lose 12 standing with them."
	default:
		if side := gs.helpingNavies(flag, " or "); side != "" {
			detail = "The truce puts it on hold. " + side + " patrols can still fend off pirates."
		}
	}
	return gs.dockTown, title, detail
}

func (gs *GameState) drawPeaceLetter(dst *ebiten.Image) {
	r := image.Rect(505, 278, 1212, 422).Add(audienceOrigin())
	port, title, detail := gs.letterHarbour()
	if gs.audience&(keptLetter|returnedLetter) != 0 && len(gs.buttons) == 2 {
		r.Max.Y += 132
	}
	gs.drawLetterHarbour(dst, r, port, title, detail)
}

func (gs *GameState) drawLetterHarbour(dst *ebiten.Image, r image.Rectangle, port *town.Town, title, detail string) {
	drawOfficeHarbour(dst, r, gs.harbourTile(port))
	strokeRect(dst, r, colorBrass)
	x, y := r.Min.X+20, r.Min.Y+12
	drawOfficeFlag(dst, port.GetFlag(), image.Pt(x, y), 52)
	drawTextFace(dst, title, x+66, y+9, menuLabel, menuGold)
	for i, line := range wrapTextPixels(detail, 400, gfx.FaceStory()) {
		drawTextFace(dst, line, x, y+58+i*26, gfx.FaceStory(), colorText)
	}
	size := min(220, r.Dy()-15)
	drawShip(dst, "quay-flagship.png", float64(r.Max.X-140-size/2), float64(r.Min.Y+(r.Dy()-size)/2), float64(size))
}
