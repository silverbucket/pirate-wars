package game

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

const (
	fortyTrial    = "../../docs/plan/evidence/ca-8-forty.sav"
	lastYearTrial = "../../docs/plan/evidence/ca-8-last-year.sav"
)

// GROWING_OLD_DIR=path writes both trials: a living sea around a staged record,
// two days before the 40th birthday and two days before the 65th.
func TestWriteGrowingOldTrials(t *testing.T) {
	out := os.Getenv("GROWING_OLD_DIR")
	if out == "" {
		t.Skip("set GROWING_OLD_DIR to write the saves")
	}
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	c := &gs.company
	deed := func(k featKind, name string) { gs.happened(Deed{Kind: "staged", Claims: []claim{{k, name, name}}}) }
	until := func(tick int) {
		for gs.clock.CurrentTick() < tick {
			gs.months.remaining = 1
			gs.worldTick()
		}
		gs.months.remaining, gs.paused, gs.pendingStop = 0, false, Stop{}
	}
	write := func(path string) {
		gs.stores.Food, gs.stores.Morale = 6, 55
		gs.flagship.H, c.Wounded = 45, 3
		gs.progress.Fame.Told = titleTier(gs.renown())
		gs.pirate, gs.notice = nil, notice{}
		if err := gs.saveVoyage(filepath.Join(out, filepath.Base(path))); err != nil {
			t.Fatal(err)
		}
		t.Logf("age %d, renown %d, %s", gs.captainAge(), gs.renown(), gs.title())
	}
	c.Officers = append(c.Officers, gs.recruits[3])
	c.Officers[1].Post = firstMate
	c.who(c.hero(1)).Feel(mostPayLift)
	until(6 * yearInTicks)
	deed(fullHold, "Port Marigold")
	deed(pirateRun, "Cape Finch")
	deed(relievedPort, "Rum Harbour")
	until(11 * yearInTicks)
	c.Profile.Decades[0].Gift = weatherEye
	deed(richVoyage, "Cape Finch")
	deed(beatPirate, "Silas Crane")
	gs.record(logEntry{Event: "Boarded and took Silas Crane’s sloop"})
	until(20*yearInTicks - 2*economy.TicksPerMonth/30)
	friend := &gs.npcs.GetList()[0]
	gs.skipper(friend).Feel(closeRegard)
	gs.flagship, gs.flagName, gs.hold.Gold, gs.banked, c.Hands = ship.New(ship.Brig), "Constance", 90, 420, 24
	write(fortyTrial)

	c.Profile.Decades = [decades]milestone{{weatherEye, 0}, {teacher, badKnee}, {oldFriend, dimEyes}, {0, oldFever}}
	until(44*yearInTicks + 1)
	c.Profile.LastYear = gs.clock.CurrentTick() + 1
	until(45*yearInTicks - 2*economy.TicksPerMonth/30)
	gs.hold.Gold, gs.banked = 90, 420
	gs.skipper(friend).Feel(0)
	write(lastYearTrial)
}

// The committed saves reach the birthday, the offer and the end.
func TestGrowingOldTrialsPlay(t *testing.T) {
	open := func(path string) *GameState {
		keepView(t)
		gs := newVoyage(zap.NewNop().Sugar(), 42)
		gs.saves.dir = t.TempDir()
		if err := gs.openTrial(path); err != nil {
			t.Fatal(err)
		}
		gs.paused = false
		for range 40 {
			if gs.inScene() {
				break
			}
			gs.paused = false
			gs.processTick()
		}
		return gs
	}
	gs := open(fortyTrial)
	if gs.scene.Kind != decadeScene || gs.scene.Decade != 1 || gs.captainAge() != 40 {
		t.Fatalf("scene %q at %d", gs.scene.Kind, gs.captainAge())
	}
	chooseDecade(t, gs, "gift-3")
	if text := strings.Join(gs.currentScenePage().lines, " "); !strings.Contains(text, "Silas Crane") {
		t.Fatalf("the knee has no cause: %q", text)
	}
	chooseDecade(t, gs, "mark-1")
	if gs.tryOpenDock(); gs.scene.Kind != offerScene {
		t.Fatal("no offer")
	}
	gs = open(lastYearTrial)
	if gs.tryOpenDock(); gs.scene.Kind != ashoreScene || !gs.mustStop() {
		t.Fatalf("not stopped at %d", gs.captainAge())
	}
}
