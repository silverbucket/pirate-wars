package game

import (
	"fmt"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"
)

const (
	seasonScene  sceneKind = "season"
	seasonMonths           = 3
	seasonMorale           = 70
	seasonLesson           = 5 // Like sailing, drill ashore stops at sailingExperience.
)

// seasonAshore is a lay-up under way, with what it found to put right. The
// months pass in one go and a save never holds one.
type seasonAshore struct {
	active                       bool
	hull, hurt, morale, age, pay int
	grade, grew                  float64
}

// seasonPay is one month’s wages. Pay falls due every second month.
func (gs *GameState) seasonPay() int { return (crewPay(gs.company.Hands) + 1) / 2 }

// seasonGain is what three months of drill teach the hands.
func (gs *GameState) seasonGain() float64 {
	c := &gs.company
	return max(0, min(seasonLesson*c.teaching(), sailingExperience-c.Experience))
}

func (gs *GameState) seasonAge() int {
	return ageAt(&gs.company.Profile, gs.clock.CurrentTick()+seasonMonths*economy.TicksPerMonth)
}

// needsSeason is why a lay-up would help. Nobody is ever told to take one.
func (gs *GameState) needsSeason() bool {
	c := &gs.company
	hurt := c.Profile.TreatBy != 0 || c.Profile.Health < c.Profile.maxHealth()
	for i := range c.Officers {
		p := &c.hero(i).Profile
		hurt = hurt || p.TreatBy != 0 || p.Health < p.maxHealth()
	}
	return hurt || gs.flagship.Repairs() > 0 || c.Wounded+c.Sick > 0 || gs.stores.Morale < seasonMorale
}

func (gs *GameState) seasonReason() string {
	switch {
	case gs.dockTown == nil || gs.portClosed(gs.dockTown):
		return "Find an open harbour first."
	case !gs.needsSeason():
		return "Your ship and crew are in good order."
	case gs.stores.Arrears > 0:
		return fmt.Sprintf("Pay the crew the %dg you owe first.", gs.stores.Arrears)
	case gs.chaser() != nil:
		return "Lose the patrol first."
	case gs.siegePending() || gs.blockade.ID != "" || gs.job.guard > 0:
		return "Finish the work you have taken on first."
	case gs.trip.Due != 0:
		return "Wait for your landing party to return."
	case gs.fleet.following():
		return "Send the trading sloop on her way first."
	}
	return gs.purchaseReason(gs.seasonPay())
}

func (gs *GameState) seasonRow() overlayRow {
	reason := gs.seasonReason()
	r := overlayRow{kind: rowCallout, icon: anchorIcon, text: fmt.Sprintf("Three months ashore. You’ll be %d when you sail.", gs.seasonAge()),
		subtext: fmt.Sprintf("Everything mended, every wound healed and morale at %d or better.", seasonMorale)}
	if gain := gs.seasonGain(); gain >= 1 {
		r.subtext = fmt.Sprintf("Everything mended, every wound healed, morale at %d or better. The hands gain %.0f experience.", seasonMorale, gain)
	}
	if gs.seasonAge() == gs.captainAge() {
		r.text = fmt.Sprintf("Three months ashore. You’ll still be %d when you sail.", gs.seasonAge())
	}
	if reason != "" {
		r.subtext = reason
	} else if gs.job.accepted && gs.job.due > 0 && gs.job.due < gs.clock.CurrentTick()+seasonMonths*economy.TicksPerMonth {
		r.subtext, r.accentColor = fmt.Sprintf("Your letter to %s is due %s, before you’d sail.", gs.towns.GetByID(gs.job.destination).GetName(), dueDate(gs.job.due)), colorWarn
	}
	r.buttons = []overlayAction{{label: fmt.Sprintf("Lay up · %dg (D)", gs.seasonPay()), style: btnInfo, disabled: reason != "", disabledReason: reason, do: gs.layUp}}
	return r
}

