package game

import (
	"strings"
	"testing"

	"go.uber.org/zap"
	"pirate-wars/internal/common"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/world"
)

func TestPursuitKeepsDistinctContactsInOneColumn(t *testing.T) {
	old, examine := ViewType, ExamineData
	defer func() { ViewType, ExamineData = old, examine }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	pos := gs.player.GetPos()
	ships := gs.npcs.GetList()
	ships[0].SetPos(common.Coordinates{X: pos.X + 1, Y: pos.Y + 1})
	ships[1].SetPos(common.Coordinates{X: pos.X + 1, Y: pos.Y})
	gs.handleKeyPress("X")
	seen := map[string]bool{}
	for range ExamineData.Count() {
		seen[ExamineData.GetFocusedEntity().GetID()] = true
		gs.handleKeyPress("Right")
	}
	if !seen[ships[0].GetID()] || !seen[ships[1].GetID()] {
		t.Fatal("overlapping columns hid a trader")
	}
	for range ExamineData.Count() {
		if ExamineData.GetFocusedEntity().GetID() == ships[1].GetID() {
			break
		}
		gs.handleKeyPress("Right")
	}
	gs.handleKeyPress("T")
	gs.alongsideNpcID = ships[0].GetID()
	gs.handleKeyPress("H")
	if gs.hailData.NpcID != ships[1].GetID() {
		t.Fatal("bumped ship displaced selected trader")
	}
}

func TestPursuitReplay(t *testing.T) {
	old, examine := ViewType, ExamineData
	defer func() { ViewType, ExamineData = old, examine }()
	ViewType = world.ViewTypeMainMap
	logger := zap.NewNop().Sugar()
	gs := newVoyage(logger, 42)
	ship := stageTrader(t, gs, 11)
	targetID := ship.GetID()
	pos := gs.player.GetPos()
	d := common.FacingToDelta(gs.player.GetFacing())
	ship.SetPos(common.AddDirection(common.AddDirection(pos, d), d))
	gs.handleKeyPress("T")
	for range ExamineData.Count() {
		if ExamineData.GetFocusedEntity().GetID() == targetID {
			break
		}
		gs.handleKeyPress("Right")
	}
	gs.handleKeyPress("T")
	if gs.quarry() == nil || gs.pursuit.ID != targetID {
		t.Fatal("could not select passing trader")
	}
	save := gs.snapshot()
	for range 90 {
		gs.processTick()
		if gs.hailTarget() != nil {
			break
		}
	}
	if gs.pursuit.Trend != -1 || gs.hailTarget() != gs.quarry() || gs.quarry() == nil {
		t.Fatal("trader did not close into hail range")
	}
	other, err := save.restore(logger)
	if err != nil {
		t.Fatal(err)
	}
	if other.pursuit != save.Pursuit {
		t.Fatal("lost target on reload")
	}
	other.paused = false
	other.handleKeyPress("1")
	for range 90 {
		other.processTick()
	}
	if other.pursuit.ID != "" {
		t.Fatal("tracked a ship out of sight")
	}
	gs.handleKeyPress("T")
	if gs.pursuit.ID != "" {
		t.Fatal("could not break off")
	}
}

func TestPursuitAtRightEdge(t *testing.T) {
	old, examine := ViewType, ExamineData
	defer func() { ViewType, ExamineData = old, examine }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	ship := &gs.npcs.GetList()[0]
	edge := gs.player.GetPos()
	edge.X += 8
	ship.SetPos(edge)
	gs.handleKeyPress("X")
	for range ExamineData.Count() {
		if ExamineData.GetFocusedEntity().GetID() == ship.GetID() {
			break
		}
		gs.handleKeyPress("Right")
	}
	gs.handleKeyPress("T")
	if gs.quarry() != ship {
		t.Fatal("visible trader at right edge unavailable")
	}
	before := gs.rangeTo(ship)
	edge.X++
	ship.SetPos(edge)
	gs.updatePursuit(before)
	if gs.pursuit.ID != "" {
		t.Fatal("tracked trader beyond right edge")
	}
}

func TestPursuitCardFitsCaptainNames(t *testing.T) {
	const cardW = 198 // The lookout card inside its brass frame.
	face := gfx.FaceSmall()
	name := "Captain Falk The Cutthroat of Isle of Rackham"
	if got := strings.Join(wrapTextLines(name, cardW-16, 2, face), " "); got != name {
		t.Fatalf("name cut to %q", got)
	}
	long := wrapTextLines(strings.Repeat(name+" ", 3), cardW-16, 2, face)
	if len(long) != 2 || !strings.HasSuffix(long[1], "…") {
		t.Fatalf("overlong name wrapped to %q", long)
	}
	for _, line := range long {
		if gfx.TextWidthFace(line, face) > cardW-16 {
			t.Fatalf("%q is wider than the card", line)
		}
	}
	room := cardW - 47
	for _, row := range [][2]string{{"NW · 88.8 tiles", "Widening"}, {"NW", "H · Fight pirate"}, {"NW", "Under threat"}} {
		if w := gfx.TextWidthFace(row[0], gfx.FaceMedium()) + gfx.TextWidthFace(row[1], gfx.FaceMedium()); w+6 > room {
			t.Errorf("%q needs %dpx of %d", row, w+6, room)
		}
	}
}
