package game

import (
	"fmt"
	"hash/fnv"
	"math"
	"strconv"
	"strings"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/mutiny"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/world"
)

const (
	battleTicks  = 16 // Two days to patch up and part, whoever won.
	battleReach  = 24 // Tiles each side of the opening. Beyond the chart lies open sea.
	battleMorale = 80 // Merchants are content enough.
	officerHurt  = 40 // Health an officer loses to a hit.
	captainID    = "captain"
)

// oldBattle is a fight on the sailing clock, from saves made before battles
// had a clock of their own.
type oldBattle struct{ Resolve int }

// rest is time a battle still owes the voyage. The ship that fought waits too.
type rest struct {
	Ticks int
	Ship  string
	Wreck bool `json:",omitempty"` // The ship you sank left the last of gs.sunk.
}

var (
	battleHulls = [...]rules.Hull{ship.Sloop: rules.Sloop, ship.Brig: rules.Brig, ship.Merchantman: rules.Merchantman, ship.Frigate: rules.Frigate}
	battleTrims = map[sailing.SailSetting]rules.Trim{sailing.SailFurled: rules.Furled, sailing.SailHalf: rules.Half, sailing.SailFull: rules.Full}
)

// fighting means the voyage is waiting on a battle. Nothing else moves, so a
// save made now returns to its first moment.
func (gs *GameState) fighting() bool { return gs.pursuit.Fighting }

// Open a playable career in the middle of a refused demand. The
// opponent remains a real trader carrying its original shipment.
func (gs *GameState) beginBattleVoyage() {
	if gs.firstCareer() {
		gs.settings.Tried = true
		gs.saveSettings()
	}
	next := newVoyage(gs.logger, 8)
	next.outfitGuns()
	port := next.adjacentDockTown()
	pos := common.AddDirection(next.player.GetPos(), common.FacingToDelta(common.FacingE))
	if port != nil && next.world.IsPassableByBoat(pos) && !next.buildOccupancy().IsOccupied(pos, "") {
		ships := next.npcs.GetList()
		for i := range ships {
			rival := &ships[i]
			if rival.GetFlag() != port.GetFlag() || rival.TraderHands() < next.company.readyHands() {
				continue
			}
			rival.SetPos(pos)
			gs.replaceVoyage(next)
			gs.player.SetSail(sailing.SailFull)
			gs.hailShip(rival)
			gs.demandCargo()
			gs.startBattle()
			return
		}
	}
	ViewType = world.ViewTypeTitle
	gs.setNotice("Battle start unavailable with these voyage settings")
}

// battleReason is what stops a fight with a ship that has refused you.
func (gs *GameState) battleReason(foe *npc.Npc) string {
	switch {
	case foe.Response() != npc.ShipRefused && gs.prizeSize(foe) == 0:
		return "Make room in your hold for a prize first."
	case gs.company.readyHands() < 2:
		return "Too few hands are fit to fight."
	}
	if _, err := rules.New(gs.battleSetup(foe)); err != nil {
		return "Land lies between you. Come round to clear water."
	}
	return ""
}

func (gs *GameState) canBattle() bool {
	foe := gs.hailedTrader()
	return foe != nil && (foe.Response() == npc.Refused || foe.Response() == npc.ShipRefused) && !gs.fighting() && gs.battleReason(foe) == ""
}

func (gs *GameState) startBattle() {
	if !gs.canBattle() {
		return
	}
	foe := gs.hailedTrader()
	gs.enterBattle(foe, gs.newBattle(foe))
}

func (gs *GameState) enterBattle(foe *npc.Npc, d *duel) {
	gs.closeHail()
	gs.takeHelm()
	gs.pursuit = pursuit{ID: foe.GetID(), Fighting: true}
	gs.slowDown()
	gs.tickProgress = 0
	gs.preview = nil
	if gs.trip.Due != 0 {
		gs.trip = expedition{}
		gs.record(logEntry{Event: "Shore party recalled"})
	}
	if foe.GetType() == "Patrol" {
		if foe.GetFlag() == gs.commission {
			gs.spendCommission()
			gs.record(logEntry{Event: "Letter void · Attacked the issuer"})
		}
		gs.cancelPetition(foe.GetFlag())
	}
	if d.escort != nil {
		gs.record(logEntry{Event: logEvent("Engaged the " + d.foe.ship + " to protect " + d.escort.merchant + ".")})
	} else if foe.GetType() == "Pirate" {
		gs.record(logEntry{Event: logEvent("Defended against " + foe.GetName())})
	} else if foe.GetType() == "Patrol" {
		gs.record(logEntry{Event: logEvent(fmt.Sprintf("Fought %s instead of surrendering · +%d infamy", foe.GetName(), resistInfamy))})
	} else if foe.Response() == npc.ShipRefused {
		foe.Engage()
	} else {
		gs.reportForce(foe)
		gs.record(logEntry{Event: logEvent("Battle with " + foe.GetName() + " · +20 infamy if reported")})
	}
	gs.notice = notice{}
	gs.duel = d
	ViewType = world.ViewTypeBattle
}

