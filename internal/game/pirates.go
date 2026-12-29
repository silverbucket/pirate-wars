package game

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/town"
)

// Pirates share the sea, one to each stretch of water. The small sea has the
// first three and the wide sea all five.
const (
	busiestLane = iota
	farWaters   // Near the ports furthest from home.
	secondLane
	secondFar
	thirdLane

	quietTime = 6 * economy.TicksPerMonth // Peace after a pirate is beaten.
	shortCrew = 10                        // Hands below this look like easy prey.
)

// A pirate's way of doing business. The empty way is Crane's.
type pirateWay string

const (
	takesHalf    pirateWay = ""
	boardsOnHail pirateWay = "board"
	prefersWeak  pirateWay = "weak"
)

var pirateNames = []string{"Bess Harrow", "Tom Vane", "Mary Locke", "Jory Flint", "Nan Quill", "Ezekiel Marsh", "Anneke Rook", "Colm Rudd", "Ines Salt", "Barnaby Thorn"}

// quietWater is a stretch whose pirate was beaten. Someone takes it in time.
type quietWater struct {
	Stretch, Due int
	Beaten       string
	Ports        [2]string // Whoever comes next hunts here too.
}

type pirateRoster struct {
	Others []pirateSave
	Quiet  []quietWater
	Count  int // Every pirate who ever took a stretch.
}

func (p *pirateState) wants() string {
	switch p.Way {
	case boardsOnHail:
		return "Asks nothing. Boards on contact."
	case prefersWeak:
		return "Takes a third. Ignores you with 10 fit hands and hull and sails above 40%."
	}
	return "Takes half your cargo, or fights for it."
}

// habit says the same in full sentences, where there's room for them.
func (p *pirateState) habit() string {
	switch p.Way {
	case boardsOnHail:
		return "They ask for nothing. If they catch you, they board with fifteen hands."
	case prefersWeak:
		return "They take a third of your cargo. They leave you alone if you have 10 fit hands, and hull and sails above 40%."
	}
	return "They take half your cargo, or fight you for it."
}

// crew is how many hands they sail with and how able a captain leads them. A
// boarding party has to outmatch your crew, so a captain who boards needs more.
func (p *pirateState) crew() (hands, skill int) {
	if p.Way == boardsOnHail {
		return 15, 2
	}
	return 10, 1
}

// share is what they take of a load, from you or from a merchant.
func (p *pirateState) share(units int) int {
	if p.Way == prefersWeak {
		return max(1, units/3)
	}
	return units / 2
}

func (p *pirateState) surname() string {
	name := p.Ship.GetName()
	return name[strings.LastIndex(name, " ")+1:]
}

// tempted compares only what a lookout could count from the other deck.
func (p *pirateState) tempted(strength, own, hands int) bool {
	if p.Way == prefersWeak {
		return strength < own || hands < shortCrew
	}
	return strength <= own
}

// eachPirate gives every pirate a turn as the one in hand.
func (gs *GameState) eachPirate(do func(p *pirateState)) {
	for _, p := range slices.Clone(gs.pirates) {
		gs.pirate = p
		do(p)
	}
	gs.facePirate()
}

// facePirate keeps in hand the pirate who is after you, else the nearest in sight.
func (gs *GameState) facePirate() {
	gs.pirate = nil
	best := math.MaxInt
	for _, p := range gs.pirates {
		d := gs.rangeToPirate(p)
		if gs.player != nil && p.Target == gs.player.GetID() {
			d = -1
		}
		if d < best {
			gs.pirate, best = p, d
		}
	}
}

func (gs *GameState) pirateNamed(id string) *pirateState {
	for _, p := range gs.pirates {
		if p.Ship.GetID() == id {
			return p
		}
	}
	return nil
}

func (gs *GameState) pirateAt(at common.Coordinates) bool {
	return slices.ContainsFunc(gs.pirates, func(p *pirateState) bool { return p.Ship.GetPos() == at })
}

