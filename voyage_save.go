package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/entities"
	"pirate-wars/cmd/npc"
	"pirate-wars/cmd/sailing"
	"pirate-wars/cmd/tavern"

	"go.uber.org/zap"
)

// Bump this when the seed generates different terrain, ports or routes.
const voyageVersion = 2

var errInvalidVoyage = errors.New("damaged voyage")
var errIncompatible = errors.New("different chart version")
var errSailingConfig = errors.New("different sailing settings")
var errCustomClock = errors.New("different length of day")
var errEconomyConfig = errors.New("different economy settings")

type voyageSave struct {
	Guided                   bool
	Fleet                    tradeSloop
	Home                     homePort
	Damage                   int
	Stores                   *upkeep
	Company                  *shipCompany
	Version                  int
	Seed                     uint64
	Sailing                  sailing.Config
	Economy                  economy.Config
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
	Markets                  map[string][3]int
	Gold                     int
	Cargo                    [3]int
	FineSails                bool
	Mark                     tavern.Rumor
	Course                   shipCourse
	Watch                    watchSettings
	Pursuit                  pursuit
	Notoriety                int
	Relations                standings
	Commission               string
	Bounty                   bounty
	Cutter                   *entities.Navigation
	ChaseTicks               int
	PatrolFlag               string
	Letter                   string
	Steps                    int
	ContractDue              int
	LetterReward             int
	LetterBroker             int
	History                  []logEntry
	Scene                    *scene           `json:",omitempty"`
	Told                     map[string][]int `json:",omitempty"`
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
	stores := gs.stores
	s := voyageSave{
		Home: gs.home, Fleet: fleet, Damage: gs.damage, Company: &company, Stores: &stores,
		Version: voyageVersion, Seed: gs.seed, Sailing: gs.sailingCfg, Economy: gs.economyCfg,
		Tick: gs.clock.CurrentTick(), WindSource: wind, TraderSource: traders, Wind: gs.wind.Facing, Strength: gs.wind.Strength,
		Survey: slices.Clone(gs.survey[:]), Player: gs.player.Navigation(), Turned: gs.turnedThisTick, Helm: gs.helm, LastTurn: gs.lastTurn,
		ShiftTick: gs.shiftTick, OldWind: gs.oldWind, Alongside: gs.alongsideNpcID, Hailed: gs.lastHailedNpcID,
		Markets: make(map[string][3]int), Gold: gs.hold.Gold, FineSails: gs.hold.FineSailsPurchased,
		Mark: gs.markedLead, Course: gs.course.clone(), Watch: gs.watch, History: gs.history,
		Pursuit: gs.pursuit, Notoriety: gs.notoriety, Relations: gs.relations, Commission: gs.commission, Bounty: gs.bounty,
	}
	s.Guided = gs.guided
	if gs.inScene() {
		open := gs.scene.clone()
		s.Scene = &open
	}
	s.Told = maps.Clone(gs.told)
	s.Wrecks = make(map[string]bool)
	s.Trip = gs.trip
	s.Hideout = gs.hideout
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
	if gs.job.accepted {
		s.Letter, s.Steps, s.LetterReward = gs.job.destination, gs.job.steps, gs.job.reward
		s.LetterBroker = gs.job.broker
		s.ContractDue = gs.job.due
	}
	for _, g := range economy.AllGoods {
		s.Cargo[g] = gs.hold.Cargo.Amount(g)
	}
	for _, t := range gs.towns.GetTowns() {
		var stock [3]int
		for _, g := range economy.AllGoods {
			stock[g] = t.Market().Stock(g)
		}
		s.Markets[t.GetID()] = stock
	}
	for _, n := range gs.npcs.GetList() {
		s.Traders = append(s.Traders, n.Passage())
	}
	if gs.cutter != nil {
		nav := gs.cutter.Navigation()
		s.Cutter = &nav
		s.ChaseTicks = gs.cutter.ticks
		s.PatrolFlag = gs.cutter.flag
	}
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
	return len(c.Route) > 0 && gs.towns.AdjacentTown(from, gs.world) == port
}