// newBattle builds the fight from its first moment, ready to draw.
func (gs *GameState) newBattle(foe *npc.Npc) *duel {
	setup := gs.battleSetup(foe)
	if gs.blockade.ID == foe.GetID() {
		gs.channelSetup(&setup)
	}
	fight, err := rules.New(setup)
	if err != nil {
		return nil
	}
	them := setup.Ships[rules.B]
	captain := rival{name: foe.GetName(), ship: "Merchant", skill: them.Skill, deck: mutiny.Merchant}
	switch {
	case foe.GetType() == "Pirate":
		p := gs.pirateNamed(foe.GetID())
		captain.ship, captain.boards, captain.deck = "Pirate", p.Way == boardsOnHail, mutiny.Pirate
	case foe.GetType() == "Patrol":
		captain.ship, captain.deck = foe.GetFlag()+" patrol", mutiny.Privateer
		if gs.hunterFoe(foe.GetID()) {
			captain.ship, captain.deck = foe.GetFlag()+" "+strings.ToLower(foe.Condition().Specs().Name), mutiny.WarBrig
		}
	case them.Hull == rules.Brig && them.Skill == 3:
		captain.deck = mutiny.WarBrig // an able captain posts guards at both ladders
	}
	if setup.Blockade != nil {
		captain.ship, captain.deck = "English brig", mutiny.WarBrig
	}
	return newDuel(&duel{fight: fight, voyage: true, foe: captain, leader: gs.battleLeader(setup)})
}

func (gs *GameState) battleLeader(setup rules.Setup) string {
	leader := gs.company.Captain
	if id := setup.Ships[rules.A].Leader; id != "" && id != captainID {
		leader = gs.company.officerAt(id).Name
	}
	return leader
}

// merchantSkill is how well a trader's captain fights. The same captain is
// always the same.
func merchantSkill(foe *npc.Npc) int {
	h := fnv.New64a()
	h.Write([]byte(foe.GetName()))
	return 1 + int(h.Sum64()%3)
}

// merchantWord says how good their captain looks, before you commit.
func merchantWord(foe *npc.Npc) string {
	return [...]string{"Green captain", "Steady captain", "Able captain"}[merchantSkill(foe)-1]
}

