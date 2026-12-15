package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/sailing"
	"pirate-wars/cmd/world"
)

type assignment string

const (
	maxOfficerShare            = 7
	navigator       assignment = "Navigator"
	quartermaster   assignment = "Quartermaster"
)

var duties = [2]assignment{navigator, quartermaster}

type officer struct {
	Station                    assignment
	Profile                    character
	Name, Background, Ambition string
	CloseBonus, Share          int
	XP                         int
	FavorDone                  bool
	Sponsored                  bool
	Vouched                    bool
	Promise                    payPromise
	Supper                     sharedSupper
	Fear                       boardingFear
	AmbitionDone               bool
	Homecoming                 homecomingChoice
	Taught                     int
	PayTrust                   int
	CaredBy                    [len(portraitStyles)]bool // Indexed by command ID, including the original captain at zero.
	Home                       int                       // Stable ID. Zero is the starting officer, then towns, then deck promotions.
	Mentor                     string
}

func (o officer) readsWind() bool {
	return o.XP >= 1 && o.Profile.bonus(sailingSkill) > 0
}

func (gs *GameState) dutyPreview(o *officer, duty assignment) string {
	stops := gs.course.PortID != "" && !gs.company.CaptainPlots && (duty != navigator || o.XP < 1)
	if stops {
		if duty == quartermaster {
			return fmt.Sprintf("Stops this trip. Takes %dg per new letter.", o.Share)
		}
		return fmt.Sprintf("Stops this trip. +%d%% close to the wind.", o.CloseBonus)
	}
	if duty == quartermaster {
		if gs.job.accepted {
			return fmt.Sprintf("Orders food. Takes %dg per new letter.", o.Share)
		}
		return fmt.Sprintf("Orders food. Takes %dg for a different route.", o.Share)
	}
	if gs.stores.Provision != 0 && gs.company.Duty == quartermaster {
		plot := "Plot at 1 XP"
		if o.XP >= 1 {
			plot = "Can plot"
		}
		return fmt.Sprintf("+%d%% close-hauled · %s · Pauses ration orders", o.CloseBonus, plot)
	}
	ability := "Plot port routes at 1 XP."
	if gs.company.CaptainPlots && o.XP >= 1 {
		ability = "Captain keeps plotting."
	} else if o.readsWind() {
		ability = "Reroutes on wind shifts."
	} else if o.XP >= 1 {
		ability = "Can plot port routes."
	}
	return fmt.Sprintf("+%d%% close-hauled speed · %s", o.CloseBonus, ability)
}

type shipCompany struct {
	Profile      character
	Portrait     int // One-based save slot chosen during creation. Zero keeps the seeded captain.
	Captain      string
	Command      commandRecord
	Officer      officer
	Companions   []officer
	Memorial     []memorialEntry
	Trials       []helmTrial
	Former       formerCaptain
	Away         officer
	Deliveries   int `json:"-"`
	Duty         assignment
	Hands        int // Total payroll and berths, including hands on the sloop.
	SloopHands   int
	Capstan      bool
	Wounded      int
	Sick         int
	MissedMeal   bool
	Helm         int
	Spyglass     glassOwner
	CaptainPlots bool
	Training     int
	Teacher      string
}

// Keep the original name distribution for reproducible seeded voyages.
var portraitStyles = [...]common.NameStyle{
	common.Feminine, common.Feminine, common.Feminine, common.Masculine, common.Feminine, common.Masculine,
	common.Masculine, common.Masculine, common.Feminine, common.Masculine, common.Masculine, common.Masculine,
	common.Masculine, common.Masculine, common.Feminine, common.Feminine, common.Feminine, common.Masculine,
	common.Masculine, common.Feminine, common.Masculine, common.Masculine, common.Feminine, common.Feminine,
	common.Feminine, common.Masculine, common.Feminine, common.Feminine, common.Masculine, common.Masculine,
	common.Feminine, common.Masculine, common.Masculine, common.Masculine, common.Feminine, common.Masculine,
}

