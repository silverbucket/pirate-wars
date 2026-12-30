package game

import (
	"fmt"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// As in a duel, closing the game during combat returns to the pre-fight
// checkpoint. No rounds, allegiance, or damage settle until we come back.
type harbourFight struct {
	*rules.Landing
	sea                 world.DuelScene
	land                world.DuelChart
	trail               []world.WakePoint
	paused, withdrawing bool
	ending              int
}

func (gs *GameState) atLanding() bool {
	return ViewType == world.ViewTypeMainMap && gs.harbourFight != nil
}

func (gs *GameState) beginHarbourFight(defend bool) {
	a := gs.siege.Assault
	w := a.wave(gs.clock.CurrentTick())
	h := &harbourFight{Landing: rules.NewLanding(w == 1, defend, !a.Repelled, broadsideGuns(gs.flagship), gs.roundsAboard(), gs.flagship.H)}
	if a.Shots[w] == 1 {
		h.Hits[0] = 2
	}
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
	gs.paused, gs.heldNotice, gs.notice = true, "", notice{}
	gs.harbourFight = h
	gs.slowDown()
	gs.autosave()
}

func (gs *GameState) readLanding() {
	h := gs.harbourFight
	just := inpututil.IsKeyJustPressed
	if (ebiten.IsKeyPressed(ebiten.KeyControlLeft) || ebiten.IsKeyPressed(ebiten.KeyControlRight)) && just(ebiten.KeyQ) {
		keyQuit(gs)
		return
	}
	if !ebiten.IsFocused() {
		h.paused = true
		return
	}
	if h.Done() {
		h.ending++
		if h.ending >= 55 {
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
	rounds, shell := h.Rounds, h.Shell
	h.Step(o)
	if h.Rounds < rounds || h.Shell != nil && h.Shell != shell {
		gs.shoreBoom = true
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
	spent, damage := gs.roundsAboard()-h.Rounds, gs.flagship.H-h.Hull
	gs.spendRounds(spent)
	gs.flagship.H = h.Hull
	gs.harbourFight = nil
	what := [...]string{"Both batteries survived.", "We silenced one battery.", "We silenced both batteries."}[h.Stopped()]
	if h.Defend {
		what = [...]string{"Both boats got past us.", "We sank one boat.", "We sank both boats."}[h.Stopped()]
	}
	if h.Hull <= 15 {
		what = "We had to break off. " + what
	}
	msg := fmt.Sprintf("%s We fired %d rounds.", what, spent)
	if damage > 0 {
		msg += fmt.Sprintf(" Our hull is down to %d%%.", h.Hull)
	} else {
		msg += " We came through unscathed."
	}
	if h.Stopped() < 2 && h.Defend {
		msg += " " + gs.assaultReport()
	}
	if h.Stopped() == 2 {
		msg += " Press Space to see the landing through."
	}
	gs.record(logEntry{Event: logEvent(msg), PortID: gs.siege.Port})
	gs.interrupt(Stop{Reason: stopNews, Level: stopPause, Text: msg, logged: true})
	gs.refreshActionBar()
	gs.autosave()
}