// battleSetup is worked out from the voyage alone. The voyage waits while a
// fight lasts, so the same save always gives the same fight.
func (gs *GameState) battleSetup(foe *npc.Npc) rules.Setup {
	c, vessel := &gs.company, foe.Condition()
	id := foe.GetID() + "/" + strconv.Itoa(gs.clock.CurrentTick())
	h := fnv.New64a()
	h.Write([]byte(strconv.FormatUint(gs.seed, 10) + "/" + id))
	wx, wy := facingVector(gs.wind.Facing)
	you := rules.Ship{
		ShipID: gs.player.GetID(), CaptainID: captainID, Hull: battleHulls[gs.flagship.Hull],
		Position: battlePoint(gs.player.GetPos()), Heading: rules.Compass(gs.bearing() * 180 / math.Pi),
		Trim: battleTrims[gs.player.GetSail()], MakingWay: gs.player.GetSail() != sailing.SailFurled,
		H: float64(gs.flagship.H), S: float64(gs.flagship.S), G: float64(gs.flagship.G),
		Hands: max(c.aboardHands(), c.readyHands()), Ready: c.readyHands(), Kits: min(3, gs.stores.Kits),
		Morale: float64(gs.stores.Morale), Skill: 3, Officers: []string{captainID},
		GunsFirst: c.GunsFirst,
		Armoured:  gs.flagship.Fittings.Special == ship.TimberArmour,
		Gunnery:   c.drill(c.holder(gunner)), Boarding: c.drill(c.holder(firstMate)),
	}
	for i := range c.Officers {
		you.Officers = append(you.Officers, strconv.Itoa(c.Officers[i].Home))
	}
	you.Leader = c.boardingLeader()
	them := rules.Ship{
		ShipID: foe.GetID(), CaptainID: foe.GetName(), Hull: battleHulls[vessel.Hull],
		Position: battlePoint(foe.GetPos()), Heading: 45 * float64(foe.GetFacing()), Trim: rules.Full, MakingWay: foe.GetLastSpeed() > 0,
		H: float64(vessel.H), S: float64(vessel.S), G: float64(vessel.G),
		Hands: foe.TraderHands(), Ready: foe.TraderHands(), Kits: 1, Morale: battleMorale, Skill: merchantSkill(foe), Leader: foe.GetName(),
	}
	// The staged Coral Gate relief and blockade use powder for deliveries.
	if !gs.siegePending() && gs.blockade.ID != foe.GetID() {
		you.Ammo = rules.Magazine{Limited: true, Rounds: gs.roundsAboard()}
		them.Ammo = rules.Magazine{Limited: true, Rounds: vessel.OpenRounds}
	}
	if foe.GetType() == "Pirate" {
		p := gs.pirateNamed(foe.GetID())
		them.Hands, them.Skill = p.crew()
		them.Ready, them.Boards = them.Hands, true // They all close in. Only an able captain sends a party across.
	}
	if foe.GetType() == "Patrol" {
		them.Skill = patrolSkill
	}
	return rules.Setup{
		Version: rules.SetupVersion, RulesID: rules.RulesID, EncounterID: id, Seed: h.Sum64(),
		Wind: rules.Wind{Downwind: rules.Bearing(rules.Vec{}, rules.Vec{X: wx, Y: wy}), Strength: gs.wind.Strength},
		Sea:  gs.battleSea(foe.GetPos()), Ships: [2]rules.Ship{you, them},
	}
}

func (c *shipCompany) boardingLeader() string {
	if h := c.holder(firstMate); h != nil && h.Profile.fitToLead() {
		return strconv.Itoa(h.Home)
	}
	if c.Profile.hasMark(badKnee) {
		if h := c.stepsIn(badKnee); h != nil {
			return strconv.Itoa(h.Home)
		}
		return ""
	}
	if c.Profile.fitToLead() {
		return captainID
	}
	return ""
}

func (p *character) fitToLead() bool { return p.Health > boardingInjury && p.TreatBy == 0 }

// drill is how fast the hands load, or how hard they board, under whoever has
// that part of the fight. An officer adds 6 to 15 in 100 to what they know.
func (c *shipCompany) drill(h *officer) float64 {
	pace := drillFactor(c.Experience)
	if h != nil {
		pace *= 1 + float64(h.drilled())/100
	}
	return pace
}

func (o *officer) drilled() int { return 6 + 3*min(3, o.XP) }

func battlePoint(p common.Coordinates) rules.Vec {
	return rules.Vec{X: (float64(p.X) + .5) * rules.CellSize, Y: (float64(p.Y) + .5) * rules.CellSize}
}

// battleSea is the chart round the flagship. The end of the world is land.
// Two ships can lie corner to corner with a spit of land between, so the
// spit is only a shoal here and never hides one from the other.
func (gs *GameState) battleSea(foe common.Coordinates) rules.Sea {
	at := gs.player.GetPos()
	sea := rules.Sea{At: rules.Vec{X: float64(at.X-battleReach) * rules.CellSize, Y: float64(at.Y-battleReach) * rules.CellSize}}
	for y := at.Y - battleReach; y <= at.Y+battleReach; y++ {
		row := make([]byte, 0, 2*battleReach+1)
		for x := at.X - battleReach; x <= at.X+battleReach; x++ {
			p, cell := common.Coordinates{X: x, Y: y}, byte(rules.Deep)
			switch {
			case !common.Inbounds(p) || !gs.world.IsPassableByBoat(p):
				cell = rules.Land
				if common.IsPositionAdjacent(at, foe) && (p == (common.Coordinates{X: at.X, Y: foe.Y}) || p == (common.Coordinates{X: foe.X, Y: at.Y})) {
					cell = rules.Shallow
				}
			case gs.world.GetPositionType(p) == common.TerrainTypeShallowWater:
				cell = rules.Shallow
			}
			row = append(row, cell)
		}
		sea.Rows = append(sea.Rows, string(row))
	}
	return sea
}

