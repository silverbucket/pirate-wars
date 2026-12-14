package main

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/world"

	"go.uber.org/zap"
)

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
	if len(buttons) != 3 {
		t.Fatal("missing save, load or back")
	}
	for i, b := range buttons {
		for _, other := range buttons[:i] {
			if b.rect.Overlaps(other.rect) {
				t.Fatalf("%s covers %s", b.label, other.label)
			}
		}
	}
}
