package game

import (
	"fmt"
	"math/rand/v2"
	"strings"

	"pirate-wars/internal/common"
)

const trainingGoal = 80

// The seeded name styles reserve two slots for the captain and starting
// officer. Four slots after the town recruits are available for promotions.
func (c *shipCompany) lastHero() int { return c.ports + 4 }

func (c *shipCompany) nextPromotion() int {
	id := max(c.ports+1, c.Command.ID)
	for _, e := range c.Memorial {
		id = max(id, e.Home+1)
	}
	for _, h := range c.people() {
		id = max(id, h.Home+1)
	}
	return id
}

func (c *shipCompany) trainingRate() int {
	mate := c.holder(firstMate)
	if mate == nil {
		return 1
	}
	if mate.XP > 0 {
		return 3
	}
	return 2
}

// Only successful movement counts. The candidate waits for a decision
// without interrupting an accelerated passage.
func (gs *GameState) trainHands() {
	c := &gs.company
	if c.readyHands() < 2 || c.Training == trainingGoal || c.nextPromotion() > c.lastHero() {
		return
	}
	c.Training = min(trainingGoal, c.Training+c.trainingRate())
	if c.Training != trainingGoal {
		return
	}
	c.Teacher = c.Captain
	if mentor := c.holder(firstMate); mentor != nil {
		c.Teacher = mentor.Name
	}
	report := "A hand is ready to be an officer · Crew (K)"
	gs.record(logEntry{Event: logEvent(report)})
	if gs.activeNotice() == "" {
		gs.setNotice(report)
	}
}

// A private seed keeps candidate previews independent of wind, traders
// and future port hires. Names must also avoid heroes still ashore.
func (gs *GameState) graduate(id int) officer {
	rng := rand.New(rand.NewPCG(gs.seed, 500+uint64(id)))
	profile := generatedCharacter(gs.seed, id+1)
	profile.Background = "Deckhand"
	profile.Ambition = "Train the next watch."
	style := portraitStyles[gs.faces[id+1]]
	name := common.GenerateCrewName(rng, style)
	for gs.graduateNameTaken(name) {
		name = common.GenerateCrewName(rng, style)
	}
	return officer{Home: id, Name: name, Profile: profile, Background: profile.Background, Ambition: profile.Ambition, XP: 1, CloseBonus: 15 + rng.IntN(21), Share: 1 + rng.IntN(4), Mentor: gs.company.Teacher}
}

func (gs *GameState) graduateNameTaken(name string) bool {
	for _, e := range gs.company.Memorial {
		if strings.EqualFold(name, e.Name) {
			return true
		}
	}
	if gs.captainNameTaken(name) || strings.EqualFold(name, gs.company.Captain) {
		return true
	}
	return false
}

// promoteReason is empty when a trained hand can become an officer.
func (gs *GameState) promoteReason() string {
	c := &gs.company
	switch {
	case c.nextPromotion() > c.lastHero() || c.Training != trainingGoal:
		return "Nobody is ready yet."
	case c.readyHands() < 2:
		return "Needs two ready hands."
	}
	return c.berthReason()
}

func (gs *GameState) promoteHand() {
	c := &gs.company
	if gs.companyPage != crewPage {
		return
	}
	if reason := gs.promoteReason(); reason != "" {
		gs.setNotice(reason)
		return
	}
	hero := gs.graduate(c.nextPromotion())
	c.Hands--
	c.Training, c.Teacher = 0, ""
	c.enlist(&hero)
	c.Officers = append(c.Officers, hero)
	gs.meetFace(hero.Home + 1)
	gs.record(logEntry{Event: logEvent(fmt.Sprintf("%s promoted · Trained by %s", hero.Name, hero.Mentor))})
	gs.setNotice(hero.Name + " is an officer now · Give them a post (P)")
	gs.openPerson(len(c.Officers) - 1)
}
