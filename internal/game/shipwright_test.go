package game

import (
	"testing"

	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestFineSailsStayOnTheFlagship(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	plain := newVoyage(zap.NewNop().Sugar(), 42)
	fitted := newVoyage(plain.logger, 42)
	fitted.buyFineSails()
	fitted.buyFineSails()
	if !fitted.flagship.Fittings.FineSails || fitted.hold.Gold != plain.hold.Gold-plain.economyCfg.SailUpgradeCost || len(fitted.history) != 1 {
		t.Fatal("expected a single refit and charge")
	}
	fitted.flagship.H = 80
	loaded, err := fitted.snapshot().restore(plain.logger)
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range []*GameState{fitted, loaded} {
		want := (plain.sailingCfg.HullSpeed + plain.economyCfg.SailUpgradeHullBonus) * .9
		if g.flagship != fitted.flagship || g.sailingCfg.HullSpeed != plain.sailingCfg.HullSpeed || g.baseSailing().HullSpeed != want {
			t.Fatalf("ship %+v, speed %v, want %v", g.flagship, g.baseSailing().HullSpeed, want)
		}
	}
	loaded.paused = false
	for range 40 {
		plain.processTick()
		loaded.processTick()
		for i := range plain.npcs.GetList() {
			a, b := &plain.npcs.GetList()[i], &loaded.npcs.GetList()[i]
			if a.GetPos() != b.GetPos() || a.GetLastSpeed() != b.GetLastSpeed() {
				t.Fatalf("refitting changed %s on tick %d", a.GetID(), plain.clock.CurrentTick())
			}
		}
	}
}
