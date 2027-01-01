package game

import (
	"errors"
	"maps"
	"math"
	"slices"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/entities"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/people"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/tavern"
	"pirate-wars/internal/town"

	"go.uber.org/zap"
)

// A save's Version is its chart, from common.Sea. Add a sea there when the seed
// generates different terrain, ports or routes, and keep the old ones so
// careers under way can still open.

var errInvalidVoyage = errors.New("damaged voyage")
var errIncompatible = errors.New("different chart version")

type savedProgress struct {
	careerTotals
	Deliveries int
}

type voyageSave struct {
	oldRegard map[string]oldRelationship // From saves before format 12, to credit old deeds.

	Accords       []portAccord   `json:",omitempty"`
	Imports       map[string]int `json:",omitempty"`
	Diplomacy     diplomacy
	Pilots        pilotRecord `json:",omitzero"`
	Blockade      blockade    `json:",omitzero"`
	Siege         portSiege   `json:",omitzero"`
	Covered       escortLeg   `json:",omitzero"`
	Navy          *navySave   `json:",omitempty"`
	Offices       offices
	Petition      petition
	People        *people.Book
	Defending     string                `json:",omitempty"` // The trader you are fighting for.
	Mail          shipMail              `json:",omitzero"`
	News          npc.News              `json:",omitempty"`
	Sightings     map[string]npc.Report `json:",omitempty"`
	Heard         map[string]bool       `json:",omitempty"`
	Pirate        *pirateSave           `json:",omitempty"`
	Hooks         *pirateRoster         `json:",omitempty"`
	Debt          rescueDebt            `json:",omitzero"`
	Wreckage      lostCargo             `json:",omitzero"`
	Sunk          []lostCargo           `json:",omitempty"` // What ships you sank left behind.
	ChartSeed     uint64
	StartingBerth common.Coordinates
	Progress      *savedProgress `json:",omitempty"`
	Guided        bool
	Quay          *quayMemory `json:",omitempty"`
	Fleet         tradeSloop
	Crossing      *shoreRun    `json:",omitempty"`
	Prizes        []*prizeShip `json:",omitempty"`
	Tavern        *beachTavern `json:",omitempty"`
	OldShip       oldShip      `json:",omitzero"`
	FlagName      string       `json:",omitempty"`
	Home          homePort
	Flagship      ship.Ship
	ShipIDs       ship.Counter
	Stores        *upkeep
	Company       *shipCompany
	Version       int
	Seed          uint64
	Purse         int
	// Careers follow the rules of the build. Files before format 3 kept a
	// copy of the old ones, and only the starting purse still matters.
	Economy                  *struct{ StartingGold, TicksPerDay int } `json:",omitempty"`
	Tick                     int
	WindSource, TraderSource []byte
	Wind                     common.Facing
	Strength                 int
	Player                   entities.Navigation
	Survey                   []byte
	Wrecks                   map[string]bool
	Lights                   []string
	Treasure                 map[string]bool
	Explored                 []string
	Trip                     expedition
	Hideout                  hideout
	Turned                   bool
	Helm                     manualHelm
	LastTurn                 int
	ShiftTick                int
	OldWind                  common.Facing
	Alongside, Hailed        string
	Traders                  []npc.Passage
	MarketGoods              int // Zero in careers with only rum, powder and cloth.
	Markets                  map[string]economy.Manifest
	Harbours                 map[string]town.Harbour `json:",omitempty"`
	Gold                     int
	Banked                   int            `json:",omitempty"`
	Parcel                   economy.Parcel `json:",omitzero"`
	Cargo                    economy.Manifest
	Stolen                   economy.Manifest `json:",omitzero"`
	Coasting                 coastingRun      `json:",omitzero"`
	FreightNotice            string           `json:",omitempty"`
	Mark                     tavern.Rumor
	Course                   shipCourse
	WaitPort                 string `json:",omitempty"`
	RetryDue                 int    `json:",omitempty"`
	Watch                    watchSettings
	Pursuit                  pursuit
	Rest                     rest `json:",omitzero"`
	Notoriety                int
	Relations                standings
	Commission               string
	Papers                   papers
	Patents                  [5]patent
	Bounty                   bounty
	Cutter                   *entities.Navigation
	ChaseTicks               int
	PatrolFlag               string
	ChaseHome                string       `json:",omitempty"`
	ChaseFoe                 string       `json:",omitempty"`
	Hunt                     *huntSave    `json:",omitempty"`
	Post                     *postAccount `json:",omitempty"`
	LegacyLetter             bool         `json:",omitempty"`
	Letter                   string
	Steps                    int
	ContractDue              int
	LetterReward             int
	LetterBroker             int
	LetterGuard              int `json:",omitempty"`
	LetterGuardLost          int `json:",omitempty"`
	LetterBonus              int `json:",omitempty"`
	History                  []logEntry
	Scene                    *scene           `json:",omitempty"`
	Told                     map[string][]int `json:",omitempty"`
	LastVoyage               lastVoyage       `json:",omitzero"`
}

