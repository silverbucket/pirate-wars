package npc

import (
	"math/rand/v2"
	"reflect"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/town"

	"go.uber.org/zap"
)

func TestRestoreTraderAndReturnRoute(t *testing.T) {
	cfg := economy.DefaultConfig()
	a := town.NewTownForTest(common.Coordinates{X: 5, Y: 5}, cfg)
	b := town.NewTownForTest(common.Coordinates{X: 15, Y: 5}, cfg)
	towns := town.TestTownsWith(b, a)
	merchant := NewForTest(common.Coordinates{X: 7, Y: 5}, a, b)
	merchant.AppointCaptain("Red Bobbin")
	merchant.agenda.tradeTarget = 1
	merchant.shipment = 9
	merchant.traderGood, merchant.traderAmount = economy.GoodCloth, 6
	merchant.AnswerDemand(15)
	merchant.GrantPassage(3)
	merchant.waiting = true
	merchant.vessel.H = 83
	merchant.vessel.Fittings.FineSails = true
	saved := merchant.Passage()
	saved.Ship.ID = "ship-71"
	restore := func(p Passage) (*Npcs, bool) {
		return Restore([]Passage{p}, towns, zap.NewNop().Sugar(), rand.New(rand.NewPCG(1, 2)), func(common.Coordinates) bool { return true })
	}
	ns, ok := restore(saved)
	if !ok {
		t.Fatal("failed to restore a merchant")
	}
	trader := ns.GetByID(saved.Ship.ID)
	if trader == nil || !reflect.DeepEqual(trader.Passage(), saved) || !trader.RemembersRelease(3) {
		t.Fatal("lost the captain, cargo, ship condition or remembered release")
	}
	trader.agenda.tradeTarget ^= 1
	if dest, ok := trader.DestinationTown(); !ok || dest.GetID() != a.GetID() {
		t.Fatal("lost the return leg")
	}
	for label, corrupt := range map[string]func(*Passage){
		"bad shipment":   func(p *Passage) { p.Shipment = -1 },
		"unknown port":   func(p *Passage) { p.Origin = "missing" },
		"same berth":     func(p *Passage) { p.Destination = p.Origin },
		"invalid target": func(p *Passage) { p.Target = 2 },
		"unknown flag":   func(p *Passage) { p.Flag = "missing" },
		"empty captain":  func(p *Passage) { p.Name = " " },
		"sunken":         func(p *Passage) { p.Vessel.H = 0 },
		"bad navigation": func(p *Passage) { p.Ship.Progress = -1 },
	} {
		bad := saved
		corrupt(&bad)
		if _, ok := restore(bad); ok {
			t.Errorf("accepted %s", label)
		}
	}
}