func generateCompany(seed uint64, faces []int) (shipCompany, [common.TotalTowns]officer) {
	rng := rand.New(rand.NewPCG(seed, 5))
	used := map[string]bool{}
	name := func(index int) string {
		for {
			n := common.GenerateCrewName(rng, portraitStyles[faces[index]])
			first, last, _ := strings.Cut(n, " ")
			if first != last && !used[last] {
				used[last] = true
				return n
			}
		}
	}
	backgrounds := []string{"Former smuggler", "Reef pilot", "Packet runner", "Sailmaker", "Pearl diver", "Harbour guide"}
	ambitions := []string{"Saving for a ship.", "Charting the shoals.", "Restoring a family inn.", "Opening a sail loft.", "Seeking a lost wreck.", "Training new pilots."}
	mate := func(home int) officer {
		i := rng.IntN(len(backgrounds))
		profile := generatedCharacter(seed, home+1)
		profile.Background, profile.Ambition = backgrounds[i], ambitions[i]
		return officer{Profile: profile, Name: name(home + 1), Home: home, Background: backgrounds[i], Ambition: ambitions[i], CloseBonus: 15 + rng.IntN(21), Share: 1 + rng.IntN(4)}
	}
	c := shipCompany{Profile: generatedCharacter(seed, 0), Captain: name(0), Officer: mate(0), Duty: navigator, Hands: 12}
	var recruits [common.TotalTowns]officer
	for i := range recruits {
		recruits[i] = mate(i + 1)
	}
	return c, recruits
}

func (c *shipCompany) hero(i int) *officer {
	if i == 0 {
		return &c.Officer
	}
	return &c.Companions[i-1]
}

func (c *shipCompany) valid() bool {
	if c.SloopHands < 0 || c.SloopHands > sloopWatch || c.SloopHands > 0 && (c.Away.Name == "" || c.SloopHands >= c.Hands-c.Wounded-c.Sick) {
		return false
	}
	if c.Away != (officer{}) {
		if c.Away.Station != "" || c.Spyglass == c.Away.glassID() || c.Helm == c.Away.Home+1 {
			return false
		}
		roster := *c
		roster.Companions = append(slices.Clone(c.Companions), c.Away)
		roster.Away = officer{}
		roster.SloopHands = 0
		return roster.valid()
	}
	if c.Captain == "" || c.Hands <= 0 || c.Hands > c.berths() || c.Deliveries < 0 || (c.Duty != navigator && c.Duty != quartermaster) {
		return false
	}
	if c.Wounded < 0 || c.Wounded >= c.Hands || c.Sick < 0 || c.Sick >= c.Hands-c.Wounded {
		return false
	}
	if c.Training < 0 || c.Training > trainingGoal || (c.Training == trainingGoal) != (c.Teacher != "") {
		return false
	}
	if c.Officer.Profile.Mortal || c.Command.ID < 0 || c.Command.ID > lastHeroID+1 || c.Command.StartingXP < 0 || c.Command.PriorService < 0 {
		return false
	}
	seen := map[int]bool{}
	if c.Command.ID != 0 {
		if !c.fallen(-1) || int(c.Spyglass) == c.Command.ID {
			return false
		}
		seen[c.Command.ID-1] = true
	} else if c.Command != (commandRecord{}) || c.fallen(-1) {
		return false
	}
	hasPartner := false
	names := map[string]bool{c.Captain: true}
	for i := 0; i <= len(c.Companions); i++ {
		o := c.hero(i)
		if !o.validAmbition() || !o.validPromise(c) || !o.validFear(c) || !o.validSupper(c) {
			return false
		}
		if o.partnerOf(c.Command.ID) {
			if hasPartner {
				return false
			}
			hasPartner = true
		}
		if o.Sponsored && (o.Home <= 0 || o.Home > common.TotalTowns || o.XP < 1) {
			return false
		}
		if o.PayTrust < -5 || o.PayTrust > 3 {
			return false
		}
		if o.Home < 0 || o.Home > lastHeroID || seen[o.Home] || o.Name == "" || names[o.Name] || o.XP < 0 || o.Share <= 0 || o.Share > maxOfficerShare || o.CloseBonus <= 0 || o.CloseBonus > 100 {
			return false
		}
		if o.CaredBy[o.Home+1] {
			return false
		}
		if o.Home > common.TotalTowns {
			if o.Mentor == "" || o.XP < 1 {
				return false
			}
		} else if o.Mentor != "" {
			return false
		}
		seen[o.Home], names[o.Name] = true, true
	}
	for _, e := range c.Memorial {
		if e.XP < 0 || (e.Home == -1 || e.XP == 0) && e.Post != "Captain" {
			return false
		}
		if e.Home < -1 || e.Home > lastHeroID || seen[e.Home] || e.Name == "" || names[e.Name] || e.Age < minAge || e.Age > maxAge || e.Background == "" || e.Post == "" || c.Spyglass > 0 && c.Spyglass == glassOwner(e.Home+1) {
			return false
		}
		seen[e.Home], names[e.Name] = true, true
	}
	for id := common.TotalTowns + 1; id < c.nextPromotion(); id++ {
		if !seen[id] {
			return false
		}
	}
	if c.Spyglass < glassCaptain || (c.Spyglass > 0 && !seen[int(c.Spyglass)-1]) {
		return false
	}
	return seen[0] && c.validTrials(seen) && c.validStations() && (c.Helm == greenWatch || c.helmsman() != nil)
}

