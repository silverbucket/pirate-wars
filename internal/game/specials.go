package game

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"pirate-wars/internal/ship"
	"pirate-wars/internal/town"
)

// Every port outside home waters has one thing its neighbours don't.
type specialKind int

const (
	fittingYard specialKind = iota
	oldHand
	openEar
	specialKinds

	lessonPrice = 15
)

type special struct {
	Kind    specialKind
	Fitting ship.Fitting
	Teacher string
}

var teachers = [...]string{"Old Marguerite", "Blind Tobias", "Widow Achterberg", "Gaffer Pell"}

// special is what a port is known for, or nil in home waters.
func (gs *GameState) special(port string) *special {
	if gs.world == nil { // A test's bare harbour.
		return nil
	}
	if gs.specials == nil {
		gs.specials = gs.chartSpecials()
	}
	return gs.specials[port]
}

// chartSpecials deals the three kinds out evenly. It depends only on the
// chart and the seed, so a save needn't keep it.
func (gs *GameState) chartSpecials() map[string]*special {
	var ports []*town.Town
	towns := gs.towns.GetTowns()
	for i := range towns {
		if gs.zoneAt(towns[i].GetPos()) != homeWaters {
			ports = append(ports, &towns[i])
		}
	}
	kinds := spreadKinds(nearestPorts(ports), gs.seed)
	dealt := make(map[string]*special)
	var count [specialKinds]int
	for i, p := range ports {
		s := &special{Kind: kinds[i]}
		n := (count[s.Kind] + int(gs.seed%uint64(len(teachers)))) % len(teachers)
		count[s.Kind]++
		switch s.Kind {
		case fittingYard:
			s.Fitting = ship.YardFittings[n]
		case oldHand:
			s.Teacher = teachers[n]
		}
		dealt[p.GetID()] = s
	}
	return dealt
}

// nearestPorts lists the two closest neighbours of each port, by water.
func nearestPorts(ports []*town.Town) [][]int {
	near := make([][]int, len(ports))
	for i, a := range ports {
		cost := make([]int, len(ports))
		for j, b := range ports {
			if cost[j] = a.CrossingFrom(b); cost[j] == 0 || i == j {
				cost[j] = math.MaxInt
				continue
			}
			near[i] = append(near[i], j)
		}
		slices.SortStableFunc(near[i], func(x, y int) int { return cost[x] - cost[y] })
		near[i] = near[i][:min(2, len(near[i]))]
	}
	return near
}

// spreadKinds keeps closest neighbours apart first, then second closest.
func spreadKinds(near [][]int, seed uint64) []specialKind {
	each := (len(near) + int(specialKinds) - 1) / int(specialKinds)
	var best, now []specialKind
	var used [specialKinds]int
	least, tries := math.MaxInt, 0
	alike := func(i, j int) (n int) {
		for rank, other := range near[i] {
			if other == j {
				n += 100 - 99*rank
			}
		}
		return n
	}
	var deal func(score int)
	deal = func(score int) {
		// Thirty ports can have a very long tail. The best deal so far will do.
		if tries++; score >= least || best != nil && tries > 100_000 {
			return
		}
		i := len(now)
		if i == len(near) {
			best, least = slices.Clone(now), score
			return
		}
		for k := range specialKinds {
			k = (k + specialKind((seed+uint64(i))%uint64(specialKinds))) % specialKinds
			if used[k] == each {
				continue
			}
			clash := 0
			for j, other := range now {
				if other == k {
					clash += alike(i, j) + alike(j, i)
				}
			}
			used[k]++
			now = append(now, k)
			deal(score + clash)
			now = now[:i]
			used[k]--
		}
	}
	deal(0)
	return best
}

// hearSpecials keeps what the harbour told you about it and its neighbours.
func (gs *GameState) hearSpecials() {
	if gs.towns == nil || gs.dockTown == nil {
		return
	}
	if gs.heard == nil {
		gs.heard = make(map[string]bool)
	}
	here := gs.dockTown.GetID()
	gs.heard[here] = true
	for id := range gs.news[here] {
		gs.heard[id] = true
	}
}

