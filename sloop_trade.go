package main

import "fmt"

// sloopTrade is what an officer learned before they met you. It follows their
// past, not their post, so moving people around the ship never changes it.
type sloopTrade uint8

const (
	noTrade sloopTrade = iota
	swift
	daring
	stower
	sharpEyed
	wellKnown
)

const (
	swiftBonus  = 10 // Percent of hull speed.
	daringHands = 1
	stowedGoods = 2
	sharpTiles  = 4
)

var sloopTrades = map[string]sloopTrade{
	"Packet runner":   swift,
	"Reef pilot":      swift,
	"Former smuggler": daring,
	"Sailmaker":       stower,
	"Pearl diver":     sharpEyed,
	"Harbour guide":   wellKnown,
}

func (h *officer) trade() sloopTrade {
	if h == nil {
		return noTrade
	}
	return sloopTrades[h.Background]
}

// short fits under a face, so the officers can be compared at a glance.
func (t sloopTrade) short() string {
	return [...]string{
		noTrade:   "No sloop skill",
		swift:     fmt.Sprintf("%d%% faster", swiftBonus),
		daring:    fmt.Sprintf("+%d raid strength", daringHands),
		stower:    fmt.Sprintf("+%d goods", stowedGoods),
		sharpEyed: fmt.Sprintf("Sees %d tiles farther", sharpTiles),
		wellKnown: "1 free hired hand",
	}[t]
}

// gain says what the trade changes and which job it suits.
func (h *officer) gain() string {
	switch h.trade() {
	case swift:
		return fmt.Sprintf("The sloop sails %d%% faster. Best for long trips.", swiftBonus)
	case daring:
		return fmt.Sprintf("Merchants with %d hands give in, not just %d. Best for raids.", raidStrength(0, h)-1, raidStrength(0, nil)-1)
	case stower:
		return fmt.Sprintf("The sloop carries %d goods, not %d. Best for trade.", h.sloopSpace(), sloopCapacity)
	case sharpEyed:
		return fmt.Sprintf("Patrols spot ships %d tiles away, not %d. Best for patrols.", h.lookout(), sightingRange)
	case wellKnown:
		return "One hired deckhand sails for free, so trips cost 1g less. Best for short trips."
	}
	return "They have no special skill with a sloop."
}

// suits reports whether the trade changes anything on this job.
func (t sloopTrade) suits(m sloopMission, hands int) bool {
	switch t {
	case swift:
		return true
	case daring:
		return m == raidMission
	case stower:
		return m == tradeMission || m == followMission
	case sharpEyed:
		return m == patrolMission
	case wellKnown:
		return hands < sloopWatch
	}
	return false
}

// idleSkill says so when the chosen job wastes what they know.
func (h *officer) idleSkill() string {
	switch h.trade() {
	case daring:
		return "Their skill is with raids, so it doesn’t help on this job."
	case stower:
		return "Their skill is with cargo, so it doesn’t help on this job."
	case sharpEyed:
		return "Their skill is with patrols, so it doesn’t help on this job."
	case wellKnown:
		return "They bring a free deckhand when you hire, but you’re sending your own."
	}
	return h.gain()
}

// raidStrength backs the one demand a letter allows. Your own hands add
// leverage over hired ones.
func raidStrength(hands int, h *officer) int {
	if h.trade() == daring {
		hands += daringHands
	}
	return 11 + hands
}

// sloopSpace is the room for goods you send. A prize still fills sloopCapacity.
func (h *officer) sloopSpace() int {
	if h.trade() == stower {
		return sloopCapacity + stowedGoods
	}
	return sloopCapacity
}

func (h *officer) lookout() int {
	if h.trade() == sharpEyed {
		return sightingRange + sharpTiles
	}
	return sightingRange
}

// legCost is stores plus one gold for each hired hand.
func legCost(hands int, h *officer) int {
	hired := sloopWatch - hands
	if h.trade() == wellKnown {
		hired = max(0, hired-1)
	}
	return passageCost - sloopWatch + hired
}