// layUp passes a season in the yard. The world moves on without the ship.
func (gs *GameState) layUp() {
	if ViewType != world.ViewTypeDock || gs.dockPage != dockPageShipwright || gs.season.active || gs.months.remaining > 0 {
		return
	}
	if reason := gs.seasonReason(); reason != "" {
		gs.setNotice(reason)
		return
	}
	c := &gs.company
	gs.season = seasonAshore{active: true, hull: gs.flagship.H, hurt: c.Wounded + c.Sick, morale: gs.stores.Morale, age: gs.captainAge(), pay: gs.seasonPay(), grade: c.Experience}
	gs.hold.Gold -= gs.season.pay
	gs.record(logEntry{Event: logEvent("Laid up for the season at " + gs.dockTown.GetName()), Gold: -gs.season.pay})
	// Nobody can choose treatment while the months pass, so the town’s surgeon
	// sees to open wounds on the first day.
	c.Profile.tend()
	for i := range c.Officers {
		c.hero(i).Profile.tend()
	}
	gs.coasting, gs.freightReceipt = coastingRun{}, ""
	gs.clearCourse()
	gs.passMonths(seasonMonths, "A season ashore")
}

func (p *character) tend() {
	if p.TreatBy != 0 {
		p.TreatBy, p.Mortal = 0, false
		p.Health = min(p.maxHealth(), p.Health+boardingInjury)
	}
}

// finishSeason puts the company back aboard at the berth they left.
func (gs *GameState) finishSeason() {
	gs.months.remaining = 1 // Leaves you out of the traffic for one more look.
	taken := gs.buildOccupancy()
	if taken.IsOccupied(gs.player.GetPos(), "") {
		return // Wait for a visitor to leave the berth.
	}
	gs.months.remaining = 0
	for _, p := range gs.prizes {
		if p.Order == withYou && taken.IsOccupied(p.Position, "") {
			p.Position = gs.waterNear(gs.player.GetPos(), p.ID)
		}
	}
	c, u := &gs.company, &gs.stores
	gs.flagship.H, gs.flagship.S, gs.flagship.G = 100, 100, 100
	c.Wounded, c.Sick, c.MissedMeal = 0, 0, false
	u.Morale = max(u.Morale, seasonMorale)
	u.Trouble, u.Warned = crewTrouble{}, crewWarned{}
	c.Profile.Health = c.Profile.maxHealth()
	for i := range c.Officers {
		h := c.hero(i)
		h.Profile.Health = h.Profile.maxHealth()
	}
	gs.learn(gs.seasonGain())
	gs.season.grew = c.Experience - gs.season.grade
	gs.season.active = false
	port := gs.dockTown
	gs.openDock(port)
	gs.notice = notice{}
	gs.startScene(scene{Kind: seasonScene})
	gs.refreshActionBar()
}

func (gs *GameState) seasonPage() scenePage {
	s := gs.season
	port := "the harbour"
	if gs.dockTown != nil {
		port = gs.dockTown.GetName()
	}
	p := scenePage{art: wheelAndSail, kicker: gs.sceneMoment(port), title: "The season is over", face: gs.captainFace()}
	words := "The hands come back along the quay with new boots and old debts. They know their work a little better than they did."
	if s.grew <= 0 {
		words = "The hands come back along the quay with new boots and old debts. Rest has done them good."
	}
	p.lines = []string{words}
	age := fmt.Sprintf("You’re still %d.", gs.captainAge())
	if gs.captainAge() != s.age {
		age = fmt.Sprintf("You turned %d ashore.", gs.captainAge())
	}
	p.lines = append(p.lines, age+" The sea kept moving, so look at the market again before you sail.")
	p.tally = []kpiCell{
		{label: "HULL", value: fmt.Sprintf("%d%% to %d%%", s.hull, gs.flagship.H)},
		{label: "HANDS HEALED", value: fmt.Sprint(s.hurt)},
		{label: "MORALE", value: fmt.Sprintf("%d to %d", s.morale, gs.stores.Morale)},
		{label: "WAGES", value: fmt.Sprintf("%dg", s.pay)},
	}
	return p
}
