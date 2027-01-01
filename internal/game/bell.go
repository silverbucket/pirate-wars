package game

import (
	"fmt"
	"image"
	"strings"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/people"
	"pirate-wars/internal/town"
)

const bellName = "Governor Bell"

// bellSeat is the English port with the most ships bound for it. Ties go to
// the lower port ID.
func (gs *GameState) bellSeat() *town.Town {
	bound := map[string]int{}
	for _, n := range gs.npcs.GetList() {
		if to, ok := n.DestinationTown(); ok {
			bound[to.GetID()]++
		}
	}
	var seat *town.Town
	ports := gs.towns.GetTowns()
	for i := range ports {
		p := &ports[i]
		if p.GetFlag() != "English" {
			continue
		}
		if seat == nil || bound[p.GetID()] > bound[seat.GetID()] || bound[p.GetID()] == bound[seat.GetID()] && p.GetID() < seat.GetID() {
			seat = p
		}
	}
	return seat
}

// bellPosting is the French ship on the governor's desk. It is either the one
// you signed for here or the next one you could sign for.
func (gs *GameState) bellPosting() *npc.Npc {
	if gs.bounty.Ship != "" {
		return gs.englishBountyShip()
	}
	return gs.bountyOffer()
}

// manifestLine is what the harbour office knows of a ship's cargo.
func manifestLine(n *npc.Npc) string {
	var lots []string
	for g, units := range n.Manifest() {
		if units > 0 {
			lots = append(lots, storesOf(economy.Good(g), units))
		}
	}
	if len(lots) == 0 {
		return "nothing"
	}
	if len(lots) == 1 {
		return lots[0]
	}
	last := len(lots) - 1
	return fmt.Sprintf("%s and %s", strings.Join(lots[:last], ", "), lots[last])
}

const (
	provedRegard  = 15
	droppedRegard = -20
)

func (gs *GameState) bell() *people.Person {
	if gs.company.book == nil { // A test's bare harbour.
		return nil
	}
	return gs.company.book.ByID(people.Bell)
}

// englishPosting says whether the bounty you signed came from Bell's offices.
func (gs *GameState) englishPosting() bool {
	p := gs.towns.GetByID(gs.bounty.Port)
	return gs.bounty.Ship != "" && !gs.bounty.Won && p != nil && p.GetFlag() == "English" && gs.bell() != nil
}

func (gs *GameState) bellMinds() string {
	if !gs.englishPosting() {
		return ""
	}
	return fmt.Sprintf(" It costs you %d regard with %s.", -droppedRegard, bellName)
}

// dropBounty gives up a bounty by your own choice. Bell remembers it.
func (gs *GameState) dropBounty() {
	if gs.englishPosting() {
		m := gs.memory(people.DroppedBounty)
		m.Ship = gs.bounty.Ship
		gs.bell().Hurt(m, droppedRegard)
		gs.record(logEntry{Event: logEvent(fmt.Sprintf("You gave up %s’s bounty on %s · Regard %+d", bellName, gs.postedCaptain(gs.bounty), droppedRegard))})
	}
	gs.bounty = bounty{}
}

// proofAboard is the ship you can answer for at an English office, if any. Look
// before the office files your papers.
func (gs *GameState) proofAboard() (ship, captain string) {
	if gs.dockTown.GetFlag() != "English" {
		return "", ""
	}
	for _, r := range gs.papers.Receipts {
		if r.Taken && r.Issuer == "English" {
			if gs.bounty.Ship == r.Ship {
				return r.Ship, gs.postedCaptain(gs.bounty)
			}
			return r.Ship, gs.shipName(r.Ship)
		}
	}
	if gs.bounty.Won && gs.bounty.Port == gs.dockTown.GetID() {
		return gs.bounty.Ship, gs.postedCaptain(gs.bounty)
	}
	return "", ""
}

// thankProof counts once a visit, however many papers you hand in.
func (gs *GameState) thankProof(ship, captain string) {
	p := gs.bell()
	if ship == "" || p == nil {
		return
	}
	m := gs.memory(people.Proved)
	m.Ship, m.Who, m.Port = ship, captain, gs.dockTown.GetID()
	p.Please(m, provedRegard)
	gs.record(logEntry{Event: logEvent(fmt.Sprintf("%s has your proof · Regard %+d", bellName, provedRegard))})
}

// bellSpeaks says whether the governor comes down to the office himself. He
// has to know you, or you have to know the captain he is after.
func (gs *GameState) bellSpeaks() bool {
	p := gs.bell()
	if p == nil || gs.dockTown.GetID() != p.Home || gs.dockTown.GetFlag() != p.Flag {
		return false
	}
	if gs.receipt.open {
		return true
	}
	n := gs.bellPosting()
	return n != nil && (p.Regard != 0 || gs.stake(n) != "")
}