func (c *shipCompany) favors() int {
	n := 0
	if c.Command.FavorDone {
		n++
	}
	for _, e := range c.Memorial {
		if e.FavorDone {
			n++
		}
	}
	if c.Away.FavorDone {
		n++
	}
	if c.Former.Hero.FavorDone {
		n++
	}
	for i := 0; i <= len(c.Companions); i++ {
		if c.hero(i).FavorDone {
			n++
		}
	}
	return n
}

func (c *shipCompany) navigation() int { return min(10, c.Deliveries) }
func (c *shipCompany) leadership() int { return min(5, c.favors()) }

func (gs *GameState) baseSailing() sailing.Config {
	cfg := gs.sailingCfg
	cfg.HullSpeed *= 1 - float64(gs.hullPenalty())/100
	if gs.company.Hands > 0 {
		cfg.HullSpeed *= 1 - float64(gs.company.watchPenalty(gs.company.readyHands()))/100
		if gs.stores.Morale < lowMorale {
			cfg.HullSpeed *= 0.75
		}
	}
	bonus := gs.company.navigation() + gs.company.bonus(sailingSkill)
	if gs.company.Duty == navigator {
		bonus += gs.company.Officer.CloseBonus
	}
	cfg.PointOfSailClose *= 1 + float64(bonus)/100
	return cfg
}

func (gs *GameState) roster() []overlayRow {
	c := &gs.company
	return []overlayRow{
		{kind: rowCallout, icon: portraitIcon + menuIcon(gs.face(gs.company.Command.ID)), text: c.Captain, subtext: fmt.Sprintf("Captain (you)   ·   %d hands", c.aboardHands())},
		{kind: rowCallout, icon: portraitIcon + menuIcon(gs.face(c.Officer.Home+1)), text: fmt.Sprintf("First officer %s · %s", c.Officer.Name, c.Duty), badge: fmt.Sprintf("%d XP", c.Officer.XP), subtext: c.Officer.Background + ". " + c.Officer.Ambition, accentColor: colorHeadingNeedle},
	}
}

// Price a full sample shipment using the same repricing as the merchant.
// Quotes change as traders arrive. Never mutate the live markets or purse.
func (gs *GameState) tradeAdvice(job courierJob) string {
	origin := gs.adjacentDockTown()
	dest := gs.towns.GetByID(job.destination)
	best := 0
	advice := ""
	budget := gs.spendableGold()
	for _, g := range economy.AllGoods {
		buy, sell, hold := *origin.Market(), *dest.Market(), gs.hold
		hold.Gold = budget
		if economy.BuyFromTown(&buy, &hold.Cargo, &hold.Gold, gs.economyCfg, g, 5) != 5 {
			continue
		}
		economy.SellToTown(&sell, &hold.Cargo, &hold.Gold, gs.economyCfg, g, 5)
		if gain := hold.Gold - budget; gain > best {
			best = gain
			advice = fmt.Sprintf("5 x %s could earn another %d gold.", g.Label(), gain)
		}
	}
	return advice
}

func (gs *GameState) openCrew() {
	gs.notice.atSea, gs.notice.text = gs.activeNotice(), ""
	ViewType = world.ViewTypeCrew
	gs.sheetOpen = false
	gs.companyPage = heroesPage
	gs.heroIndex = 0
	gs.offers = [2]courierJob{}
	if port := gs.adjacentDockTown(); port != nil && !gs.job.accepted && gs.world != nil && gs.towns != nil {
		gs.previewRoutes(port.GetID())
	}
}

