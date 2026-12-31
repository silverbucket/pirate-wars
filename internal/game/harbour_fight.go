package game

import (
	"fmt"
	"image"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// As in a duel, closing the game during combat returns to the pre-fight
// checkpoint. No rounds, allegiance, or damage settle until we come back.
type harbourFight struct {
	*rules.Landing
	port, defender, attacker string
	career                   bool
	sea                      world.DuelScene
	land                     world.DuelChart
	trail                    []world.WakePoint
	briefing                 bool
	paused, withdrawing      bool
	ending                   int
	sounds                   []brawlSound
	opened                   bool
}

func (gs *GameState) atLanding() bool {
	return ViewType == world.ViewTypeMainMap && gs.harbourFight != nil
}

func (gs *GameState) previewLanding(defend bool) {
	a := gs.siege.Assault
	w := a.wave(gs.clock.CurrentTick())
	gs.openLanding(defend, w == 1, !a.Repelled, "Coral Gate", "French", "English")
	h := gs.harbourFight
	if w == 1 {
		// The escort keeps patrolling while the captain rounds the pier.
		h.GuardPhase = float64(gs.clock.CurrentTick()-96) * .25
	}
	if a.Shots[w] == 1 {
		h.Hits[0] = 2
	}
}

func (gs *GameState) openLanding(defend, east, breach bool, port, defender, attacker string) {
	h := &harbourFight{port: port, defender: defender, attacker: attacker, Landing: rules.NewLanding(east, defend, breach, broadsideGuns(gs.flagship), gs.roundsAboard(), gs.flagship.H)}
	h.land = world.DuelChart{Wide: 24, High: 6}
	for y := range h.land.High {
		for x := range h.land.Wide {
			tile := byte('.')
			switch {
			case y < 3:
				tile = '#'
			case y == 3 && x%5 != 0:
				tile = '~'
			}
			h.land.Tiles = append(h.land.Tiles, tile)
		}
	}
	// Keep the lookout's original report for captains who go back.
	if gs.notice.landingOrder {
		gs.notice = notice{}
	}
	gs.paused, h.briefing = true, true
	gs.harbourFight = h
	gs.slowDown()
}

func (gs *GameState) briefingKey(key string) {
	switch key {
	case "Enter":
		gs.harbourFight.briefing = false
		gs.heldNotice, gs.notice = "", notice{}
		gs.autosave()
	case "Escape":
		gs.harbourFight = nil
		gs.refreshActionBar()
	}
	ebiten.SetCursorShape(ebiten.CursorShapeDefault)
}

func (gs *GameState) readLanding() {
	h := gs.harbourFight
	just := inpututil.IsKeyJustPressed
	if (ebiten.IsKeyPressed(ebiten.KeyControlLeft) || ebiten.IsKeyPressed(ebiten.KeyControlRight)) && just(ebiten.KeyQ) {
		keyQuit(gs)
		return
	}
	if h.briefing {
		if ebiten.IsFocused() {
			at := image.Pt(ebiten.CursorPosition())
			shape := ebiten.CursorShapeDefault
			if at.In(startLandingButton) || at.In(backLandingButton) {
				shape = ebiten.CursorShapePointer
			}
			ebiten.SetCursorShape(shape)
			// Consume the whole frame even when Back returns to the map.
			for _, key := range pressedKeyNames() {
				if key == "Escape" || key == "Enter" || key == "Fullscreen" {
					gs.handleKeyPress(key)
					return
				}
			}
			gs.handlePointer()
		}
		return
	}
	if !ebiten.IsFocused() {
		h.paused = true
		return
	}
	if h.Done() {
		gs.stepLanding(rules.LandingOrder{})
		h.ending++
		if h.ending >= 90 {
			gs.endLanding()
		}
		return
	}
	if just(ebiten.KeyEscape) {
		if h.withdrawing {
			gs.endLanding()
			return
		}
		h.withdrawing, h.paused = true, true
	}
	if just(ebiten.KeyP) {
		h.paused, h.withdrawing = !h.paused, false
	}
	if h.paused {
		return
	}
	var o rules.LandingOrder
	if ebiten.IsKeyPressed(ebiten.KeyA) {
		o.Rudder--
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) {
		o.Rudder++
	}
	if just(ebiten.KeyW) {
		o.Trim++
	}
	if just(ebiten.KeyS) {
		o.Trim--
	}
	switch {
	case inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft):
		x, y := ebiten.CursorPosition()
		if x >= 0 && x < 1280 && y >= 0 && y < 651 {
			o.Fire, o.Aim = true, &rules.Vec{X: float64(x), Y: float64(y)}
		}
	case just(ebiten.KeyQ):
		o.Fire, o.Side = true, rules.Port
	case just(ebiten.KeyE):
		o.Fire, o.Side = true, rules.Starboard
	}
	gs.stepLanding(o)
}