func (gs *GameState) snapshot() voyageSave {
	wind, _ := gs.windSource.MarshalBinary()
	traders, _ := gs.traderSource.MarshalBinary()
	fleet := gs.fleet
	fleet.Route = slices.Clone(fleet.Route)
	company := gs.company
	company.Memorial = slices.Clone(company.Memorial)
	company.Officers = slices.Clone(company.Officers)
	company.Ashore = slices.Clone(company.Ashore)
	company.PrizeCaptains = slices.Clone(company.PrizeCaptains)
	company.book = company.book.Clone()
	stores := gs.stores
	progress := gs.progress
	progress.SalePorts = slices.Clone(progress.SalePorts)
	progress.Fame = progress.Fame.clone()
	progress.Fame.Kept = true
	progress.Fame.dropLost(&gs.hold.Cargo)
	s := voyageSave{
		Diplomacy: gs.diplomacy,
		Siege:     gs.siege,
		Accords:   slices.Clone(gs.accords),
		Blockade:  gs.blockade,
		Pilots:    gs.pilots,
		Offices:   gs.offices.clone(), Petition: gs.petition, People: company.book, Defending: gs.defending, Mail: gs.mail.clone(), News: gs.news.Clone(), Sightings: maps.Clone(gs.sightings), Heard: maps.Clone(gs.heard),
		Pirate: gs.savePirate(), Hooks: gs.saveRoster(), Navy: gs.saveNavy(), Imports: maps.Clone(gs.imports),
		Progress: &savedProgress{careerTotals: progress, Deliveries: company.Deliveries},
		Home:     gs.home, Fleet: fleet, Crossing: gs.crossing.clone(), Prizes: clonePrizes(gs.prizes), FlagName: gs.flagName, Flagship: gs.flagship, ShipIDs: gs.shipIDs, Company: &company, Stores: &stores,
		Version: gs.world.Sea().Chart, Seed: gs.seed, ChartSeed: gs.chartSeed, StartingBerth: gs.startingBerth, Purse: gs.purse,
		Tick: gs.clock.CurrentTick(), WindSource: wind, TraderSource: traders, Wind: gs.wind.Facing, Strength: gs.wind.Strength,
		Survey: gs.survey.pack(gs.world.Sea().Side), Player: gs.player.Navigation(), Turned: gs.turnedThisTick, Helm: gs.helm, LastTurn: gs.lastTurn,
		ShiftTick: gs.shiftTick, OldWind: gs.oldWind, Alongside: gs.alongsideNpcID, Hailed: gs.lastHailedNpcID,
		MarketGoods: economy.GoodCount, Markets: make(map[string]economy.Manifest), Gold: gs.hold.Gold, Parcel: gs.hold.Cargo.Parcel, Banked: gs.banked, Debt: gs.debt, Wreckage: gs.wreckage, Sunk: slices.Clone(gs.sunk),
		Harbours: make(map[string]town.Harbour),
		Coasting: gs.coasting, Mark: gs.markedLead, Course: gs.course.clone(), Watch: gs.watch, History: slices.Clone(gs.history),
		Pursuit: gs.pursuit, Rest: gs.rest, Notoriety: gs.notoriety, Relations: gs.relations, Commission: gs.commission, Papers: gs.papers.clone(), Patents: gs.patents, Bounty: gs.bounty,
	}
	if gs.covered.active(gs) {
		s.Covered = gs.covered
	}
	if gs.dockTown == nil {
		s.FreightNotice = gs.freightReceipt
	}
	if gs.validPortWait(gs.waitPort, gs.retryDue) {
		s.WaitPort, s.RetryDue = gs.waitPort, gs.retryDue
	}
	s.Guided = gs.guided
	if gs.guided {
		quay := gs.quay
		s.Quay = &quay
	}
	if gs.inScene() && gs.scene.Kind != wordScene && gs.scene.Kind != ashoreScene && gs.scene.Kind != offerScene && gs.scene.Kind != seasonScene { // A loaded voyage starts at sea, not on the quay.
		open := gs.scene.clone()
		s.Scene = &open
	}
	s.Told = maps.Clone(gs.told)
	s.LastVoyage = gs.lastVoyage
	s.Wrecks = make(map[string]bool)
	s.Trip = gs.trip
	s.Hideout = gs.hideout
	s.Tavern, s.OldShip = gs.tavern.clone(), gs.oldShip
	s.Treasure = make(map[string]bool)
	for _, w := range gs.wrecks {
		if w.light != nil && w.light.visited {
			s.Lights = append(s.Lights, w.port)
			if c := w.light.cache; c != nil && c.marked {
				s.Treasure[w.port] = c.opened
				if c.explored {
					s.Explored = append(s.Explored, w.port)
				}
			}
		}
		if w.known || w.recovered {
			s.Wrecks[w.port] = w.recovered
		}
	}
	post := gs.post
	if gs.job.accepted {
		post.Peak = max(post.Peak, gs.letterLoad())
	}
	s.Post = &post
	if gs.job.accepted {
		s.LegacyLetter = gs.job.legacy
		s.Letter, s.Steps, s.LetterReward = gs.job.destination, gs.job.steps, gs.job.reward
		s.LetterBroker, s.LetterBonus = gs.job.broker, gs.job.bonus
		s.LetterGuard, s.LetterGuardLost = gs.job.guard, gs.job.lostGuard
		s.ContractDue = gs.job.due
	}
	for _, g := range economy.AllGoods {
		s.Cargo[g], s.Stolen[g] = gs.hold.Cargo.Amount(g), gs.hold.Cargo.Stolen(g)
	}
	for _, t := range gs.towns.GetTowns() {
		var stock economy.Manifest
		for _, g := range economy.AllGoods {
			stock[g] = t.Market().Stock(g)
		}
		s.Markets[t.GetID()] = stock
		s.Harbours[t.GetID()] = t.Harbour
	}
	for _, n := range gs.npcs.GetList() {
		s.Traders = append(s.Traders, n.Passage())
	}
	if gs.cutter != nil {
		nav := gs.cutter.Navigation()
		s.Cutter = &nav
		s.ChaseTicks = gs.cutter.ticks
		s.PatrolFlag = gs.cutter.flag
		s.ChaseHome, s.ChaseFoe = gs.cutter.home, gs.cutter.foe
	}
	s.Hunt = gs.saveHunt()
	return s
}