// settleBattle brings the result home once. The voyage stops waiting in the
// same moment, so a reload can't collect twice.
func (gs *GameState) settleBattle(r rules.Result) {
	foe := gs.npcs.GetByID(gs.pursuit.ID)
	if !gs.fighting() || foe == nil {
		return
	}
	setup := gs.battleSetup(foe)
	if r.EncounterID != setup.EncounterID {
		return
	}
	you, them := settled(r)
	report := gs.reportBattle(foe)
	report.Hull = max(0, gs.flagship.H-condition(you.H, you.Outcome)) // she may have been mended
	report.HeldFire = setup.Ships[rules.A].Ammo.Limited && you.RoundsUsed == 0
	feats := gs.battleClaims(foe, report)
	defer gs.oneEvent(r.EncounterID)()
	report.Hurt = setup.Ships[rules.A].Ready - you.Ready
	fought := report.Hull > 0 || report.Hurt > 0 || foe.Condition().H > int(math.Ceil(them.H)) || them.S < float64(foe.Condition().S)

	gs.flagship.H, gs.flagship.S, gs.flagship.G = condition(you.H, you.Outcome), int(math.Ceil(you.S)), int(math.Ceil(you.G))
	gs.stores.Kits -= you.KitsUsed
	if setup.Ships[rules.A].Ammo.Limited {
		opened := gs.spendRounds(you.RoundsUsed)
		if gs.duel != nil {
			gs.duel.opened = opened
		}
		foe.SetOpenRounds(setup.Ships[rules.B].Ammo.Rounds - them.RoundsUsed)
	}
	gs.company.Wounded += min(report.Hurt, gs.company.readyHands()-1)
	for _, id := range you.Wounds {
		gs.hurtInBattle(id, officerHurt)
	}
	for range you.Led {
		gs.hurtInBattle(setup.Ships[rules.A].Leader, boardingInjury)
	}
	foe.SetCondition(condition(them.H, them.Outcome), int(math.Ceil(them.S)), int(math.Ceil(them.G)))
	channel := gs.blockade.ID == foe.GetID()
	escort := gs.duel != nil && gs.duel.escort != nil
	var loot economy.Manifest
	if escort {
		loot = gs.partEscort(foe, you, them)
	} else if channel {
		gs.partBlockade(foe, them, r.Cause)
	} else {
		gs.partShips(foe, you, them)
	}
	gs.pursuit = pursuit{}
	gs.rest = rest{Ticks: battleTicks, Ship: foe.GetID()}
	gs.notice = notice{}

	sink := func(goods economy.Manifest, stolen bool) string {
		left := gs.leavePlunder(foe, goods, stolen)
		gs.rest.Wreck = left != nil
		if gs.duel != nil {
			gs.duel.remains = left.remains()
		}
		return left.remains()
	}
	if report.Pirate {
		loot = gs.pirate.Cargo
		gs.finishRescueDuel(gs.finishRelief(you, them))
		if you.Outcome == rules.Afloat && them.Outcome != rules.Afloat {
			gs.beatLastPirate()
		}
		gs.settlePirate(them.Outcome)
	}
	if channel || escort {
		gs.rest.Ship = ""
	} else if report.Law {
		gs.settlePatrol(foe, them.Outcome != rules.Afloat, you.Outcome != rules.Afloat)
	}
	gs.wonBattle(foe, feats, you, them)
	name := foe.GetName()
	lost := map[rules.Outcome]string{
		rules.Sunk: "Sunk by " + name + " " + report.Place, rules.Struck: "Surrendered to " + name + " " + report.Place,
		rules.Captured: "Boarded and taken by " + name + " " + report.Place,
	}[you.Outcome]
	switch {
	case lost != "":
		if fought {
			gs.surviveFight(foe.GetID())
		}
		if you.Outcome != rules.Sunk {
			report.Loss = string(you.Outcome)
		}
		gs.record(logEntry{Event: logEvent(lost)})
		gs.startScene(gs.defeatScene(report))
	case them.Outcome == rules.Afloat:
		if fought {
			gs.surviveFight(foe.GetID())
		}
		event := "Lost touch with " + name
		if r.Cause == rules.Stalemate {
			event = "Both ships dismasted against " + name
		} else if r.Cause == rules.Surrendered {
			event = "Nobody won against " + name + " · Both ships sailed on"
		}
		if channel {
			event = passageReport(r.Cause)
		}
		gs.record(logEntry{Event: logEvent(event)})
	default:
		if hero := gs.company.holder(gunner); hero != nil {
			gs.teach(hero)
		}
		if hero := gs.company.holder(firstMate); hero != nil && them.Outcome == rules.Captured {
			gs.teach(hero)
		}
		gs.learnFrom(victoryLesson)
		if report.Pirate || report.Law {
			vessel := "pirate sloop"
			if report.Law {
				vessel = "patrol"
			}
			event := name + " struck their colours"
			switch them.Outcome {
			case rules.Sunk:
				event = "Sank " + name + " and the " + vessel + " · " + sink(loot, false)
			case rules.Captured:
				event = "Boarded and took " + name + "’s " + strings.ToLower(foe.Condition().Specs().Name)
			}
			gs.record(logEntry{Event: logEvent(event)})
			if them.Outcome != rules.Sunk {
				gs.takePirate(foe, loot)
				if escort {
					gs.duel.escort.prize = gs.prizeByID(foe.GetID()) != nil
				}
			}
			return
		}
		if them.Outcome == rules.Sunk {
			cargo := foe.Manifest()
			gs.record(logEntry{Event: logEvent("Sank " + name + " · " + sink(cargo, true))})
			gs.loseTrader(foe)
			return
		}
		foe.Concede()
		report.Boarded = them.Outcome == rules.Captured
		event := name + " struck their colours"
		if report.Boarded {
			event = "Boarded and took " + name + "’s ship"
		}
		gs.record(logEntry{Event: logEvent(event)})
		gs.startScene(gs.victoryScene(report))
	}
}