// Restore into a fresh world. No change reaches the current voyage on failure.
func (s voyageSave) restore(logger *zap.SugaredLogger) (*GameState, error) {
	if s.Version != voyageVersion {
		return nil, errIncompatible
	}
	// Only a defeat scene can be saved without a hull.
	sunk := s.Scene != nil && s.Scene.Kind == defeatScene
	if s.Damage < 0 || s.Damage > maxDamage || (s.Damage == maxDamage) != sunk {
		return nil, errInvalidVoyage
	}
	gs := newVoyage(logger, s.Seed)
	// Check the settings before interpreting payroll days or crew limits.
	// Every deadline in the save was set by its own clock. Early calendar
	// builds left the field out and always used the current one.
	if s.Economy.TicksPerDay == 0 {
		s.Economy.TicksPerDay = economy.TicksPerMonth
	}
	if s.Economy.TicksPerDay != economy.TicksPerMonth {
		return nil, errCustomClock
	}
	if s.Economy != gs.economyCfg {
		return nil, errEconomyConfig
	}
	if s.FineSails {
		gs.sailingCfg.HullSpeed += gs.economyCfg.SailUpgradeHullBonus
	}
	if s.Sailing != gs.sailingCfg {
		return nil, errSailingConfig
	}
	gs.guided = s.Guided
	gs.damage = s.Damage
	// Absent stores or company data keep the seeded defaults.
	if s.Stores != nil {
		u := *s.Stores
		if u.Kits < 0 || u.Kits > maxKits || u.Repairs > repairHold {
			return nil, errInvalidVoyage
		}
		// Debt preserves each missed payroll, including older flat-rate saves.
		paydays := s.Tick / economy.TicksPerMonth / 2
		if u.Portions < 0 || u.Portions > rationPortions+2 || u.Food < 0 || u.Food > maxFood || u.Morale < 0 || u.Morale > 100 || u.Arrears < 0 || u.Arrears > paydays*crewPay(maxHands) {
			return nil, errInvalidVoyage
		}
		if !slices.Contains(provisionOrders[:], u.Provision) || !slices.Contains(provisionLimits[:], u.Limit) {
			return nil, errInvalidVoyage
		}
		gs.stores = u
	}
	if s.Company != nil {
		if !s.Company.valid() {
			return nil, errInvalidVoyage
		}
		gs.company = *s.Company
		gs.company.Memorial = slices.Clone(s.Company.Memorial)
		gs.company.Officers = slices.Clone(s.Company.Officers)
		gs.company.Ashore = slices.Clone(s.Company.Ashore)
		for _, e := range gs.company.Memorial {
			if e.Tick < economy.TicksPerMonth || e.Tick > s.Tick {
				return nil, errInvalidVoyage
			}
		}
		gs.memorialIndex = max(0, len(gs.company.Memorial)-1)
	}
	if s.Gold < 0 || !gs.wind.Restore(s.Wind, s.Strength, s.Tick) ||
		gs.windSource.UnmarshalBinary(s.WindSource) != nil || gs.traderSource.UnmarshalBinary(s.TraderSource) != nil {
		return nil, errInvalidVoyage
	}
	gs.clock = economy.ClockAt(s.Tick)
	gs.hold.Gold, gs.hold.FineSailsPurchased = s.Gold, s.FineSails
	for g, n := range s.Cargo {
		if gs.hold.Cargo.Add(economy.Good(g), n) != n {
			return nil, errInvalidVoyage
		}
	}
	towns := gs.towns.GetTowns()
	if len(s.Markets) != len(towns) {
		return nil, errInvalidVoyage
	}
	for i := range towns {
		stock, ok := s.Markets[towns[i].GetID()]
		if !ok {
			return nil, errInvalidVoyage
		}
		for g, n := range stock {
			if n < 0 {
				return nil, errInvalidVoyage
			}
			towns[i].Market().SetStock(economy.Good(g), n, s.Economy)
		}
	}
	validPosition := func(p common.Coordinates) bool { return common.Inbounds(p) && gs.world.IsPassableByBoat(p) }
	ships := gs.npcs.GetList()
	if len(s.Traders) != len(ships) || !validPosition(s.Player.Position) || !gs.player.RestoreNavigation(s.Player) {
		return nil, errInvalidVoyage
	}
	for i, p := range s.Traders {
		// Restore command before the memories belonging to that captain.
		if f := gs.company.Former; f.Ship != "" && f.Ship == ships[i].GetID() {
			ships[i].AppointCaptain(f.Hero.Name)
		}
		if p.SparedBy != 0 && !gs.company.knownCaptain(p.SparedBy-1) {
			return nil, errInvalidVoyage
		}
		if !validPosition(p.Ship.Position) || !ships[i].RestorePassage(p) {
			return nil, errInvalidVoyage
		}
	}
	occupied := gs.buildOccupancy()
	if len(occupied) != 1+len(ships) {
		return nil, errInvalidVoyage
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
	if s.ShiftTick < 0 || s.ShiftTick > s.Tick || s.OldWind < common.FacingN || s.OldWind > common.FacingNW || s.Course.Waiting < 0 || s.Course.Waiting >= trafficWait {
		return nil, errInvalidVoyage
	}
	gs.shiftTick, gs.oldWind = s.ShiftTick, s.OldWind
	gs.helm, gs.lastTurn = s.Helm, s.LastTurn
	gs.turnedThisTick, gs.alongsideNpcID, gs.lastHailedNpcID = s.Turned, s.Alongside, s.Hailed
	if s.Mark.HeardAt < 0 || s.Mark.HeardAt > s.Tick || (s.Mark.TownID != "" && gs.towns.GetByID(s.Mark.TownID) == nil) {
		return nil, errInvalidVoyage
	}
	if s.Notoriety < 0 || !s.Relations.valid(s.Tick, economy.TicksPerMonth) {
		return nil, errInvalidVoyage
	}
	gs.notoriety = s.Notoriety
	gs.relations = s.Relations
	if s.Commission != "" && (rivalFlag(s.Commission) == "" || gs.standing(s.Commission).Score < 0) {
		return nil, errInvalidVoyage
	}
	gs.commission = s.Commission
	gs.home = s.Home
	if !gs.validHome() {
		return nil, errInvalidVoyage
	}
	gs.fleet = s.Fleet
	gs.fleet.Route = slices.Clone(s.Fleet.Route)
	if !gs.validFleet() || !gs.validAshore() || !gs.validFormer() || !gs.validBounty(s.Bounty) {
		return nil, errInvalidVoyage
	}
	gs.bounty = s.Bounty
	gs.cancelTruceBounty() // Voyages saved before treaties may have a wartime posting.
	if s.Cutter != nil {
		nav := *s.Cutter
		if s.ChaseTicks < 0 || s.ChaseTicks >= chaseLimit || !validPosition(nav.Position) || occupied.IsOccupied(nav.Position, cutterID) || nav.Progress >= 1 || nav.Speed > 1 || nav.Sail != sailing.SailFull {
			return nil, errInvalidVoyage
		}
		if s.PatrolFlag != "" {
			idx := factionIndex(s.PatrolFlag)
			if idx < 0 || !gs.relations[idx].Patrolled {
				return nil, errInvalidVoyage
			}
			gs.cutter = newPatrol(nav.Position, common.Flags[idx])
		} else {
			if s.Notoriety < notorietyStep {
				return nil, errInvalidVoyage
			}
			gs.cutter = newCutter(nav.Position)
		}
		if gs.fleet.AtSea && gs.fleet.Position == nav.Position {
			return nil, errInvalidVoyage
		}
		gs.cutter.ticks = s.ChaseTicks
		if !gs.cutter.RestoreNavigation(nav) {
			return nil, errInvalidVoyage
		}
	} else if s.ChaseTicks != 0 || s.PatrolFlag != "" {
		return nil, errInvalidVoyage
	}
	if gs.company.oldDuty != "" && gs.company.helmsman() == nil {
		s.Pursuit.Mode = 0 // An older watch gave the chase to a helmsman without a post here.
	}
	gs.pursuit = s.Pursuit
	if s.Pursuit.Mode > shadow || s.Pursuit.Mode != 0 && (s.Pursuit.ID == "" || s.Course.Active || gs.company.helmsman() == nil) {
		return nil, errInvalidVoyage
	}
	if (gs.pursuit.ID != "" && gs.quarry() == nil) || gs.pursuit.Trend < -1 || gs.pursuit.Trend > 1 {
		return nil, errInvalidVoyage
	}
	gs.markedLead = s.Mark
	if s.Letter != "" {
		if gs.towns.GetByID(s.Letter) == nil || s.Steps <= 0 {
			return nil, errInvalidVoyage
		}
		gs.job = gs.newLetter(s.Letter, s.Steps, gs.company.oldDuty)
		// Older saves locked the signing officer in place until delivery.
		if s.LetterReward != 0 {
			gross := letterQuote(s.Letter, s.Steps, navigator, 0).reward
			gs.job.broker = s.LetterBroker
			// Every roster exit must retain the signer’s share to validate the agreed pay.
			if s.LetterBroker != 0 {
				share := 0
				if broker := gs.letterBroker(); broker != nil {
					share = broker.Share
				} else if gs.company.Command.ID == s.LetterBroker {
					share = gs.company.Command.Share
				} else {
					for _, e := range gs.company.Memorial {
						if e.Home+1 == s.LetterBroker {
							share = e.Share
							break
						}
					}
				}
				if share < 1 || share > maxOfficerShare {
					return nil, errInvalidVoyage
				}
				gross -= share
			}
			if s.LetterReward != gross {
				return nil, errInvalidVoyage
			}
			gs.job.reward = s.LetterReward
		}
		gs.job.accepted = true
	}
	if s.ContractDue != 0 {
		if !gs.job.accepted || s.ContractDue < gs.contractTerm() || s.ContractDue-gs.contractTerm() > s.Tick {
			return nil, errInvalidVoyage
		}
		gs.job.due = s.ContractDue
	}
	// Older saves recorded deliveries only in the log.
	gs.company.Deliveries = 0
	for _, e := range s.History {
		if e.Event == paidLetter {
			gs.company.Deliveries++
		}
		if e.Tick < 0 || e.Tick > s.Tick || (e.PortID != "" && gs.towns.GetByID(e.PortID) == nil) || (e.Event == tookLetter && gs.towns.GetByID(e.Destination) == nil) {
			return nil, errInvalidVoyage
		}
	}
	if !gs.restoreProfiles() {
		return nil, errInvalidVoyage
	}
	gs.settleOrders(&s)
	// Captain navigation depends on XP reconstructed from the log.
	if gs.company.CaptainPlots && !gs.company.captainCanPlot() {
		return nil, errInvalidVoyage
	}
	if !gs.validCourse(s.Course) || !s.Watch.valid() {
		return nil, errInvalidVoyage
	}
	gs.course = s.Course.clone()
	if !gs.validBattle() {
		return nil, errInvalidVoyage
	}
	if s.Scene != nil {
		gs.scene = s.Scene.clone()
	}
	gs.told = maps.Clone(s.Told)
	if !gs.validScene() {
		return nil, errInvalidVoyage
	}
	gs.watch = s.Watch
	gs.history = s.History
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
		if t.Route < 0 || t.Route >= len(trails) || t.Due <= s.Tick || t.Due > gs.trailDue(t.Route) || gs.landing() == nil {
			return nil, errInvalidVoyage
		}
		gs.trip = t
	}
	if s.Survey != nil {
		if len(s.Survey) != len(gs.survey) {
			return nil, errInvalidVoyage
		}
		for i, b := range s.Survey {
			gs.survey[i] |= b
		}
	}
	if gs.fleet.Mapped > gs.survey.squares() {
		return nil, errInvalidVoyage
	}
	gs.surveyAround(gs.player.GetPos())
	gs.paused = true
	return gs, nil
}

func (gs *GameState) saveVoyage(path string) error {
	data, err := json.Marshal(gs.snapshot())
	if err != nil {
		return err
	}
	digest := sha256.Sum256(data)
	return writeAtomic(path, append(digest[:], data...))
}

func writeAtomic(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+"-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func (gs *GameState) loadVoyage(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if len(data) < sha256.Size || sha256.Sum256(data[sha256.Size:]) != [sha256.Size]byte(data[:sha256.Size]) {
		return errInvalidVoyage
	}
	var s voyageSave
	if json.Unmarshal(data[sha256.Size:], &s) != nil {
		return errInvalidVoyage
	}
	candidate, err := s.restore(gs.logger)
	if err != nil {
		return err
	}
	gs.replaceVoyage(candidate)
	return nil
}
