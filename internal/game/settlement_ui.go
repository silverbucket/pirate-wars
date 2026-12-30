package game

import (
	"fmt"
	"slices"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/town"
)

const ordinaryBusiness = 2

func storesOf(g economy.Good, n int) string {
	unit := tradeUnit(g)
	if n != 1 {
		unit += "s"
	}
	return fmt.Sprintf("%d %s of %s", n, unit, g)
}

func (gs *GameState) nextCount() string {
	deadline := gs.navy.Line.Deadline
	if gs.clock.CurrentTick() < deadline-reliefWatch {
		deadline -= reliefWatch
	}
	return dueDate(deadline)
}

func (gs *GameState) restorationTalks(p *town.Town) bool {
	return p.GetFlag() != p.FoundingFlag() && gs.latestAccord(p.GetID()).Port != "" &&
		!gs.protectedQuay(p.GetID()) && !gs.WarState(p.GetFlag()).AtWar
}

func (gs *GameState) localTerms() bool {
	return gs.audience == 0 && (gs.termsAt(gs.dockTown) || gs.restorationTalks(gs.dockTown))
}

func (gs *GameState) quayTerms(s *townStop) bool {
	p := gs.dockTown
	id := p.GetID()
	a := gs.latestAccord(id)
	switch {
	case gs.termsAt(p):
		l := gs.navy.Line
		s.title = "A brig off the point"
		s.story = fmt.Sprintf("The %s demand the port. Keep %s here by %s or negotiate with the collector.", gs.navy.flag, storesOf(l.Good, reliefLot), dueDate(l.Deadline))
		s.detail = fmt.Sprintf("The market has %d. We have %d aboard. The next count is on %s.", p.Market().Stock(l.Good), gs.hold.Cargo.Amount(l.Good), gs.nextCount())
	case gs.jointCustoms(id):
		s.title = "Two seals on every crate"
		s.story = "Our flag still flies. Both crews inspect cargo on the quay. No one will buy smuggled goods here."
		s.detail = "The channel stays open until " + careerDate(a.until()).Full() + "."
	case gs.restorationTalks(p):
		s.title = "Passage for the garrison"
		s.story = "The " + p.GetFlag() + " garrison will go home if we pay for passage. The " + p.FoundingFlag() + " will take the keys."
		s.detail = "Hear the terms before the truce ends."
	case p.GetFlag() != p.FoundingFlag() && a.Port != "":
		s.title = "A new governor"
		s.story = "The " + p.GetFlag() + " now control entry, patrols and commissions. Our old letters still carry their original seals."
		s.detail = "The " + p.FoundingFlag() + " can reclaim the port in war or negotiate at peace."
		if gs.protectedQuay(id) {
			s.detail = "The " + p.FoundingFlag() + " can press their claim after " + careerDate(a.until()).Full() + "."
		}
	case a.Port != "" && gs.protectedQuay(id):
		s.title = "The old colours fly again"
		s.story = "The " + p.GetFlag() + " have the keys again. Their officers decide who enters and who gets a commission."
		s.detail = "No new blockade can begin before " + careerDate(a.until()).Full() + "."
	default:
		return false
	}
	return true
}

func (gs *GameState) settlementSpeech() audienceSpeech {
	p := gs.dockTown
	if gs.restorationTalks(p) {
		return audienceSpeech{"The keys to the fort", "My men have waited two years to see their families. Pay their passage and I’ll hand the keys back to the " + p.FoundingFlag() + " today.",
			fmt.Sprintf("Your %s standing is %+d. It will decide entry and protection. The port gets two years free of blockades.", p.FoundingFlag(), gs.standing(p.FoundingFlag()).Score), shipIcon}
	}
	l := gs.navy.Line
	return audienceSpeech{"Hold the quay", fmt.Sprintf("The %s brig wants our keys. We need %s by %s or I must hand them over.", gs.navy.flag, storesOf(l.Good, reliefLot), dueDate(l.Deadline)),
		fmt.Sprintf("Keep the goods here for the count on %s or draw the brig away. If the port falls, your %s standing of %+d will apply.", gs.nextCount(), gs.navy.flag, gs.standing(gs.navy.flag).Score), anchorIcon}
}

func (gs *GameState) termsRefusal(kind string) string {
	p := gs.dockTown
	if !gs.freeToNegotiate(gs.diplomacy.front(p.GetFlag())) {
		return "Return your letter and settle any open bounty on this front first."
	}
	if kind == restitution {
		if gs.standing(p.FoundingFlag()).Score < 20 {
			return "You need +20 standing with the " + p.FoundingFlag() + " to speak for them."
		}
		if gs.navy != nil && (gs.navy.Station == p.GetID() || gs.navy.Line.Port == p.GetID()) {
			return "Wait for the patrol to return to its berth."
		}
		if gs.papersAtRisk(p.GetID()) || !gs.transferable(p, gs.clock.CurrentTick(), false) {
			return "The governor needs another open refuge and no outstanding orders here."
		}
		return gs.purchaseReason(passageMoney)
	}
	if gs.portScore(p) < envoyTrust || gs.standing(gs.navy.flag).Score <= hostileScore {
		return "You need +10 standing here and permission to enter the other side’s ports."
	}
	if p.Market().Stock(gs.navy.Line.Good) >= reliefLot {
		return "The stores are full enough. Keep them here until the count."
	}
	return gs.purchaseReason(inspectionBond)
}

func (gs *GameState) signTerms(kind string) {
	if !gs.atTownPage(dockPageFlags) || !gs.localTerms() {
		return
	}
	p := gs.dockTown
	if kind == restitution && gs.restorationTalks(p) && gs.termsRefusal(kind) == "" {
		gs.settleQuay(p, kind, passageMoney)
	} else if kind == inspections && gs.termsAt(p) && gs.termsRefusal(kind) == "" {
		gs.withdrawLine()
		gs.settleQuay(p, kind, inspectionBond)
	}
}

func (gs *GameState) settlementReplies() []button {
	p := gs.dockTown
	var replies []button
	if gs.termsAt(p) {
		g := gs.navy.Line.Good
		missing := max(0, reliefLot-p.Market().Stock(g))
		replies = append(replies, button{label: "Market", displayLabel: "Take me to the market.", icon: cargoIcon(g), enabled: true,
			hint: fmt.Sprintf("We have %s aboard. The fort needs %d more.", storesOf(g, gs.hold.Cargo.Amount(g)), missing),
			action: func() {
				gs.openDockPage(dockPageMerchant)
				gs.chooseGoods(slices.Index(economy.AllGoods[:], g))
				gs.merchantQty = max(1, min(missing, gs.hold.Cargo.Amount(g)))
			}})
	}
	kind := inspections
	label := fmt.Sprintf("Pay %dg for joint inspections.", inspectionBond)
	hint := "The brig leaves. For one year customs checks stolen goods and the tavern buyer stays away."
	if gs.restorationTalks(p) {
		kind = restitution
		label = fmt.Sprintf("Pay %dg to restore the %s flag.", passageMoney, p.FoundingFlag())
		hint = "The garrison leaves today. Your letters and cargo stay with you."
	}
	why := gs.termsRefusal(kind)
	if why != "" {
		hint = why
	}
	replies = append(replies, button{label: kind, displayLabel: label, icon: coinIcon, hint: hint, enabled: why == "", disabledReason: why, action: func() { gs.signTerms(kind) }},
		button{label: "Other business", displayLabel: "Let’s discuss other business.", hint: "Leave the terms unsigned and hear the governor’s usual offers.", icon: scrollIcon, enabled: true, action: func() { gs.audience = ordinaryBusiness }})
	return replies
}