// Keep the remaining route. Replanning on load could pick a different passage
// if the wind or traffic changed since the navigator plotted it.
func (c shipCourse) clone() shipCourse {
	c.Points = slices.Clone(c.Points)
	c.Route = slices.Clone(c.Route)
	c.OtherShips = slices.Clone(c.OtherShips)
	return c
}

func (gs *GameState) validCourse(c shipCourse) bool {
	if !common.Inbounds(c.LegStart) {
		return false
	}
	if c.Order != "" && c.Order != "Avoid" && c.Order != "Hunt" {
		return false
	}
	if c.PortID == "" {
		if len(c.Route) != 0 || len(c.Points) > maxWaypoints || (c.Active && len(c.Points) == 0 && gs.company.helmsman() != nil) {
			return false
		}
		for _, p := range c.Points {
			if !common.Inbounds(p) || !gs.world.IsPassableByBoat(p) {
				return false
			}
		}
		return true
	}
	port := gs.towns.GetByID(c.PortID)
	if port == nil || (c.Active && gs.company.helmsman() == nil) || !gs.canPlotPort() || len(c.Points) != 0 {
		return false
	}
	if !c.Active {
		return len(c.Route) == 0
	}
	from := gs.player.GetPos()
	for _, step := range c.Route {
		if !common.Inbounds(step) || !common.IsPositionAdjacent(from, step) || !gs.world.IsPassableByBoat(step) {
			return false
		}
		from = step
	}
	return len(c.Route) > 0 && (gs.towns.AdjacentTown(from, gs.world) == port || gs.needsChannel() && gs.anchorages()[from] == port)
}

