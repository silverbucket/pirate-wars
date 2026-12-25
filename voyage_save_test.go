package main

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/dock"
	"pirate-wars/cmd/world"

	"go.uber.org/zap"
)

func TestSavedSailingOrders(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.company.Officers[0].XP = 1
	ports := dock.NearbyPorts(gs.player.GetPos(), gs.world, gs.towns, gs.adjacentDockTown().GetID())
	id := ports[0].Port.GetID()
	route := gs.portRoute(id, false)
	if len(route) < 2 {
		t.Fatal("expected a passage from Coral Gate")
	}
	path := filepath.Join(t.TempDir(), "voyage.sav")
	for _, course := range []shipCourse{
		{Active: true, PortID: id, Route: route, Order: "Avoid"},
		{Active: true, LegStart: gs.player.GetPos(), Points: route[:2], Order: "Hunt", WatchID: gs.npcs.GetList()[0].GetID()},
	} {
		gs.course = course
		if err := gs.saveVoyage(path); err != nil {
			t.Fatal(err)
		}
		gs.course = shipCourse{}
		if err := gs.loadVoyage(path); err != nil {
			t.Fatal(err)
		}
		if !gs.paused || !reflect.DeepEqual(gs.course, course) {
			t.Fatalf("changed course on reload: %+v", gs.course)
		}
	}
	for _, bad := range []shipCourse{
		{Active: true},
		{Order: "Unknown"},
		{Points: []common.Coordinates{{X: -1}}},
		{Points: route[:1], PortID: id},
		{Active: true, PortID: id, Route: route[:1]},
		{Active: true, PortID: id, Route: route[len(route)-1:]},
	} {
		if gs.validCourse(bad) {
			t.Errorf("accepted invalid sailing order: %+v", bad)
		}
	}
}

func TestResumePassage(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	a := newVoyage(zap.NewNop().Sugar(), 42)
	a.handleKeyPress("Enter")
	a.handleKeyPress("J")
	a.openDockPage(dockPageMerchant)
	a.dockOverlayScreen().rows[1].buttons[0].do()
	a.buyFineSails()
	a.handleKeyPress("Escape") // back to dock menu
	a.handleKeyPress("Escape") // leave dock to sea
	a.handleKeyPress("1")
	for range a.sailingCfg.WindDriftTicks - 1 {
		a.processTick()
	}
	a.handleKeyPress("D")
	// Put a loaded trader one tick from unloading, just before wind drift.
	trader := &a.npcs.GetList()[0]
	dest, _ := trader.DestinationTown()
	for _, dir := range common.Directions {
		pos := common.AddDirection(dest.GetPos(), dir)
		if common.Inbounds(pos) && a.world.IsPassableByBoat(pos) {
			trader.SetPos(pos)
			break
		}
	}
	path := filepath.Join(t.TempDir(), "voyage.sav")
	if err := a.saveVoyage(path); err != nil {
		t.Fatal(err)
	}
	b := newVoyage(a.logger, 0)
	if err := b.loadVoyage(path); err != nil {
		t.Fatal(err)
	}
	for range 120 {
		b.advanceTravel(60)
	}
	if !b.paused || b.job != a.job || !b.job.accepted || !b.hold.FineSailsPurchased || !reflect.DeepEqual(a.snapshot(), b.snapshot()) {
		t.Fatal("resume changed the saved passage")
	}
	b.handleKeyPress("Space")
	a.handleKeyPress("A")
	b.handleKeyPress("A")
	port := a.towns.GetByID(dest.GetID())
	good := trader.TraderGood()
	want := port.Market().Stock(good) + trader.TraderAmount()
	for range 20 {
		a.processTick()
		b.processTick()
		if !reflect.DeepEqual(a.snapshot(), b.snapshot()) {
			t.Fatalf("diverged at tick %d", a.clock.CurrentTick())
		}
	}
	if got := port.Market().Stock(good); got != want {
		t.Fatalf("stock after trader arrival = %d, want %d", got, want)
	}
}