// portNote says what a port has beyond a merchant and a tavern. Everyone knows
// where the customs houses are.
func (gs *GameState) portNote(p *town.Town, join string) string {
	note := gs.specialNote(p.GetID())
	if !gs.hasCustoms(p) {
		return note
	}
	if note == "" {
		return "Customs house"
	}
	return "Customs house" + join + note
}

// specialNote says what you know a port for. Empty when you haven't heard.
func (gs *GameState) specialNote(port string) string {
	if !gs.heard[port] {
		return ""
	}
	s := gs.special(port)
	if s == nil {
		return ""
	}
	switch s.Kind {
	case fittingYard:
		return "Yard fits " + strings.ToLower(s.Fitting.Name())
	case oldHand:
		return "Old hand teaches officers"
	}
	return "Tavern knows where pirates are"
}

func (gs *GameState) localSpecial() special {
	if gs.dockTown != nil && gs.towns != nil {
		if s := gs.special(gs.dockTown.GetID()); s != nil {
			return *s
		}
	}
	return special{Kind: specialKinds}
}

func (gs *GameState) yardDetail() string {
	if s := gs.localSpecial(); s.Kind == fittingYard {
		return " · Fits " + strings.ToLower(s.Fitting.Name())
	}
	return ""
}

func (gs *GameState) tavernDetail(plain string) string {
	switch gs.localSpecial().Kind {
	case oldHand:
		return "An old hand here teaches officers"
	case openEar:
		return "Someone here knows where the pirates are"
	}
	return plain
}

// shownCargo is what another deck can count. A false floor hides the rest.
func (gs *GameState) shownCargo() int {
	n := gs.hold.Cargo.Used()
	if gs.flagship.Fittings.Special == ship.FalseFloor {
		n = max(0, n-ship.HiddenCargo)
	}
	return n
}

func crates(n int) string {
	if n == 1 {
		return "1 crate"
	}
	return fmt.Sprintf("%d crates", n)
}

func (gs *GameState) refitReason(f ship.Fitting) string {
	room := gs.plainHold() + f.Space()
	if n := gs.hold.Cargo.Used(); n > room {
		if n != gs.hold.Cargo.Total() {
			return fmt.Sprintf("Unload some cargo first. The hold drops to %d.", room)
		}
		return fmt.Sprintf("Sell %s first. The hold drops to %d.", crates(n-room), room)
	}
	return gs.purchaseReason(f.Price() - gs.flagship.Fittings.Special.Resale())
}

// refitSpecial fits this yard's speciality, or sells the one aboard when f is NoFitting.
func (gs *GameState) refitSpecial(f ship.Fitting) {
	old := gs.flagship.Fittings.Special
	if gs.dockTown == nil || gs.dockPage != dockPageShipwright || f == old {
		return
	}
	if f != ship.NoFitting && gs.localSpecial().Fitting != f {
		return
	}
	if reason := gs.refitReason(f); reason != "" {
		gs.setNotice(reason)
		return
	}
	if old != ship.NoFitting {
		paid := gs.creditGold(old.Resale())
		gs.record(logEntry{Event: logEvent("Sold " + strings.ToLower(old.Name())), Gold: paid})
	}
	gs.flagship.Fittings.Special = f
	gs.stowHold()
	if f == ship.NoFitting {
		gs.soldFitting = old
	}
	if f != ship.NoFitting {
		gs.hold.Gold -= f.Price()
		gs.record(logEntry{Event: logEvent("Fitted " + strings.ToLower(f.Name())), Gold: -f.Price()})
	}
}