// hunted reports whether another pirate already has this ship in their sights.
func (gs *GameState) hunted(id string) bool {
	return slices.ContainsFunc(gs.pirates, func(p *pirateState) bool { return p != gs.pirate && p.Target == id })
}

// setPirates replaces every pirate at sea. They act in order of their stretch,
// so a reload never changes who gets to a victim first.
func (gs *GameState) setPirates(list ...*pirateState) {
	slices.SortStableFunc(list, func(a, b *pirateState) int { return a.Stretch - b.Stretch })
	gs.pirates = list
	var ships []*npc.Npc
	for _, p := range list {
		ships = append(ships, p.Ship)
	}
	gs.npcs.SetPirates(ships...)
	gs.facePirate()
}

// pirateLane picks two ports to hunt between, clear of home waters and, where
// the chart allows, of every other pirate's ports. The far waters come from
// the zones. The others follow the traders. A successor keeps the waters
// they inherit.
func (gs *GameState) pirateLane(stretch int) (from, to *town.Town) {
	taken := make(map[string]bool)
	for _, q := range gs.quiet {
		a, b := gs.towns.GetByID(q.Ports[0]), gs.towns.GetByID(q.Ports[1])
		if q.Stretch == stretch && a != nil && b != nil {
			return a, b
		}
		taken[q.Ports[0]], taken[q.Ports[1]] = true, true
	}
	routes := make(map[[2]string]int)
	for _, n := range gs.npcs.GetList() {
		p := n.Passage()
		routes[[2]string{min(p.Origin, p.Destination), max(p.Origin, p.Destination)}]++
	}
	for _, p := range gs.pirates {
		taken[p.Ports[0]], taken[p.Ports[1]] = true, true
	}
	ports := gs.towns.GetTowns()
	count := func(yes ...bool) (n int) {
		for _, b := range yes {
			if b {
				n++
			}
		}
		return n
	}
	var best [4]int
	for i := range ports {
		a := &ports[i]
		for j := range ports {
			b := &ports[j]
			if a.GetID() >= b.GetID() || gs.zoneAt(a.GetPos()) == homeWaters || gs.zoneAt(b.GetPos()) == homeWaters {
				continue
			}
			near := min(tilesApart(a.GetPos(), gs.startingBerth), tilesApart(b.GetPos(), gs.startingBerth))
			score := [4]int{-count(taken[a.GetID()], taken[b.GetID()]), 0, routes[[2]string{a.GetID(), b.GetID()}], -near}
			if stretch == farWaters || stretch == secondFar {
				score[1] = count(gs.zoneAt(a.GetPos()) == pirateWaters, gs.zoneAt(b.GetPos()) == pirateWaters)
			}
			if from == nil || slices.Compare(score[:], best[:]) > 0 {
				from, to, best = a, b, score
			}
		}
	}
	return from, to
}

// pirateHome is the nearest port that would buy stolen goods.
func (gs *GameState) pirateHome(from *town.Town) *town.Town {
	// A chart without a Pirate flag still has fences in pirate waters.
	home := from
	ports := gs.towns.GetTowns()
	for i := range ports {
		p := &ports[i]
		if p.GetFlag() == "Pirate" {
			if home.GetFlag() != "Pirate" || tilesApart(p.GetPos(), from.GetPos()) < tilesApart(home.GetPos(), from.GetPos()) {
				home = p
			}
		} else if home.GetFlag() != "Pirate" && gs.zoneAt(p.GetPos()) == pirateWaters {
			home = p
		}
	}
	return home
}

func (gs *GameState) pirateStretches() int {
	if gs.world.Sea().Ports > common.SmallSea.Ports {
		return thirdLane + 1
	}
	return secondLane + 1
}

// launchPirates fills every stretch nobody holds.
func (gs *GameState) launchPirates() {
	for stretch := range gs.pirateStretches() {
		held := slices.ContainsFunc(gs.pirates, func(p *pirateState) bool { return p.Stretch == stretch }) ||
			slices.ContainsFunc(gs.quiet, func(q quietWater) bool { return q.Stretch == stretch })
		if !held {
			gs.launchPirate(stretch)
		}
	}
}