// settled is what became of each ship. Nobody can take you if they have given
// up or gone down themselves, and two ships that both gave up just part.
func settled(r rules.Result) (you, them rules.After) {
	you, them = r.Ships[rules.A], r.Ships[rules.B]
	if you.Outcome == rules.Struck && them.Outcome != rules.Afloat {
		you.Outcome = rules.Afloat
		if them.Outcome == rules.Struck {
			them.Outcome = rules.Afloat
		}
	}
	return you, them
}

// condition rounds up, so a ship still afloat never reads zero.
func condition(left float64, o rules.Outcome) int {
	if o == rules.Sunk {
		return 0
	}
	return max(1, int(math.Ceil(left)))
}

// hurtInBattle wounds one of your people. Nobody dies on the spot.
func (gs *GameState) hurtInBattle(id string, loss int) {
	name, p := gs.company.Captain, &gs.company.Profile
	if id != captainID {
		p = nil
		for i := range gs.company.Officers {
			if h := gs.company.hero(i); strconv.Itoa(h.Home) == id {
				name, p = h.Name, &h.Profile
			}
		}
	}
	if p == nil {
		return
	}
	p.Health = max(1, p.Health-loss)
	msg := fmt.Sprintf("%s was hurt · Health %d", name, p.Health)
	if p.Health <= boardingInjury && p.TreatBy == 0 {
		p.Mortal = p.Scars > 0
		p.TreatBy = gs.clock.CurrentTick() + economy.TicksPerMonth
		msg = fmt.Sprintf("%s · Treat within %s · Crew (K), Wounded (X)", name, gs.daysLeft(p.TreatBy))
		if p.Mortal {
			msg = fmt.Sprintf("%s dies in %s without care · Crew (K), Wounded (X)", name, gs.daysLeft(p.TreatBy))
		}
	}
	gs.record(logEntry{Event: logEvent(msg)})
}