func (gs *GameState) stepLanding(o rules.LandingOrder) {
	h := gs.harbourFight
	if h.briefing {
		return
	}
	rounds, shell := h.Rounds, h.Shell
	h.Step(o)
	if h.Rounds < rounds || h.Shell != nil && h.Shell != shell {
		h.opened = true
		h.sounds = append(h.sounds, brawlSound{"cannon-round", .8})
	}
	for _, s := range []*rules.LandingShot{h.Shots[0], h.Shots[1], h.Shell} {
		if s == nil || s.Age < s.Flight || s.Age >= s.Flight+rules.LandingStep {
			continue
		}
		effect := brawlSound{"swell", .95}
		if s.Hit {
			effect = brawlSound{"break", .8}
			if s == h.Shell {
				effect = brawlSound{"crash", .95}
			}
		}
		h.sounds = append(h.sounds, effect)
	}
	if !gs.settings.ReducedMotion {
		h.trail = append(h.trail, world.WakePoint{})
		h.trail = h.trail[:min(len(h.trail), 90)]
		copy(h.trail[1:], h.trail)
		h.trail[0] = world.WakePoint{X: h.At.X, Y: h.At.Y}
		for i := range h.trail {
			h.trail[i].Age = float64(i) / 90
		}
	}
}

func (gs *GameState) endLanding() {
	h := gs.harbourFight
	spent := gs.roundsAboard() - h.Rounds
	gs.spendRounds(spent)
	gs.flagship.H = h.Hull
	gs.harbourFight = nil
	if h.career {
		gs.finishCareerLanding(h, spent)
	} else {
		gs.finishCoralLanding(h, spent)
	}
	gs.refreshActionBar()
	gs.autosave()
}

func (gs *GameState) finishCoralLanding(h *harbourFight, spent int) {
	a := &gs.siege.Assault
	w := a.wave(gs.clock.CurrentTick())
	if a.Side == "" {
		a.Side = "English"
		if h.Defend {
			a.Side = "French"
		}
		gs.changeStanding(rivalFlag(a.Side), -reliefStanding)
	}
	a.Shots[w], a.Fought[w] = h.Stopped(), true
	what := [...]string{"Neither boat has cover.", "One boat has cover. The other faces French fire.", "Both boats can land safely."}[h.Stopped()]
	if h.Defend {
		what = [...]string{"Both boats escaped our guns.", "We sank one boat.", "We sank both boats."}[h.Stopped()]
	}
	if h.Hull <= 15 {
		what = "We had to break off. " + what
	}
	msg := what
	if spent > 0 {
		msg += " We fired " + counted(spent, "round") + "."
	}
	if price := gs.westRepairs(); w == 0 && price > 0 {
		msg += fmt.Sprintf(" Our hull is at %d%%. Dock here and the shipwright can mend her for %d gold before the next wave.", h.Hull, price)
	} else if h.Hull < 100 {
		msg += fmt.Sprintf(" Our hull is down to %d%%.", h.Hull)
	} else if h.Stopped() == 2 && h.Dodges > 0 {
		msg += " You dodged every shell, Captain!"
	} else {
		msg += " The hull is intact."
	}
	if h.Stopped() < 2 && h.Defend {
		msg += " " + gs.assaultReport()
	}
	if h.Stopped() == 2 {
		msg += " Press Space to see the landing through."
	}
	gs.record(logEntry{Event: logEvent(msg), PortID: gs.siege.Port})
	gs.interrupt(Stop{Reason: stopNews, Level: stopPause, Text: msg, logged: true})
}