func TestRejectedSaveKeepsLiveVoyage(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	original := gs.snapshot()
	path := filepath.Join(t.TempDir(), "voyage.sav")
	if err := gs.saveVoyage(path); err != nil {
		t.Fatal(err)
	}
	// An encoding error must leave the previous file usable.
	gs.sailingCfg.HullSpeed = math.NaN()
	if err := gs.saveVoyage(path); err == nil {
		t.Fatal("expected encoding to reject invalid speed")
	}
	if err := gs.loadVoyage(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(path, 80); err != nil {
		t.Fatal(err)
	}
	if err := gs.loadVoyage(path); !errors.Is(err, errInvalidVoyage) {
		t.Fatalf("damaged save: %v", err)
	}
	bad := gs.snapshot()
	bad.Version++
	if _, err := bad.restore(gs.logger); !errors.Is(err, errIncompatible) {
		t.Fatalf("unknown version: %v", err)
	}
	bad = gs.snapshot()
	bad.Sailing.HullSpeed++
	if _, err := bad.restore(gs.logger); !errors.Is(err, errSailingConfig) {
		t.Fatalf("sailing settings: %v", err)
	}
	bad = gs.snapshot()
	bad.Economy.StartingGold++
	if _, err := bad.restore(gs.logger); !errors.Is(err, errEconomyConfig) {
		t.Fatalf("economy settings: %v", err)
	}
	bad = gs.snapshot()
	if bad.Economy.TicksPerDay != 240 {
		t.Fatalf("older builds need the length of a day, saved %d", bad.Economy.TicksPerDay)
	}
	for ticks, want := range map[int]error{120: errCustomClock, 480: errCustomClock, 0: nil} {
		bad.Economy.TicksPerDay = ticks
		if _, err := bad.restore(gs.logger); !errors.Is(err, want) {
			t.Fatalf("day of %d ticks: %v", ticks, err)
		}
	}
	bad = gs.snapshot()
	bad.Traders[0].Ship.Position = bad.Player.Position
	if _, err := bad.restore(gs.logger); !errors.Is(err, errInvalidVoyage) {
		t.Fatalf("overlapping ships: %v", err)
	}
	if !reflect.DeepEqual(original, gs.snapshot()) {
		t.Fatal("rejection changed the live voyage")
	}
}

func TestVoyagePanelActionsDoNotOverlap(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	_, buttons := gs.overlayLayout(gs.voyageScreen())
	if len(buttons) != 5 {
		t.Fatal("missing career, save, load, watch orders or back")
	}
	for i, b := range buttons {
		for _, other := range buttons[:i] {
			if b.rect.Overlaps(other.rect) {
				t.Fatalf("%s covers %s", b.label, other.label)
			}
		}
	}
}

// Generated by 88b2ee7, the first build with connected seas. Seed 42,
// Enter J M 1 B H F Escape Escape N, then save after 100 voyage ticks.
// Exercise the original on-disk bytes, including the checksum and RNG state.
func TestFirstConnectedSeasSave(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 9)
	if err := gs.loadVoyage("testdata/voyage-88b2ee7.sav"); err != nil {
		t.Fatal(err)
	}
	if gs.seed != 42 || !gs.paused || !gs.course.Active || !gs.job.accepted || gs.clock.CurrentTick() != 100 || gs.hold.Gold != 44 || gs.player.GetPos() != (common.Coordinates{X: 350, Y: 148}) {
		t.Fatal("lost the old passage")
	}
	path := filepath.Join(t.TempDir(), "voyage.sav")
	if err := gs.saveVoyage(path); err != nil {
		t.Fatal(err)
	}
	if err := gs.loadVoyage(path); err != nil {
		t.Fatal(err)
	}
	gs.handleKeyPress("Space")
	for range 600 {
		if !gs.course.Active {
			break
		}
		gs.processTick()
	}
	gs.handleKeyPress("Enter")
	if gs.clock.CurrentTick() != 297 || gs.company.Deliveries != 1 || gs.hold.Gold != 55 || gs.job.accepted {
		t.Fatalf("arrival on tick %d with %dg and %d deliveries", gs.clock.CurrentTick(), gs.hold.Gold, gs.company.Deliveries)
	}
}