// partShips puts both ships on free water nearest to where they finished.
func (gs *GameState) partShips(foe *npc.Npc, you, them rules.After) {
	taken := gs.buildOccupancy()
	place := func(id string, was common.Coordinates, end rules.Vec) common.Coordinates {
		at := common.Coordinates{X: int(math.Floor(end.X / rules.CellSize)), Y: int(math.Floor(end.Y / rules.CellSize))}
		best, near := was, math.Inf(1)
		for y := at.Y - 4; y <= at.Y+4; y++ {
			for x := at.X - 4; x <= at.X+4; x++ {
				p := common.Coordinates{X: x, Y: y}
				d := math.Hypot(float64(x-at.X), float64(y-at.Y))
				if id == gs.player.GetID() && gs.needsChannel() && !gs.world.DeepApproach(p) {
					continue
				}
				if gs.hunterFoe(id) && !gs.hullPasses(gs.hunter.Hull, p) {
					continue // A frigate fights over shoals but can't stay there.
				}
				if d < near && common.Inbounds(p) && gs.world.IsPassableByBoat(p) && gs.world.InOcean(p) && !taken.IsOccupied(p, id) {
					best, near = p, d
				}
			}
		}
		delete(taken, common.CoordToKey(was))
		taken[common.CoordToKey(best)] = id
		return best
	}
	defer gs.callSloop()
	facing := func(deg float64) common.Facing { return common.Facing(int(math.Round(deg/45)) % 8) }
	// An anchored flagship keeps her rendezvous with the trading boat.
	if !gs.boatAway() {
		gs.player.SetPos(place(gs.player.GetID(), gs.player.GetPos(), you.Position))
	}
	gs.player.SetHeading(facing(you.Heading))
	gs.helm, gs.alongsideNpcID, gs.lastHailedNpcID = manualHelm{}, "", ""
	id := foe.GetID()
	if gs.navy != nil && id == gs.navy.Combat.ID {
		id = navyID
		if c, ok := gs.duel.fight.Channel(); ok && !c.Landed {
			if runner := gs.npcs.GetByID(gs.navy.Line.Runner); runner != nil {
				runner.SetPos(place(runner.GetID(), runner.GetPos(), c.Merchant))
				runner.SetHeading(facing(c.Heading))
			}
		}
	}
	foe.SetPos(place(id, foe.GetPos(), them.Position))
	foe.SetHeading(facing(them.Heading))
}

// callSloop has a sloop in company make for wherever the fight ended.
func (gs *GameState) callSloop() {
	f, p := &gs.fleet, gs.player.GetPos()
	if !f.following() || f.Position == p {
		return
	}
	f.Blocked, f.Progress = 0, 0
	if common.IsPositionAdjacent(f.Position, p) {
		f.Route = []common.Coordinates{p}
		return
	}
	if f.Route = gs.followDetour(); f.Route != nil {
		return
	}
	for _, at := range gs.world.GetAdjacentCoords(p) { // no way round, so they kept up
		if gs.world.IsPassableByBoat(at) && !gs.sloopBlocked(at) {
			f.Position, f.Route, f.AtSea = at, []common.Coordinates{p}, true
			return
		}
	}
}

// loseTrader takes a sunken ship off the sea, and whoever sailed in her.
func (gs *GameState) loseTrader(foe *npc.Npc) {
	id := foe.GetID()
	gs.eachPirate(func(p *pirateState) {
		if p.Target == id {
			gs.releasePirate()
		}
	})
	if gs.bounty.Ship == id && !gs.bounty.Won {
		gs.bounty = bounty{}
		gs.record(logEntry{Event: "Bounty lost with the ship"})
	}
	if f := gs.company.Former; f.Ship == id {
		if p := gs.company.who(&f.Hero); p != nil {
			p.Ship, p.Dead = "", true
		}
		gs.company.Former = formerCaptain{}
		gs.record(logEntry{Event: logEvent(f.Hero.Name + " went down with their ship")})
	}
	if gs.company.LastFought == id {
		gs.company.LastFought = ""
	}
	gs.rest.Ship = ""
	if gs.lastHailedNpcID == id {
		gs.lastHailedNpcID = ""
	}
	if gs.alongsideNpcID == id {
		gs.alongsideNpcID = ""
	}
	if p := gs.company.book.Aboard(id, foe.GetName()); p != nil {
		gs.company.book.Leave(p)
	}
	gs.loseMail(id)
	gs.npcs.Remove(id)
	gs.expireReceipts()
}

// closeBattle leaves a finished fight for whatever comes next.
func (gs *GameState) closeBattle() {
	gs.duel = nil
	gs.paused = true
	ViewType = gs.seaView()
	gs.sceneAge = 0
	if p := gs.prizeByID(gs.ships.boarding); p != nil && ViewType == world.ViewTypeMainMap {
		gs.openShips(p)
	}
	gs.ships.boarding = ""
}

