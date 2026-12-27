package game

import (
	"path/filepath"
	"reflect"
	"testing"

	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestMissingTraderStaysGoneAndNumbersAdvance(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	list := gs.npcs.GetList()
	lost := list[len(list)-1].GetID()
	if !gs.npcs.Remove(lost) || gs.npcs.Remove(lost) {
		t.Fatal("expected exactly one removal")
	}
	// An appointment and a change of list order cannot be reconstructed
	// from the seed. Neither should change which ship the captain commands.
	list = gs.npcs.GetList()
	list[0].AppointCaptain("Red Bobbin")
	list[0], list[1] = list[1], list[0]
	gs.flagship.S, gs.flagship.G = 82, 55
	path := filepath.Join(t.TempDir(), "roster.sav")
	if err := gs.saveVoyage(path); err != nil {
		t.Fatal(err)
	}
	loaded := newVoyage(gs.logger, 7)
	if err := loaded.loadVoyage(path); err != nil {
		t.Fatal(err)
	}
	if loaded.npcs.GetByID(lost) != nil || !reflect.DeepEqual(gs.snapshot(), loaded.snapshot()) {
		t.Fatal("fleet changed across reload")
	}
	loaded.paused = false
	for range 64 {
		gs.processTick()
		loaded.processTick()
	}
	if !reflect.DeepEqual(gs.snapshot(), loaded.snapshot()) {
		t.Fatal("reloaded traders diverged")
	}
	next := loaded.shipIDs.Next()
	if next == lost || next == loaded.player.GetID() || loaded.npcs.GetByID(next) != nil || next != gs.shipIDs.Next() {
		t.Fatalf("issued %s after losing %s", next, lost)
	}
}

func TestInvalidShipRecordsRejectVoyage(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	for label, breakSave := range map[string]func(*voyageSave){
		"duplicate trader":     func(s *voyageSave) { s.Traders[1].Ship.ID = s.Traders[0].Ship.ID },
		"flagship reused":      func(s *voyageSave) { s.Traders[1].Ship.ID = s.Player.ID },
		"counter behind fleet": func(s *voyageSave) { s.ShipIDs-- },
		"noncanonical number":  func(s *voyageSave) { s.Traders[1].Ship.ID = "ship-01" },
		"missing ID":           func(s *voyageSave) { s.Player.ID = "" },
		"unknown hull":         func(s *voyageSave) { s.Flagship.Hull = 255 },
		"broken sails":         func(s *voyageSave) { s.Flagship.S = 101 },
		"broken guns":          func(s *voyageSave) { s.Traders[0].Vessel.G = -1 },
	} {
		bad := gs.snapshot()
		breakSave(&bad)
		if _, err := bad.restore(gs.logger); err != errInvalidVoyage {
			t.Errorf("%s: got %v", label, err)
		}
	}
}