// The opening three teach the three ways. After them anyone can take over.
func (gs *GameState) nextPirate() (string, pirateWay) {
	switch gs.pirateCount {
	case busiestLane:
		return "Silas Crane", takesHalf
	case farWaters:
		return gs.freshPirateName(), boardsOnHail
	case secondLane:
		return gs.freshPirateName(), prefersWeak
	}
	return gs.freshPirateName(), []pirateWay{takesHalf, boardsOnHail, prefersWeak}[(gs.seed/7+uint64(gs.pirateCount))%3]
}

func (gs *GameState) freshPirateName() string {
	for i := range uint64(len(pirateNames)) {
		name := pirateNames[(gs.seed+uint64(gs.pirateCount)+i)%uint64(len(pirateNames))]
		if !slices.ContainsFunc(gs.pirates, func(p *pirateState) bool { return p.Ship.GetName() == name }) {
			return name
		}
	}
	return pirateNames[0]
}

// launchPirate sails from a quay out of your sight. It reports whether one was free.
func (gs *GameState) launchPirate(stretch int) bool {
	from, to := gs.pirateLane(stretch)
	if from == nil {
		return false
	}
	occupied := gs.buildOccupancy()
	for _, ends := range [][2]*town.Town{{from, to}, {to, from}} {
		for _, tile := range ends[0].GetPositions() {
			for _, d := range common.Directions {
				at := common.AddDirection(tile, d)
				if !gs.world.InOcean(at) || occupied.IsOccupied(at, "") || gs.months.remaining == 0 && tilesApart(at, gs.player.GetPos()) <= sailRange {
					continue
				}
				name, way := gs.nextPirate()
				gs.pirateCount++
				p := &pirateState{Ship: npc.NewPirate(gs.shipIDs.Next(), name, at), Stretch: stretch, Way: way, Ports: [2]string{ends[1].GetID(), ends[0].GetID()},
					Home: gs.pirateHome(ends[0]).GetID(), Mode: "cruise", SightTick: -1, Since: gs.clock.CurrentTick()}
				gs.setPirates(append(slices.Clone(gs.pirates), p)...)
				return true
			}
		}
	}
	return false
}

// losePirate takes the one in hand off the sea and leaves their waters quiet.
func (gs *GameState) losePirate() {
	p := gs.pirate
	gs.loseMail(p.Ship.GetID())
	gs.quiet = append(gs.quiet, quietWater{Stretch: p.Stretch, Due: gs.clock.CurrentTick() + quietTime, Beaten: p.Ship.GetName(), Ports: p.Ports})
	gs.setPirates(slices.DeleteFunc(slices.Clone(gs.pirates), func(o *pirateState) bool { return o == p })...)
}

func (gs *GameState) succeedPirates() {
	for _, q := range slices.Clone(gs.quiet) {
		if gs.clock.CurrentTick() >= q.Due && gs.launchPirate(q.Stretch) {
			gs.quiet = slices.DeleteFunc(gs.quiet, func(o quietWater) bool { return o == q })
		}
	}
}