// specialRow is the yard's speciality, or the one aboard at any other yard.
// Fit and Sell keep their own places, so a second click never undoes the first.
func (gs *GameState) specialRow() (overlayRow, bool) {
	aboard, here := gs.flagship.Fittings.Special, gs.localSpecial().Fitting
	row := overlayRow{kind: rowCallout, icon: hammerIcon}
	sell := overlayAction{label: "Sell", disabled: true, disabledReason: "You have nothing like this fitted to sell.", do: func() { gs.refitSpecial(ship.NoFitting) }}
	if aboard != ship.NoFitting {
		reason := gs.refitReason(ship.NoFitting)
		sell.label, sell.disabled, sell.disabledReason = fmt.Sprintf("Sell %dg", aboard.Resale()), reason != "", reason
		row.text, row.subtext = aboard.Name()+" fitted", aboard.Effect(gs.plainHold())
	} else if old := gs.soldFitting; old != ship.NoFitting {
		// The row stays until you leave, so nothing below it moves.
		row.text, row.subtext = old.Name()+" sold", fmt.Sprintf("You got %dg.", old.Resale())
	}
	row.buttons = []overlayAction{sell}
	if here == ship.NoFitting {
		return row, row.text != ""
	}
	fit := overlayAction{label: fmt.Sprintf("Fit %dg", here.Price()), style: btnInfo, disabled: true, disabledReason: "Already fitted to your ship.", do: func() { gs.refitSpecial(here) }}
	if here != aboard {
		fit.disabledReason = gs.refitReason(here)
		fit.disabled = fit.disabledReason != ""
		row.text, row.subtext = here.Name()+" · Only this yard fits it", here.Effect(gs.plainHold())
		if here == ship.CargoRacks {
			row.text = here.Name() + " · Only this yard fits them"
		}
		if aboard != ship.NoFitting {
			fit.label = fmt.Sprintf("Pay %dg", here.Price()-aboard.Resale())
			row.text = here.Name() + " · Trades in your " + strings.ToLower(aboard.Name())
		}
	}
	row.buttons = append(row.buttons, fit)
	return row, true
}

// tavernSpecials is talk of a pirate and whoever here is worth the trip.
// Someone who knows where every pirate is takes the place of loose talk.
func (gs *GameState) tavernSpecials() []tavernGuest {
	s := gs.localSpecial()
	if s.Kind == openEar {
		watch := tavernGuest{
			seat: traderSeat, icon: skullIcon, name: "Harbour watch", hook: "Tracks every pirate", intro: "The harbour watch drinks here",
			says:  "Nothing sails past without me writing it down. Ask away.",
			means: []string{"They know where every pirate is today, how strong they are and what they carry.", "Asking is free."},
			offer: overlayAction{label: "Ask about pirates", style: btnInfo, do: gs.askTavern},
		}
		if g, ok := gs.friendNews(); ok {
			watch.means = append(watch.means, g.means[0])
		}
		return []tavernGuest{watch}
	}
	var out []tavernGuest
	// The room seats five. Loose talk makes way when a smuggler and a teacher are both in.
	g, ok := gs.friendNews()
	if !ok {
		g, ok = gs.pirateTalk()
	}
	if ok && !(s.Kind == oldHand && gs.contrabandOpen) {
		out = append(out, g)
	}
	if s.Kind == oldHand {
		out = append(out, tavernGuest{
			seat: teacherSeat, icon: bookIcon, name: "Old hand", hook: "Teaches officers", intro: s.Teacher + " pulls out a chair",
			says:  "Bring me your officers, captain. I’ll make something of them.",
			means: []string{fmt.Sprintf("They teach each of your officers one lesson. A lesson costs %dg and gives 1 XP.", lessonPrice)},
			offer: overlayAction{label: "See who can train", style: btnInfo, do: gs.askTavern},
		})
	}
	return out
}

func (gs *GameState) askTavern() {
	switch gs.localSpecial().Kind {
	case oldHand:
		gs.openDockPage(dockPageLessons)
	case openEar:
		for _, p := range gs.pirates {
			p.LastSight, p.SightTick = p.Ship.GetPos(), gs.clock.CurrentTick()
		}
		gs.openDockPage(dockPagePirates)
	}
}

func (gs *GameState) lessonBit() uint32 {
	return 1 << slices.IndexFunc(gs.towns.GetTowns(), func(t town.Town) bool { return t.GetID() == gs.dockTown.GetID() })
}

// lessonGain lists only the parts of their work a lesson would change.
func (gs *GameState) lessonGain(h *officer) []string {
	better := *h
	better.XP++
	now := strings.Split(gs.postWork(h.Post, h), ". ")
	return slices.DeleteFunc(strings.Split(gs.postWork(h.Post, &better), ". "), func(s string) bool { return slices.Contains(now, s) })
}

