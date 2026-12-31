package game

import (
	"fmt"
	"slices"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/town"
)

const ordinaryBusiness = 2

func cargoUnits(g economy.Good, n int) string {
	return counted(n, tradeUnit(g))
}

func storesOf(g economy.Good, n int) string {
	return cargoUnits(g, n) + " of " + g.String()
}

func (gs *GameState) nextCount() string {
	return dueDate(gs.navy.Line.countAt(gs.clock.CurrentTick()))
}

func (gs *GameState) countTerms(p *town.Town) string {
	l := gs.navy.Line
	if l.fortNeed() == 0 {
		return "The last boats are gone. The brig leaves on " + gs.nextCount() + "."
	}
	if p.Market().Stock(l.Good) >= l.fortNeed() {
		return "The fort has enough. Leave it here until " + gs.nextCount() + " and the brig will go home."
	}
	when := dueDate(l.Deadline)
	if gs.clock.CurrentTick() < l.Deadline-reliefWatch {
		when = gs.nextCount() + " or " + when
	}
	return fmt.Sprintf("The brig leaves if we count %s on %s.", storesOf(l.Good, l.fortNeed()), when)
}

func (gs *GameState) restorationTalks(p *town.Town) bool {
	return p.GetFlag() != p.FoundingFlag() && gs.latestAccord(p.GetID()).Port != "" &&
		!gs.protectedQuay(p.GetID()) && !gs.WarState(p.GetFlag()).AtWar
}

func (gs *GameState) localTerms() bool {
	return gs.audience == 0 && (gs.termsAt(gs.dockTown) || gs.restorationTalks(gs.dockTown))
}

// A standing agreement must not displace live orders on a return visit.
func (gs *GameState) officeOrders() bool {
	p := gs.dockTown
	f := gs.diplomacy.front(p.GetFlag())
	return f.canEndorse() || f.canTestify() || gs.canCarryRoll() || gs.visitingSpanishCourt() || gs.commission == p.GetFlag() || gs.bounty.Port == p.GetID() ||
		f != nil && (f.Roll != "" || f.Mediated || f.Proof || f.Relief || f.Envoy || f.Broken)
}

func (gs *GameState) quayTerms(s *townStop) bool {
	p := gs.dockTown
	id := p.GetID()
	a := gs.latestAccord(id)
	switch {
	case gs.termsAt(p):
		l := gs.navy.Line
		s.title = "A brig off the point"
		s.story = "The " + gs.navy.flag + " demand the port. " + gs.countTerms(p)
		s.detail = fmt.Sprintf("The market has %d. We have %d aboard. Hear the collector’s terms.", p.Market().Stock(l.Good), gs.hold.Cargo.Amount(l.Good))
	case gs.officeOrders() && !gs.restorationTalks(p):
		return false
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
		var since int
		for _, a := range slices.Backward(gs.accords) {
			if a.Port == p.GetID() && a.Kind == surrender {
				since = a.Tick
				break
			}
		}
		return audienceSpeech{"The keys to the fort", "My men have been here since " + careerDate(since).MonthYear() + ". Pay their passage and I’ll hand the keys back to the " + p.FoundingFlag() + " today.",
			fmt.Sprintf("Your %s standing of %+d will determine whether you can dock here. The agreement prevents another blockade for two years.", p.FoundingFlag(), gs.standing(p.FoundingFlag()).Score), shipIcon}
	}
	if gs.navy.Line.fortNeed() == 0 {
		return audienceSpeech{"You saved the town", gs.countTerms(p), "We have no further need of ammunition, Captain.", bellIcon}
	}
	if p.Market().Stock(gs.navy.Line.Good) >= gs.navy.Line.fortNeed() {
		words := "The stores are full, Captain."
		if gs.suppliedFort() {
			words = "Thank you, Captain. Your shipment is ashore."
		}
		return audienceSpeech{"Ready for the count", words + " Leave the supplies here until " + gs.nextCount() + " and the brig will sail home.",
			"You can sail now. Buying the supplies back could leave the fort short.", anchorIcon}
	}
	return audienceSpeech{"Hold the quay", gs.countTerms(p) + " Their captain will also settle for inspectors on our quay.",
		fmt.Sprintf("To stop the count, sail inside the buoys with %s and lure the brig back out. If the fort falls, your %s standing of %+d will determine whether you can dock here.", gs.navy.Line.Good, gs.navy.flag, gs.standing(gs.navy.flag).Score), anchorIcon}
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
	if score := gs.portScore(p); score < envoyTrust {
		return fmt.Sprintf("You need +10 standing here. You have %+d.", score)
	}
	if score := gs.standing(gs.navy.flag).Score; score <= hostileScore {
		return fmt.Sprintf("The %s bar you at %+d. Raise your standing above %d.", gs.navy.flag, score, hostileScore)
	}
	if p.Market().Stock(gs.navy.Line.Good) >= gs.navy.Line.fortNeed() {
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
	if gs.termsAt(p) && p.Market().Stock(gs.navy.Line.Good) < gs.navy.Line.fortNeed() {
		g := gs.navy.Line.Good
		missing := gs.navy.Line.fortNeed() - p.Market().Stock(g)
		replies = append(replies, button{label: "Market", displayLabel: "Take me to the market.", icon: cargoIcon(g), enabled: true,
			hint: fmt.Sprintf("We have %s aboard. The fort is short by %d.", storesOf(g, gs.hold.Cargo.Amount(g)), missing),
			action: func() {
				gs.openDockPage(dockPageMerchant)
				gs.chooseGoods(slices.Index(economy.AllGoods[:], g))
				gs.merchantQty = max(1, min(missing, gs.hold.Cargo.Amount(g)))
			}})
	}
	kind := inspections
	label := fmt.Sprintf("Pay %dg for joint inspections.", inspectionBond)
	hint := "We get a year free of blockades. Customs checks stolen goods and the tavern buyer stays away."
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