func (gs *GameState) cycleHero(step int) {
	n := 1 + len(gs.company.Companions)
	if n > 1 && ViewType == world.ViewTypeCrew {
		gs.notice.text = ""
	}
	gs.heroIndex = (gs.heroIndex + n + step) % n
	gs.bondPage = 0
}

func (gs *GameState) assign(duty assignment) {
	if !gs.browsingHeroes() {
		return
	}
	c := &gs.company
	selected := c.hero(gs.heroIndex)
	if selected.Profile.Mortal {
		gs.setNotice("Treat the wound before promotion (X)")
		return
	}
	if c.Helm == 0 && gs.heroIndex != 0 {
		c.Helm = c.Officer.Home + 1
	}
	selected.Station = ""
	c.Officer, *selected = *selected, c.Officer
	needsPlot := !gs.course.Active && gs.course.PortID == "" && len(gs.course.Points) == 0 && gs.markedPort() != nil
	wasQuartermaster := c.Duty == quartermaster
	c.Duty = duty
	gs.preview = nil
	if gs.course.PortID != "" && !gs.canPlotPort() {
		gs.clearCourse()
		gs.setNotice("Course stopped · Back to sea (K) → Chart (M)")
		gs.notice.atSea = "Port course stopped · M opens the chart"
	} else if wasQuartermaster && duty == navigator && !c.CaptainPlots && gs.canPlotPort() && needsPlot && c.helmsman() != nil {
		gs.setNotice("Back to sea (K), then open the chart (M)")
		gs.notice.atSea = "Open the chart (M) to plot your route"
	}
	gs.heroIndex = 0
}

func (gs *GameState) backFromCrew() {
	if gs.sheetOpen {
		gs.sheetOpen = false
		return
	}
	if gs.companyPage == trialPage {
		gs.companyPage = postsPage
		return
	}
	if gs.companyPage == supperPage || gs.companyPage == talkPage || gs.companyPage == homecomingPage {
		gs.companyPage = bondsPage
		return
	}
	if gs.companyPage != heroesPage {
		gs.companyPage = heroesPage
		return
	}
	gs.leaveCrew()
}

func (gs *GameState) leaveCrew() {
	if gs.notice.atSea != "" {
		gs.restoreSeaNotice()
	} else {
		gs.notice = notice{}
	}
	ViewType = world.ViewTypeMainMap
}

func (gs *GameState) browsingHeroes() bool {
	return !gs.sheetOpen && (gs.companyPage == heroesPage || gs.companyPage == postsPage)
}

func crewKeyMap() KeyMap {
	km := KeyMap{
		{key: []string{"4"}, label: "Homecoming", exec: (*GameState).openHomecoming},
		{key: []string{"3"}, label: "Helm trial", exec: (*GameState).openTrial},
		{key: []string{"Space"}, label: "Conversation", exec: (*GameState).openConversation},
		{key: []string{"Z"}, label: "Bonds", exec: (*GameState).openBonds},
		{key: []string{"X"}, label: "Treat", exec: (*GameState).treatWound},
		{key: []string{"Escape"}, label: "Back", exec: (*GameState).backFromCrew},
		{key: []string{"P"}, label: "Profile", exec: func(gs *GameState) {
			if gs.companyPage == heroesPage || gs.companyPage == captainPage || gs.companyPage == postsPage || gs.companyPage == bondsPage {
				gs.toggleProfile()
			}
		}},
		{key: []string{"Down"}, label: "Next attribute", exec: func(gs *GameState) { gs.moveCrewSelection(1) }},
		{key: []string{"Up"}, label: "Previous attribute", exec: func(gs *GameState) { gs.moveCrewSelection(-1) }},
		{key: []string{"Enter"}, label: "Improve", exec: func(gs *GameState) {
			if gs.companyPage == trialPage {
				gs.startTrial()
			} else {
				gs.improveStat()
			}
		}},
		{key: []string{"1"}, label: "Full sail bonus", exec: func(gs *GameState) { gs.chooseHelmPerk(fullSailPerk) }},
		{key: []string{"2"}, label: "Half sail bonus", exec: func(gs *GameState) { gs.chooseHelmPerk(halfSailPerk) }},
		{key: []string{"M"}, label: "Promote hand", exec: (*GameState).promoteHand},
		{key: []string{"O"}, label: "Repair orders", exec: (*GameState).cycleRepairOrder},
		{key: []string{"E"}, label: "Helmsman", exec: (*GameState).toggleHelm},
		{key: []string{"N"}, label: "Navigator", exec: func(gs *GameState) { gs.assign(navigator) }},
		{key: []string{"Q"}, label: "Quartermaster", exec: func(gs *GameState) { gs.assign(quartermaster) }},
		{key: []string{"Left"}, label: "Previous hero", exec: func(gs *GameState) {
			if gs.browsingHeroes() || gs.companyPage == gearPage || gs.companyPage == bondsPage && !gs.sheetOpen {
				gs.cycleHero(-1)
			} else if gs.companyPage == memorialPage {
				gs.turnMemorial(-1)
			}
		}},
		{key: []string{"Right"}, label: "Next hero", exec: func(gs *GameState) {
			if gs.browsingHeroes() || gs.companyPage == gearPage || gs.companyPage == bondsPage && !gs.sheetOpen {
				gs.cycleHero(1)
			} else if gs.companyPage == memorialPage {
				gs.turnMemorial(1)
			}
		}},
		quitItem(),
	}
	for i, duty := range specialistDuties {
		km = append(km, keyItem{key: []string{postKeys[i]}, label: string(duty), exec: func(gs *GameState) { gs.staff(duty) }})
	}
	return append(km, companyNav()...)
}