// pirateTalk is what a tavern knows without being paid for it: who took over,
// whose waters are quiet, or one pirate's habits.
func (gs *GameState) pirateTalk() (tavernGuest, bool) {
	port := func(id string) string { return gs.towns.GetByID(id).GetName() }
	g := tavernGuest{
		seat: traderSeat, icon: skullIcon, name: "Trader", hook: "Warns of a pirate", intro: "A trader checks the door before speaking",
		offer: overlayAction{label: "Nothing to take", disabled: true, disabledReason: "The trader only has news for you."},
	}
	about := func(p *pirateState) {
		g.means = []string{fmt.Sprintf("%s hunts between %s and %s.", p.Ship.GetName(), port(p.Ports[0]), port(p.Ports[1])), p.habit()}
	}
	if len(gs.pirates) > 0 {
		newest := slices.MaxFunc(gs.pirates, func(a, b *pirateState) int { return cmp.Compare(a.Since, b.Since) })
		if newest.Since > 0 && gs.clock.CurrentTick()-newest.Since < 3*economy.TicksPerMonth {
			g.hook, g.says = "Warns of a new pirate", "There’s a new captain under the hook pennant. Goes by "+newest.Ship.GetName()+"."
			about(newest)
			return g, true
		}
	}
	if len(gs.quiet) > 0 {
		q := gs.quiet[len(gs.quiet)-1]
		g.hook, g.intro, g.says = "Has good news", "A trader raises their cup", q.Beaten+" is beaten. I’ll sleep at sea again."
		g.means = []string{fmt.Sprintf("The waters between %s and %s are quiet until another pirate takes them.", port(q.Ports[0]), port(q.Ports[1]))}
		return g, true
	}
	if len(gs.pirates) == 0 {
		return g, false
	}
	here := slices.IndexFunc(gs.towns.GetTowns(), func(t town.Town) bool { return t.GetID() == gs.dockTown.GetID() })
	p := gs.pirates[max(0, here)%len(gs.pirates)]
	g.says = "Watch for the hook pennant, captain. That’s " + p.Ship.GetName() + "."
	about(p)
	return g, true
}

func (gs *GameState) saveRoster() *pirateRoster {
	r := &pirateRoster{Quiet: slices.Clone(gs.quiet), Count: gs.pirateCount}
	for _, p := range gs.pirates {
		if p.Stretch != busiestLane {
			r.Others = append(r.Others, *savedPirate(p))
		}
	}
	return r
}

// restorePirates reads Crane's stretch where older careers kept him, then the
// rest. Older careers meet the others when they load.
func (gs *GameState) restorePirates(first *pirateSave, r *pirateRoster) bool {
	if r == nil && first != nil && first.Mode == "hail" && (gs.sheltered(first.Nav.Position) || gs.sheltered(gs.player.GetPos())) {
		// Home waters became safe while this toll was being asked. Let them go.
		c := *first
		c.Mode, c.Target, c.Elapsed, c.Blind = "cruise", "", 0, 0
		if c.Cargo != (economy.Manifest{}) {
			c.Mode = "return"
		}
		first = &c
	}
	if first != nil && !first.Gone && (first.Stretch != busiestLane || !gs.restorePirate(first)) {
		return false
	}
	if r == nil {
		if first != nil {
			gs.pirateCount = 1
			if first.Gone {
				gs.quiet = []quietWater{{Stretch: busiestLane, Due: gs.clock.CurrentTick() + quietTime, Beaten: "Silas Crane"}}
			}
		}
		return true
	}
	held := map[int]bool{busiestLane: len(gs.pirates) > 0}
	for i := range r.Others {
		s := &r.Others[i]
		if s.Gone || s.Stretch <= busiestLane || s.Stretch >= gs.pirateStretches() || held[s.Stretch] || !gs.restorePirate(s) {
			return false
		}
		held[s.Stretch] = true
	}
	for _, q := range r.Quiet {
		if q.Stretch < 0 || q.Stretch >= gs.pirateStretches() || held[q.Stretch] || q.Beaten == "" || q.Ports != [2]string{} && (q.Ports[0] == q.Ports[1] || gs.towns.GetByID(q.Ports[0]) == nil || gs.towns.GetByID(q.Ports[1]) == nil) || q.Due < 0 || q.Due > gs.clock.CurrentTick()+quietTime {
			return false
		}
		held[q.Stretch] = true
	}
	hunting := 0
	for _, p := range gs.pirates {
		if p.Target == gs.player.GetID() {
			hunting++
		}
	}
	if hunting > 1 || r.Count < len(gs.pirates) {
		return false
	}
	gs.quiet, gs.pirateCount = slices.Clone(r.Quiet), r.Count
	return true
}