func (gs *GameState) lessonReason(h *officer) string {
	switch {
	case h.Lessons&gs.lessonBit() != 0:
		return "They've had their lesson here."
	case h.Post == "":
		return "Give them a post first, in Crew (K)."
	case len(gs.lessonGain(h)) == 0:
		return "Nothing left to teach a " + string(h.Post) + "."
	}
	return gs.purchaseReason(lessonPrice)
}

func (gs *GameState) giveLesson(i int) {
	if gs.dockTown == nil || gs.dockPage != dockPageLessons || gs.localSpecial().Kind != oldHand || i >= len(gs.company.Officers) {
		return
	}
	h := &gs.company.Officers[i]
	if reason := gs.lessonReason(h); reason != "" {
		gs.setNotice(reason)
		return
	}
	gs.hold.Gold -= lessonPrice
	h.XP++
	h.Lessons |= gs.lessonBit()
	gs.record(logEntry{Event: logEvent(gs.localSpecial().Teacher + " taught " + h.Name + " · +1 XP"), Gold: -lessonPrice})
	gs.setNotice(fmt.Sprintf("%s gained 1 XP for %dg.", h.Name, lessonPrice))
}

func (gs *GameState) tavernBack() overlayRow {
	return overlayRow{buttons: []overlayAction{{label: "Back (Esc)", style: btnGhost, do: func() { gs.openDockPage(dockPageTavern) }}}}
}

func (gs *GameState) lessonsScreen() overlayScreen {
	rows := []overlayRow{{kind: rowSection, text: fmt.Sprintf("Each officer can take one lesson here. It costs %dg and gives them 1 XP.", lessonPrice)}}
	for i := range gs.company.Officers {
		h := &gs.company.Officers[i]
		reason := gs.lessonReason(h)
		gain := gs.lessonGain(h)
		first, more := reason, ""
		if reason == "" {
			first, more = strings.TrimSuffix(gain[0], ".")+".", strings.Join(gain[1:], ". ")
		}
		post := cmp.Or(string(h.Post), "No post")
		rows = append(rows, overlayRow{kind: rowCallout, height: 92, icon: portraitIcon + menuIcon(gs.face(h.Home+1)), text: h.Name + " · " + post, subtext: first, detail: more,
			buttons: []overlayAction{{label: fmt.Sprintf("Teach for %dg", lessonPrice), style: btnInfo, disabled: reason != "", disabledReason: reason, do: func() { gs.giveLesson(i) }}}})
	}
	if len(gs.company.Officers) == 0 {
		rows = append(rows, overlayRow{text: "Bring an officer. There's nobody here to teach."})
	}
	return overlayScreen{title: gs.localSpecial().Teacher, subtitle: gs.dockTown.GetName(), icon: mugIcon, rows: append(rows, gs.tavernBack())}
}

// piratesScreen is as good as standing on their decks, for today.
func (gs *GameState) piratesScreen() overlayScreen {
	rows := []overlayRow{{kind: rowSection, text: "Where they are today · At sea, press M to see them on your chart"}}
	for _, p := range gs.pirates {
		v := p.Ship.Condition()
		hands, _ := p.crew()
		load := "Empty hold"
		if cargo := tollText(p.Cargo); cargo != "" {
			load = "Carrying " + cargo
		}
		rows = append(rows, overlayRow{kind: rowCallout, height: 92, icon: skullIcon, text: p.Ship.GetName() + " · " + tilesAway(gs.player.GetPos(), p.Ship.GetPos()),
			subtext: fmt.Sprintf("%s with %s hands · Hull %d%% · Guns %d%% · %s", v.Specs().Name, countWord(hands), v.H, v.G, load),
			detail:  fmt.Sprintf("Hunts between %s and %s. %s", gs.towns.GetByID(p.Ports[0]).GetName(), gs.towns.GetByID(p.Ports[1]).GetName(), p.wants())})
	}
	for _, q := range gs.quiet {
		rows = append(rows, overlayRow{kind: rowCallout, height: 92, icon: skullIcon, text: q.Beaten + " is beaten", subtext: fmt.Sprintf("Those waters stay quiet for %s.", gs.daysLeft(q.Due))})
	}
	return overlayScreen{title: "Pirates", subtitle: gs.dockTown.GetName(), icon: skullIcon, rows: append(rows, gs.tavernBack())}
}