func (gs *GameState) heroControls() overlayRow {
	return overlayRow{buttons: []overlayAction{
		{label: "Previous (←)", do: func() { gs.cycleHero(-1) }},
		{label: "Next (→)", do: func() { gs.cycleHero(1) }},
	}}
}

func (gs *GameState) crewScreen() overlayScreen {
	if gs.sheetOpen {
		return gs.profileScreen()
	}
	switch gs.companyPage {
	case homecomingPage:
		return gs.homecomingScreen()
	case trialPage:
		return gs.trialScreen()
	case talkPage:
		return gs.talkScreen()
	case supperPage:
		return gs.supperScreen()
	case bondsPage:
		return gs.bondsScreen()
	case memorialPage:
		return gs.memorialScreen()
	case fleetPage:
		return gs.fleetOverview()
	case gearPage:
		return gs.gearScreen()
	case captainPage:
		return gs.captainScreen()
	case handsPage:
		return gs.handsScreen()
	case shipPage:
		return gs.shipScreen()
	case postsPage:
		return gs.postsScreen()
	}
	c := &gs.company
	hero := c.hero(gs.heroIndex)
	card := gs.heroCard()
	card.height = 112
	card.detail = fmt.Sprintf("%s · Trust %+d · %s", hero.Background, hero.trust(c.Command.ID), hero.ambitionText())
	rows := []overlayRow{card}
	if p, name, _ := gs.nextPatient(); p.TreatBy != 0 {
		rows = append(rows, overlayRow{kind: rowCallout, height: 56, text: name + " · Treat before " + gs.returnTime(p.TreatBy), buttons: []overlayAction{{label: "Wounds (X)", style: btnWarn, do: gs.openPatient}}})
	}
	if gs.job.accepted {
		rows = append(rows, overlayRow{icon: letterIcon, kind: rowCallout, text: fmt.Sprintf("Letter to %s   ·   %d gold guaranteed", gs.towns.GetByID(gs.job.destination).GetName(), gs.job.reward), subtext: "Any share is already deducted. Changing duties keeps this pay. First officer at delivery gains 1 XP."})
	}
	rows = append(rows, gs.officerHeading())
	for i, duty := range duties {
		offer := gs.offers[i]
		icon := compassIcon
		perk := gs.dutyPreview(hero, duty)
		if duty == quartermaster {
			icon = purseIcon
			if offer.destination != "" {
				offer = letterQuote(offer.destination, offer.steps, duty, hero.Share)
			}
		}
		if gs.course.PortID != "" && !c.CaptainPlots && (duty != navigator || hero.XP < 1) && gs.towns != nil && gs.towns.GetByID(gs.course.PortID) != nil {
			perk = fmt.Sprintf("Cancels the course to %s. Assign a trained navigator and plot again.", gs.towns.GetByID(gs.course.PortID).GetName())
		}
		row := overlayRow{kind: rowCallout, icon: icon, text: string(duty), subtext: perk}
		if offer.destination != "" {
			row.height = 106
			row.detail = fmt.Sprintf("Deliver to %s (%d tiles) for %dg.", gs.towns.GetByID(offer.destination).GetName(), offer.steps, offer.reward)
			if duty == quartermaster {
				row.detail = fmt.Sprintf("%s (%d tiles) pays you %dg after the %dg share.", gs.towns.GetByID(offer.destination).GetName(), offer.steps, offer.reward, hero.Share)
			}
		}
		if gs.heroIndex == 0 && duty == c.Duty {
			row.selected = true
			row.badge = "ON DUTY"
		} else if !hero.Profile.Mortal {
			row.cardAction = func() { gs.assign(duty) }
			row.buttons = []overlayAction{{label: dutyAction(i), style: btnGhost, do: row.cardAction}}
		}
		rows = append(rows, row)
		if offer.destination != "" {
			if tip := gs.tradeAdvice(offer); tip != "" {
				rows = append(rows, overlayRow{text: tip + " Prices may change.", dim: true})
			}
		}
	}
	rows = append(rows, overlayRow{buttons: []overlayAction{
		{label: "Bonds (Z)", style: btnGhost, do: gs.openBonds},
		{label: "Helm and specialist posts (A)", style: btnGhost, do: func() { gs.companyPage = postsPage }},
	}})
	return overlayScreen{icon: flagIcon, title: "Heroes", subtitle: gs.heroCount(), rows: rows}
}