// freshProof says whether you brought the proof on this visit.
func (gs *GameState) freshProof() bool {
	p := gs.bell()
	return p != nil && p.Kindness.What == people.Proved && p.Kindness.Tick == gs.clock.CurrentTick()+1
}

// bellReceipt is Bell closing the page on your proof, once for each proof.
type bellReceipt struct {
	open bool
	read int // When you handed in the last one Bell read out.
}

// openReceipt lets treaty and siege business go first. Bell waits for your
// next visit to the office.
func (gs *GameState) openReceipt() {
	gs.receipt.open = false
	if !gs.freshProof() || gs.receipt.read == gs.bell().Kindness.Tick || gs.peaceLetterVisit() || gs.treatyVisit() || gs.localTerms() || gs.sailmakersVisit() || gs.watchVisit() {
		return
	}
	gs.receipt = bellReceipt{open: true, read: gs.bell().Kindness.Tick}
}

func (gs *GameState) receiptButtons() []button {
	o := audienceOrigin()
	reply := button{label: "Turn to Pym", icon: scrollIcon, enabled: true, style: btnPrimary, rect: image.Rect(505, 404, 1212, 497).Add(o),
		displayLabel: "Close the page, Governor.", hint: "Sir Horatio Pym has the port’s other business for you.", action: func() { gs.receipt.open = false }}
	return append([]button{reply}, gs.audienceFooter("Back to town (Esc)")...)
}

// bellPresides is false while treaty or siege business keeps the collector
// at the desk.
func (gs *GameState) bellPresides() bool {
	return gs.bellSpeaks() && gs.audienceSpeech() == gs.bellSpeech()
}

func (gs *GameState) bellSpeech() audienceSpeech {
	n, p := gs.bellPosting(), gs.bell()
	s := audienceSpeech{title: fmt.Sprintf("A bounty of %d gold", bountyPay), icon: coinIcon}
	if gs.receipt.open {
		s.title, s.icon = "A receipt", scrollIcon
		s.words = p.Kindness.Who + ". I read every name aloud when I close the page, Captain. Every ship gets a receipt. Even for the dead."
		s.advice = fmt.Sprintf("%s’s regard for you rises by %d to %+d.", bellName, provedRegard, p.Regard)
		if p.Helps() {
			s.advice += " From now on you’ll be told what each posted ship carries."
		} else if p.Regard < people.FriendAt {
			s.advice += fmt.Sprintf(" At %+d you’ll be told what each posted ship carries.", people.FriendAt)
		}
		return s
	}
	signed := gs.bounty.Ship != ""
	switch {
	case p.Enemy():
		s.words = "You signed for a ship and never brought her in. "
	case p.Kindness.What == people.Proved && p.Kindness.Tick >= p.Injury.Tick:
		s.words = "I read your last receipt aloud, Captain. " + p.Kindness.Who + ". Every ship gets a receipt. Even for the dead. "
	case p.Injury.What == people.DroppedBounty:
		s.words = "You gave back the last one I signed, Captain. "
	}
	if signed {
		s.words += fmt.Sprintf("You signed for %s’s cargo. Bring me a share and I’ll close the page.", n.GetName())
	} else {
		s.words += fmt.Sprintf("%s is bound here under French colours. I want that cargo on my books before the truce.", n.GetName())
	}
	switch {
	case p.Helps():
		s.advice = bellName + " trusts you with the ship’s papers. She carries " + manifestLine(n) + gs.sailedFrom(n) + "."
	case p.Enemy():
		s.advice = fmt.Sprintf("%s’s regard for you is %+d, so you’re told only what’s on the public posting. Each prize you prove adds %d.", bellName, p.Regard, provedRegard)
	default:
		s.advice = fmt.Sprintf("%s’s regard for you is %+d. Each prize you prove adds %d. At %+d you’ll be told what the ship carries.", bellName, p.Regard, provedRegard, people.FriendAt)
	}
	if stake := gs.stake(n); stake != "" {
		s.advice += " " + stake
	}
	return s
}

func (gs *GameState) sailedFrom(n *npc.Npc) string {
	from, ok := n.OriginTown()
	if !ok {
		return ""
	}
	line := " from " + from.GetName()
	if tick, ok := gs.departed(n); ok {
		line += ", and sailed on " + careerDate(tick).Full()
	}
	return line
}

// departed is when a ship left the port she last loaded at.
func (gs *GameState) departed(n *npc.Npc) (int, bool) {
	from, ok := n.OriginTown()
	news := n.News()
	if !ok || len(news) == 0 || news[0].Port != from.GetID() || news[0].Tick < 0 || news[0].Tick > gs.clock.CurrentTick() {
		return 0, false
	}
	return news[0].Tick, true
}