// Restore into a fresh world. No change reaches the current voyage on failure.
func (s voyageSave) restore(logger *zap.SugaredLogger) (*GameState, error) {
	sea, ok := common.SeaFor(s.Version)
	if !ok {
		return nil, errIncompatible
	}
	// Only a defeat scene can be saved without a hull.
	sunk := s.Scene != nil && s.Scene.Kind == defeatScene && s.Scene.Battle.Loss == ""
	if !s.Flagship.Valid() || (s.Flagship.H == 0) != sunk {
		return nil, errInvalidVoyage
	}
	gs := voyageChart(logger, s.Seed, sea, &s.ChartSeed)
	if gs == nil || !common.Inbounds(s.StartingBerth) || !gs.world.InOcean(s.StartingBerth) {
		return nil, errInvalidVoyage
	}
	home := gs.towns.AdjacentTown(s.StartingBerth, gs.world)
	if home == nil || (s.Quay != nil && s.Quay.Home != "" && s.Quay.Home != home.GetID()) {
		return nil, errInvalidVoyage
	}
	gs.startingBerth = s.StartingBerth
	gs.purse = s.Purse
	if e := s.Economy; e != nil {
		// Every deadline in the save was set by its own clock.
		if e.TicksPerDay != 0 && e.TicksPerDay != economy.TicksPerMonth {
			return nil, errIncompatible
		}
		gs.purse = e.StartingGold
	}
	gs.guided = s.Guided
	gs.quay.Full = s.Guided // Older saves had no short quay, so hide nothing.
	if s.Quay != nil {
		if !s.Guided || s.Quay.Seen&^allReveals != 0 || s.Quay.Home != "" && gs.towns.GetByID(s.Quay.Home) == nil {
			return nil, errInvalidVoyage
		}
		gs.quay = *s.Quay
	}
	gs.flagship, gs.heard = s.Flagship, maps.Clone(s.Heard)
	gs.stowHold()
	// Absent stores or company data keep the seeded defaults.
	if s.Stores != nil {
		u := *s.Stores
		// Prices, wages and limits can change between builds. Check that a value
		// makes sense, not that today's rules would have produced it.
		if u.Kits < 0 || u.Repairs > repairHold {
			return nil, errInvalidVoyage
		}
		if u.Portions < 0 || u.Food < 0 || u.Morale < 0 || u.Morale > 100 || u.Arrears < 0 {
			return nil, errInvalidVoyage
		}
		if !slices.Contains(provisionOrders[:], u.Provision) || !slices.Contains(provisionLimits[:], u.Limit) {
			return nil, errInvalidVoyage
		}
		gs.stores = u
	}
	if s.Company != nil {
		s.Company.hull, s.Company.prizeHands, s.Company.ports = s.Flagship.Hull, savedPrizeHands(s.Prizes), sea.Ports
		if !s.Company.valid() {
			return nil, errInvalidVoyage
		}
		gs.company = *s.Company
		gs.company.Memorial = slices.Clone(s.Company.Memorial)
		gs.company.Officers = slices.Clone(s.Company.Officers)
		gs.company.Ashore = slices.Clone(s.Company.Ashore)
		gs.company.PrizeCaptains = slices.Clone(s.Company.PrizeCaptains)
		for _, e := range gs.company.Memorial {
			if e.Tick < 0 || e.Tick > s.Tick {
				return nil, errInvalidVoyage
			}
		}
		gs.memorialIndex = max(0, len(gs.company.Memorial)-1)
	}
	if s.Gold < 0 || s.Banked < 0 || s.Banked > math.MaxInt-s.Gold || !gs.wind.Restore(s.Wind, s.Strength, s.Tick) ||
		gs.windSource.UnmarshalBinary(s.WindSource) != nil || gs.traderSource.UnmarshalBinary(s.TraderSource) != nil {
		return nil, errInvalidVoyage
	}
	gs.clock = economy.ClockAt(s.Tick)
	if !gs.restoreSiege(s.Siege) || !gs.restoreAccords(s.Accords) || !gs.restoreTreaties(s.Diplomacy) {
		return nil, errInvalidVoyage
	}
	gs.hold.Gold, gs.banked = s.Gold, s.Banked
	gs.hold.Cargo.Parcel = s.Parcel
	gs.debt, gs.wreckage, gs.sunk = s.Debt, s.Wreckage, slices.Clone(s.Sunk)
	if !gs.debt.valid() || !gs.validWreckage() || !gs.validPlunder() {
		return nil, errInvalidVoyage
	}
	if !validStolen(s.Stolen, s.Cargo) {
		return nil, errInvalidVoyage
	}
	for g, n := range s.Cargo {
		if n < 0 {
			return nil, errInvalidVoyage
		}
		// A smaller hold keeps what's aboard and takes no more.
		gs.hold.Cargo.Set(economy.Good(g), n)
		gs.hold.Cargo.SetStolen(economy.Good(g), s.Stolen[g])
	}
	towns := gs.towns.GetTowns()
	if s.MarketGoods == 0 {
		s.MarketGoods = int(economy.GoodProvisions)
	}
	if s.Harbours != nil && len(s.Harbours) != len(towns) || len(s.Markets) != len(towns) || s.MarketGoods != int(economy.GoodProvisions) && s.MarketGoods != economy.GoodCount {
		return nil, errInvalidVoyage
	}
	for i := range towns {
		stock, ok := s.Markets[towns[i].GetID()]
		if !ok {
			return nil, errInvalidVoyage
		}
		if s.Harbours == nil {
			// Earlier careers have stock but no record of how it arrived.
			towns[i].Harbour.Opening = stock[towns[i].Industry().Demand]
			towns[i].Harbour.ExportOpening = stock[towns[i].Industry().Product]
		} else {
			h, ok := s.Harbours[towns[i].GetID()]
			if !ok || !h.Valid() || !h.Facilities.Valid(towns[i].Deep()) {
				return nil, errInvalidVoyage
			}
			// Earlier harbour books lacked an export baseline. Start
			// with what is on hand, without credit for past departures.
			if h.ExportOpening == 0 {
				h.ExportOpening = stock[towns[i].Industry().Product]
			}
			h.Facilities = h.Current(towns[i].Deep())
			towns[i].Harbour = h
		}
		// Keep the seeded stock of goods that did not exist in this career.
		for g, n := range stock[:s.MarketGoods] {
			if n < 0 {
				return nil, errInvalidVoyage
			}
			towns[i].Market().SetStock(economy.Good(g), n, gs.economyCfg)
		}
	}
	validPosition := func(p common.Coordinates) bool { return common.Inbounds(p) && gs.world.IsPassableByBoat(p) }
	if !gs.restoreShips(s, validPosition) {
		return nil, errInvalidVoyage
	}
	occupied := gs.buildOccupancy()
	if !gs.restorePirates(s.Pirate, s.Hooks) {
		return nil, errInvalidVoyage
	}
	if len(occupied) != 1+len(s.Traders) {
		return nil, errInvalidVoyage
	}
	for _, p := range gs.pirates {
		occupied[common.CoordToKey(p.Ship.GetPos())] = p.Ship.GetID()
	}
	for _, id := range []string{s.Alongside, s.Hailed} {
		if id != "" && gs.npcs.GetByID(id) == nil {
			return nil, errInvalidVoyage
		}
	}
	// A reversal can offset the unfinished interval by twice its length.
	maxOffset := .5 + 2*s.Player.Progress + 1e-9
	if s.Helm.Rudder < -16 || s.Helm.Rudder > 16 || s.Helm.Fine < -2 || s.Helm.Fine >= 2 || s.Helm.ErrorX < -maxOffset || s.Helm.ErrorX > maxOffset || s.Helm.ErrorY < -maxOffset || s.Helm.ErrorY > maxOffset {
		return nil, errInvalidVoyage
	}
	if s.ShiftTick < 0 || s.ShiftTick > s.Tick || s.OldWind < common.FacingN || s.OldWind > common.FacingNW || s.Course.Waiting < 0 || s.Course.Waiting >= passageWait {
		return nil, errInvalidVoyage
	}
	gs.shiftTick, gs.oldWind = s.ShiftTick, s.OldWind
	gs.helm, gs.lastTurn = s.Helm, s.LastTurn
	gs.turnedThisTick, gs.alongsideNpcID, gs.lastHailedNpcID = s.Turned, s.Alongside, s.Hailed
	if s.Mark.HeardAt < -economy.TicksPerMonth || s.Mark.HeardAt > s.Tick || (s.Mark.TownID != "" && gs.towns.GetByID(s.Mark.TownID) == nil) {
		return nil, errInvalidVoyage
	}
	if s.Notoriety < 0 || s.Notoriety > 100 || !s.Relations.valid(s.Tick, economy.TicksPerMonth) {
		return nil, errInvalidVoyage
	}
	gs.notoriety = s.Notoriety
	gs.relations = s.Relations
	gs.offices = s.Offices.clone()
	gs.petition = s.Petition
	if !gs.validOffices() || !gs.validPetition() {
		return nil, errInvalidVoyage
	}
	if s.Commission != "" && (rivalFlag(s.Commission) == "") {
		return nil, errInvalidVoyage
	}
	gs.commission = s.Commission
	gs.papers = s.Papers.clone()
	gs.patents = s.Patents
	gs.home = s.Home
	if !gs.validHome() {
		return nil, errInvalidVoyage
	}
	gs.crossing = s.Crossing.clone()
	if !gs.restorePrizes(s.Prizes, s.FlagName) || !gs.validParcels() || !gs.validRun() {
		return nil, errInvalidVoyage
	}
	if gs.tavern, gs.oldShip = s.Tavern.clone(), s.OldShip; !gs.validTavern() {
		return nil, errInvalidVoyage
	}
	gs.fleet = s.Fleet
	gs.fleet.Route = slices.Clone(s.Fleet.Route)
	if !gs.validFleet() || !gs.validPrizeCaptains() || !gs.validAshore() || !gs.validFormer() || !gs.validBounty(s.Bounty) {
		return nil, errInvalidVoyage
	}
	gs.bounty = s.Bounty
	gs.cancelTruceBounty() // Voyages saved before treaties may have a wartime posting.
	switch idx := factionIndex(s.PatrolFlag); {
	case s.Cutter == nil:
		if s.ChaseTicks != 0 || s.PatrolFlag != "" || s.ChaseHome != "" || s.ChaseFoe != "" {
			return nil, errInvalidVoyage
		}
	case s.PatrolFlag == "":
		// Customs used to chase you at sea. A save from then lets you go.
	default:
		nav := *s.Cutter
		limit := chaseLimit
		if s.ChaseHome != "" {
			limit = homeLimit
			if gs.towns.GetByID(s.ChaseHome) == nil {
				return nil, errInvalidVoyage
			}
		}
		if s.ChaseTicks < 0 || s.ChaseTicks >= limit || !validPosition(nav.Position) || occupied.IsOccupied(nav.Position, cutterID) || nav.Progress >= 1 || nav.Speed > 1 || nav.Sail != sailing.SailFull ||
			idx < 0 || s.ChaseHome == "" && !gs.relations[idx].Patrolled || gs.fleet.AtSea && gs.fleet.Position == nav.Position {
			return nil, errInvalidVoyage
		}
		gs.cutter = newPatrol(nav.Position, common.Flags[idx])
		gs.cutter.ticks, gs.cutter.home = s.ChaseTicks, s.ChaseHome
		if !gs.cutter.RestoreNavigation(nav) || !gs.restorePatrolFoe(s.ChaseFoe) {
			return nil, errInvalidVoyage
		}
	}
	for id, count := range s.Imports {
		if gs.towns.GetByID(id) == nil || count <= 0 {
			return nil, errInvalidVoyage
		}
	}
	gs.imports = maps.Clone(s.Imports)
	if s.Covered != (escortLeg{}) && !s.Covered.active(gs) {
		return nil, errInvalidVoyage
	}
	gs.covered = s.Covered
	if !gs.restoreHunt(s.Hunt) {
		return nil, errInvalidVoyage
	}
	if !gs.restoreNavy(s.Navy) {
		return nil, errInvalidVoyage
	}
	if gs.company.oldDuty != "" && gs.company.helmsman() == nil {
		s.Pursuit.Mode = 0 // An older watch gave the chase to a helmsman without a post here.
	}
	gs.pursuit, gs.rest = s.Pursuit, s.Rest
	if s.Pursuit.Mode > shadow || s.Pursuit.Mode != 0 && (s.Pursuit.ID == "" || s.Course.Active || gs.company.helmsman() == nil) {
		return nil, errInvalidVoyage
	}
	if !gs.restoreBlockade(s.Blockade) || !gs.restoreEscort(s.Scene) {
		return nil, errInvalidVoyage
	}
	if ship := gs.npcs.GetByID(gs.pursuit.ID); ship != nil && !gs.pursuit.Fighting && !gs.canExamine(ship.GetPos()) {
		gs.pursuit = pursuit{} // Saved when anything on screen could be followed, however far.
	}
	if (gs.pursuit.ID != "" && gs.quarry() == nil) || gs.pursuit.Trend < -1 || gs.pursuit.Trend > 1 {
		return nil, errInvalidVoyage
	}
	// Earlier freight saves marked the first sale only by its payment.
	if s.Coasting.Received > 0 {
		s.Coasting.FirstSold = true
	}
	if !gs.validCoastingRun(s.Coasting) || len(s.FreightNotice) > 256 || s.FreightNotice != "" && s.Coasting.First.Units != 0 {
		return nil, errInvalidVoyage
	}
	gs.coasting = s.Coasting
	gs.markedLead = s.Mark
	gs.freightReceipt = s.FreightNotice
	if !gs.restorePost(&s) {
		return nil, errInvalidVoyage
	}
	// Read the complete log once for older careers, before trimming it.
	gs.company.Deliveries = 0
	for _, e := range s.History {
		if e.Tick < 0 || e.Tick > s.Tick || (e.PortID != "" && gs.towns.GetByID(e.PortID) == nil) || (e.Event == tookLetter && gs.towns.GetByID(e.Destination) == nil) {
			return nil, errInvalidVoyage
		}
		if s.Progress == nil {
			gs.progress.trade(e)
			if e.Event == paidLetter {
				gs.company.Deliveries++
			}
		}
	}
	if p := s.Progress; p != nil {
		if p.LastDeed < 0 || p.Deliveries < 0 || p.Smuggled < 0 {
			return nil, errInvalidVoyage
		}
		for i, id := range p.SalePorts {
			if gs.towns.GetByID(id) == nil || slices.Contains(p.SalePorts[:i], id) {
				return nil, errInvalidVoyage
			}
		}
		gs.company.Deliveries = p.Deliveries
		gs.progress = p.careerTotals
		gs.progress.SalePorts = slices.Clone(p.SalePorts)
		gs.progress.Fame = p.Fame.clone()
	}
	if !gs.restoreNews(s.News, s.Sightings) || !gs.restoreMail(s.Mail) || !gs.restoreProfiles() || !gs.restorePeople(s.People, s.Defending) {
		return nil, errInvalidVoyage
	}
	gs.settleOrders(&s)
	// Captain navigation depends on restored service.
	if gs.company.CaptainPlots && !gs.company.captainCanPlot() {
		return nil, errInvalidVoyage
	}
	if !gs.validCourse(s.Course) || !s.Watch.valid() {
		return nil, errInvalidVoyage
	}
	gs.course = s.Course.clone()
	gs.history = slices.Clone(s.History[max(0, len(s.History)-maxLogEntries):])
	gs.checkCargoPlan()
	if !gs.restoreBattle() {
		return nil, errInvalidVoyage
	}
	if s.Scene != nil {
		gs.scene = s.Scene.clone()
	}
	gs.told = maps.Clone(s.Told)
	if gs.pirate != nil && gs.pirate.Mode == "hail" && (gs.inScene() || gs.fighting() || gs.resting() || gs.course.Active) {
		return nil, errInvalidVoyage
	}
	gs.lastVoyage = s.LastVoyage
	gs.pilots = s.Pilots
	if !gs.validPilots() || !gs.validPapers() || !gs.validPatents() || !gs.validLastVoyage() || !gs.validScene() {
		return nil, errInvalidVoyage
	}
	gs.watch = s.Watch
	restoredWrecks := 0
	restoredLights := 0
	restoredTreasure := 0
	explored := 0
	for i := range gs.wrecks {
		w := &gs.wrecks[i]
		if w.light != nil && slices.Contains(s.Lights, w.port) {
			w.light.visited = true
			restoredLights++
			if opened, ok := s.Treasure[w.port]; ok && w.light.cache != nil {
				w.light.cache.marked, w.light.cache.opened = true, opened
				restoredTreasure++
				if opened && slices.Contains(s.Explored, w.port) {
					w.light.cache.explored = true
					explored++
				}
			}
		}
		if recovered, ok := s.Wrecks[w.port]; ok {
			w.known, w.recovered = true, recovered
			restoredWrecks++
		}
	}
	if explored != len(s.Explored) || restoredTreasure != len(s.Treasure) || restoredLights != len(s.Lights) || restoredWrecks != len(s.Wrecks) {
		return nil, errInvalidVoyage
	}
	gs.hideout = s.Hideout
	if !gs.validHideout() || s.Trip.Route == hideoutTrail && gs.hideout.established() {
		return nil, errInvalidVoyage
	}
	if t := s.Trip; t != (expedition{}) {
		if t.Route < 0 || t.Route >= len(trails) || t.Due < s.Tick || gs.landing() == nil {
			return nil, errInvalidVoyage
		}
		gs.trip = t
	}
	if s.Survey != nil && !gs.survey.unpack(sea.Side, s.Survey) {
		return nil, errInvalidVoyage
	}
	if gs.fleet.Mapped > gs.survey.squares() {
		return nil, errInvalidVoyage
	}
	gs.surveyAround(gs.player.GetPos())
	if !gs.validPortWait(s.WaitPort, s.RetryDue) {
		return nil, errInvalidVoyage
	}
	gs.waitPort, gs.retryDue = s.WaitPort, s.RetryDue
	if gs.scene.Kind == pilotScene {
		// Resume the audience without repeating arrival payments or orders.
		gs.dockTown = gs.decidedGate()
		gs.postBuyers()
		if !gs.job.accepted {
			gs.previewRoutes(coralGate)
			gs.selectOffer()
		}
		gs.contrabandOpen = gs.smugglerIn()
		gs.envoyPort = gs.envoyDestination()
		gs.dockFocus = dockPagePilots
		gs.openDockPage(dockPageMenu)
	}
	gs.paused = true
	if s.Hooks == nil {
		gs.launchPirates()
	}
	if !gs.restoreFame(s.metCaptains(gs.company.Command.ID)) {
		return nil, errInvalidVoyage
	}
	return gs, nil
}