func (gs *GameState) captainScreen() overlayScreen {
	c := &gs.company
	return overlayScreen{icon: hatIcon, title: "Captain", subtitle: "You", rows: []overlayRow{
		{kind: rowCallout, icon: portraitIcon + menuIcon(gs.face(gs.company.Command.ID)), text: c.Captain, subtext: fmt.Sprintf("%s   ·   Age %d", c.Profile.Background, c.Profile.Age), buttons: []overlayAction{gs.profileAction()}},
		{kind: rowSection, text: gs.ambitionStatus()},
		{kind: rowKPI, kpis: []kpiCell{
			{label: "EXPERIENCE", value: fmt.Sprintf("%d XP", c.captainXP())},
			{label: "NOTORIETY", value: fmt.Sprint(gs.notoriety)},
			{label: "GOLD CHANGE", value: fmt.Sprintf("%+dg", gs.hold.Gold-gs.economyCfg.StartingGold)},
		}},
		{kind: rowKPI, kpis: []kpiCell{
			{label: "LETTERS DELIVERED", value: fmt.Sprint(c.Deliveries)},
			{label: "FAVORS DONE", value: fmt.Sprint(c.favors())},
			{label: "MORALE", value: fmt.Sprintf("%d / 100", gs.stores.Morale)},
		}},
		{kind: rowSection, text: "Captain’s skills   ·   Each delivery or favor earns 1 XP"},
		{kind: rowCallout, icon: compassIcon, text: fmt.Sprintf("Navigation · +%d%% close-hauled speed", c.navigation()), subtext: "Each delivery adds 1% up to 10%. Crew attributes add another bonus."},
		{kind: rowCallout, icon: hatIcon, text: fmt.Sprintf("Leadership · +%d morale on payday", c.leadership()), subtext: "Each favor adds 1 morale on payday, up to 5."},
		{kind: rowSection, text: "Captain and first officer   ·   attribute bonuses"},
		{kind: rowKPI, kpis: []kpiCell{
			{label: "PAYDAY", value: fmt.Sprintf("+%d morale", c.bonus(command))},
			{label: "CLOSE-HAULED", value: fmt.Sprintf("+%d%% speed", c.bonus(sailingSkill))},
			{label: "HERO HIRE", value: fmt.Sprintf("%dg", c.heroCost())},
			{label: "HARDSHIP", value: fmt.Sprintf("Save %d morale", c.bonus(resilience))},
		}},
		{buttons: []overlayAction{{label: "Back to heroes (Esc/C)", style: btnGhost, do: gs.backFromCrew}}},
	}}
}
