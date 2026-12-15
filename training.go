package main

import (
	"fmt"
	"math/rand/v2"
	"strings"

	"pirate-wars/cmd/common"
)

const trainingGoal = 80

// The seeded name styles reserve two slots for the captain and starting
// officer. Four slots after the town recruits are available for promotions.
const lastHeroID = len(portraitStyles) - 2

func (c *shipCompany) nextPromotion() int {
	id := max(common.TotalTowns+1, c.Away.Home+1, c.Command.ID)
	for _, e := range c.Memorial {
		id = max(id, e.Home+1)
	}
	for i := 0; i <= len(c.Companions); i++ {
		id = max(id, c.hero(i).Home+1)
	}
	return id
}

func (c *shipCompany) trainingRate() int {
	mate := c.specialist(firstMate)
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
	if c.readyHands() < 2 || c.Training == trainingGoal || c.nextPromotion() > lastHeroID {
		return
	}
	c.Training = min(trainingGoal, c.Training+c.trainingRate())
	if c.Training != trainingGoal {
		return
	}
	c.Teacher = c.Captain
	if mentor := c.specialist(firstMate); mentor != nil {
		c.Teacher = mentor.Name
	}
	report := "A hand passed the watch trial · K, U to review"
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
	if strings.EqualFold(name, gs.company.Away.Name) || gs.captainNameTaken(name) || strings.EqualFold(name, gs.company.Captain) {
		return true
	}
	for _, h := range gs.company.Companions {
		if strings.EqualFold(name, h.Name) {
			return true
		}
	}
	return false
}

func (gs *GameState) promoteHand() {
	c := &gs.company
	if gs.companyPage != handsPage || gs.sheetOpen || c.readyHands() < 2 || c.Training != trainingGoal {
		return
	}
	id := c.nextPromotion()
	if id > lastHeroID {
		return
	}
	hero := gs.graduate(id)
	c.Hands--
	c.Training, c.Teacher = 0, ""
	c.Companions = append(c.Companions, hero)
	gs.heroIndex = len(c.Companions)
	gs.companyPage = heroesPage
	gs.record(logEntry{Event: logEvent(fmt.Sprintf("%s promoted · Trained by %s", hero.Name, hero.Mentor))})
}

func (gs *GameState) trainingRow() overlayRow {
	c := &gs.company
	row := overlayRow{kind: rowCallout, icon: bellIcon, text: fmt.Sprintf("Watch training · %d / %d", c.Training, trainingGoal), subtext: fmt.Sprintf("At %d points you can promote a deckhand to hero. Sail one tile for 1 point.", trainingGoal)}
	if mentor := c.specialist(firstMate); mentor != nil {
		row.subtext = fmt.Sprintf("%s trains deckhands · %d points per tile · Promote a deckhand at %d", mentor.Name, c.trainingRate(), trainingGoal)
	}
	id := c.nextPromotion()
	switch {
	case id > lastHeroID:
		row.text, row.subtext = "All watch promotions awarded", "Review your heroes and assignments."
	case c.readyHands() < 2:
		row.subtext = "Need two ready hands. Recruit or wait for recovery."
	case c.Training == trainingGoal:
		hero := gs.graduate(id)
		row.icon = portraitIcon + menuIcon(gs.face(id+1))
		row.text = hero.Name + " · Passed the watch trial"
		row.subtext = "“I’ve passed my watch trial. Will you promote me, Captain?”"
		row.detail = fmt.Sprintf("Trained by %s · One deckhand becomes a hero with 1 XP", hero.Mentor)
		if penalty := c.watchPenalty(c.readyHands() - 1); penalty > 0 {
			row.detail = fmt.Sprintf("1 XP · Costs 1 hand · %d ready after · −%d%% speed", c.readyHands()-1, penalty)
		}
		row.buttons = []overlayAction{{label: "Promote (M)", style: btnInfo, do: gs.promoteHand}}
	}
	return row
}
