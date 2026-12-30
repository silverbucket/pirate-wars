package game

import (
	"strings"
	"testing"

	"go.uber.org/zap"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/world"
)

func TestBountyFollowsShipmentAcrossReload(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := oldSea(42)
	berthAtFlag(t, gs, "English")
	other := stageTrader(t, gs, 11)
	quarry := stageTrader(t, gs, 14)
	berth := quarry.GetPos()
	quarry.SetPos(gs.world.ReserveDeepWaterSpawn())
	gs.npcs = npc.TestNpcsWith(*other, *quarry)
	keys := func(names ...string) {
		for _, key := range names {
			gs.handleKeyPress(key)
		}
	}
	restore := func(s voyageSave) {
		t.Helper()
		g, err := s.restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		gs = g
		ViewType = world.ViewTypeMainMap
		keys("Space")
	}
	keys("Enter", "F")
	touch(t, gs, "Take bounty")
	keys("Escape", "Escape")
	if gs.bounty.Ship == "" || gs.npcs.GetByID(gs.bounty.Ship).TraderAmount() != 14 {
		t.Fatal("expected the largest French shipment at this port")
	}
	if gs.bountyInSight() != nil {
		t.Fatal("quarry should be offshore")
	}
	keys("H", "Down", "Enter", "Down", "Enter", "Escape")
	if gs.bounty.Won || gs.hold.Cargo.Total() != 5 {
		t.Fatal("wrong ship credited")
	}
	restore(gs.snapshot())
	gs.travelRate = 8
	for range 600 {
		gs.processTick()
		if gs.bountyInSight() != nil {
			break
		}
	}
	if gs.bountyInSight() == nil || gs.travelRate != 1 {
		t.Fatal("lookout missed the marked ship")
	}
	// Bring the two ships past one another at adjacent berths. The hail
	// should select the marked trader ahead of the one already contacted.
	for _, pos := range gs.world.GetAdjacentCoords(gs.player.GetPos()) {
		if pos != berth && gs.world.IsPassableByBoat(pos) {
			gs.npcs.GetByID(other.GetID()).SetPos(pos)
			break
		}
	}
	gs.npcs.GetByID(gs.bounty.Ship).SetPos(berth)
	if gs.travelRate != 1 || gs.bountyInSight() == nil || gs.hailTarget() != gs.bountyInSight() {
		t.Fatal("missing lookout alert or wrong hail target")
	}
	before := gs.snapshot()
	for range 3 {
		gs.processTick()
	}
	if gs.bounty != (bounty{}) || gs.hold.Gold != before.Gold {
		t.Fatal("unloading should expire an unclaimed bounty")
	}
	restore(before)
	keys("H", "Down", "Enter")
	boardAndRob(t, gs, 0)
	if !gs.bounty.Won || gs.hold.Gold != before.Gold {
		t.Fatal("claim should secure but not pay the bounty")
	}
	for range 3 {
		gs.processTick()
	}
	restore(gs.snapshot())
	gold := gs.hold.Gold
	keys("Enter", "Escape", "Enter")
	if gs.bounty != (bounty{}) || gs.hold.Gold != gold+bountyPay {
		t.Fatal("expected exactly one payment after the target left")
	}
	before.Bounty.Ship = "unknown"
	if _, err := before.restore(gs.logger); err == nil {
		t.Fatal("accepted invalid ship")
	}
}

func TestBountyProofSurvivesShipAndTruce(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	berthAtFlag(t, gs, "English")
	ship := stageTrader(t, gs, 6)
	ship.AppointCaptain("Rose Vale")
	press(gs, "Enter", "F")
	touch(t, gs, "Take bounty")
	if gs.bounty.Ship != ship.GetID() || gs.licensed("French") {
		t.Fatal("a bounty must not license the demand")
	}
	row := gs.bountyRow()
	pos := ship.GetPos()
	ship.SetPos(gs.world.ReserveDeepWaterSpawn())
	if !strings.Contains(row.subtext, "Without a letter") || row.subtext != gs.bountyRow().subtext {
		t.Fatal("posting revealed live position or omitted legal terms")
	}
	ship.SetPos(pos)
	press(gs, "Escape", "Escape", "H", "Down", "Enter", "Down", "Enter", "Escape")
	if !gs.bounty.Won {
		t.Fatal("no proof for a prize taken")
	}
	gs.loseTrader(ship)
	gs.diplomacy.Channel.Proof = true
	advanceTreaties(gs, 12)
	next, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	if !next.bounty.Won || next.npcs.GetByID(next.bounty.Ship) != nil || !strings.Contains(next.bountyRow().text, "Rose Vale") {
		t.Fatal("lost the prize or its name")
	}
	gold := next.hold.Gold
	ViewType = world.ViewTypeMainMap
	press(next, "Enter", "Escape", "Enter")
	if next.hold.Gold != gold+bountyPay || next.bounty != (bounty{}) {
		t.Fatal("expected one payment")
	}
}

func TestBountyRejectsDifferentShipment(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	berthAtFlag(t, gs, "English")
	stageTrader(t, gs, 6)
	gs.clock = economy.ClockAt(2)
	press(gs, "Enter", "F")
	touch(t, gs, "Take bounty")
	press(gs, "Escape", "Escape")
	gs.bounty.Shipment++
	if gs.validBounty(gs.bounty) {
		t.Fatal("accepted a bounty on the same ship's next shipment")
	}
	gs.checkBounty(false)
	if gs.bounty != (bounty{}) {
		t.Fatal("old bounty followed a new shipment")
	}
}