// spendRest runs the days a battle took, once nothing is left to decide.
// Both ships lie still, and nobody else can come upon you.
func (gs *GameState) spendRest() {
	paused := gs.paused
	for gs.rest.Ticks > 0 && ViewType == world.ViewTypeMainMap && !gs.inScene() && !gs.captainLost {
		gs.worldTick()
		gs.rest.Ticks--
	}
	if gs.rest.Ticks == 0 {
		msg := economy.CountDays(economy.Days(battleTicks)) + " passed while you patched up after the battle."
		if n := len(gs.sunk); gs.rest.Wreck && n > 0 {
			msg = gs.sunk[n-1].remains() + ". " + gs.sunk[n-1].howTo()
		}
		gs.rest = rest{}
		if gs.activeNotice() == "" {
			gs.setNotice(msg)
		}
	}
	gs.paused = gs.paused || paused
}

func (gs *GameState) resting() bool { return gs.rest.Ticks > 0 }

// engagement holds a ship that has struck or fought until you part.
func (gs *GameState) engagement() npc.Engagement {
	switch {
	case gs.resting():
		return npc.Engagement{ID: gs.rest.Ship}
	case gs.pursuit.Waiting > 0:
		return npc.Engagement{ID: gs.pursuit.ID}
	}
	return npc.Engagement{}
}

// restoreBattle checks a fight or its unpaid days in a save. A fight that
// can't be sailed under today's rules is broken off.
func (gs *GameState) restoreBattle() bool {
	p := &gs.pursuit
	if p.Battle != nil {
		p.Fighting, p.Battle = p.Battle.Resolve > 0, nil
	}
	if r := gs.rest; r.Ticks < 0 || r.Ticks > battleTicks || r.Ship != "" && gs.npcs.GetByID(r.Ship) == nil || r.Ticks == 0 && r.Ship != "" {
		return false
	}
	if p.Waiting < 0 || p.Waiting > 24 {
		return false
	}
	if raider := gs.pirate; raider != nil && raider.Mode == "fight" {
		if !p.Fighting || p.ID != raider.Ship.GetID() || raider.Target != gs.player.GetID() ||
			gs.course.Active || p.Mode != 0 || p.Waiting != 0 || gs.resting() ||
			!common.IsPositionAdjacent(gs.player.GetPos(), raider.Ship.GetPos()) {
			return false
		}
		gs.duel = gs.newBattle(raider.Ship)
		gs.beginRelief()
		return gs.duel != nil
	}
	if c := gs.chaser(); c != nil && c.foe != "" && p.Fighting && p.ID == c.foe {
		if gs.course.Active || p.Mode != 0 || p.Waiting != 0 || gs.resting() || !common.IsPositionAdjacent(gs.player.GetPos(), c.GetPos()) {
			return false
		}
		gs.duel = gs.newBattle(gs.npcs.GetByID(p.ID))
		return gs.duel != nil
	}
	if p.Fighting && p.ID != "" && gs.navy != nil && p.ID == gs.navy.Combat.ID {
		if gs.course.Active || p.Mode != 0 || p.Waiting != 0 || !gs.canEngageBrig() {
			return false
		}
		gs.duel = gs.voyageEscort(gs.npcs.GetByID(p.ID))
		return gs.duel != nil
	}
	if p.Fighting && p.ID != "" && p.ID == gs.blockade.ID {
		gs.duel = gs.newBattle(gs.npcs.GetByID(p.ID))
		return !gs.course.Active && gs.duel != nil
	}
	if !p.Fighting && p.Waiting == 0 {
		return true
	}
	foe := gs.quarry()
	if foe == nil || gs.course.Active || p.Mode != 0 {
		return false
	}
	if p.Waiting > 0 {
		return !p.Fighting && foe.Response() == npc.Yielded
	}
	if foe.Response() != npc.Refused || gs.resting() {
		return false
	}
	if common.IsPositionAdjacent(gs.player.GetPos(), foe.GetPos()) {
		gs.duel = gs.newBattle(foe)
	}
	if gs.duel == nil {
		gs.pursuit = pursuit{}
		gs.record(logEntry{Event: logEvent("Battle with " + foe.GetName() + " broken off · Saved under older rules")})
	}
	return true
}
