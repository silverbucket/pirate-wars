package main

import (
	"reflect"
	"testing"

	"pirate-wars/cmd/world"

	"go.uber.org/zap"
)

func TestCharacterProgressThroughDeliveriesAndReload(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	// Both characters are one point short of a higher bonus in their chosen pair.
	c := &gs.company
	c.Profile.setBackground(4)
	c.Officer.Profile.Attributes = startingAttributes("Smuggler")
	for range xpPerLevel {
		gs.handleKeyPress("Enter")
		gs.handleKeyPress("J")
		if !gs.job.accepted {
			t.Fatal("no delivery")
		}
		gs.enterDock(gs.towns.GetByID(gs.job.destination))
		gs.closeDock()
	}
	oldCost, oldSpeed := c.heroCost(), gs.playerSailing().PointOfSailClose
	for _, k := range []string{"K", "P", "Down", "Down", "Enter", "Enter", "Escape", "C", "P", "Down", "Enter", "Enter"} {
		gs.handleKeyPress(k)
	}
	if c.Officer.Profile.Spent != 1 || c.Profile.Spent != 1 || c.heroCost() != oldCost-1 || gs.playerSailing().PointOfSailClose <= oldSpeed {
		t.Fatalf("missing or duplicate improvement: %+v", c)
	}
	saved := gs.snapshot()
	loaded, err := saved.restore(gs.logger)
	if err != nil || !reflect.DeepEqual(*c, loaded.company) {
		t.Fatalf("level changed on reload: %v", err)
	}
	saved.Company.Profile.Spent++
	saved.Company.Profile.Attributes[0]++
	if _, err = saved.restore(gs.logger); err != errInvalidVoyage {
		t.Fatal("accepted an unearned point")
	}
	saved.Company.Officer.Profile = character{}
	saved.Company.Profile = character{}
	legacy, err := saved.restore(gs.logger)
	if err != nil || legacy.company.Profile != generatedCharacter(gs.seed, 0) || legacy.company.Officer.Name != c.Officer.Name || legacy.company.Officer.Profile.points(c.Officer.XP) != 1 {
		t.Fatalf("lost legacy character or credit: %v", err)
	}
}

func TestAttributesChangeCostsAndMorale(t *testing.T) {
	c := shipCompany{}
	c.Profile.setBackground(0)
	c.Officer.Profile.setBackground(4)
	if c.paydayMorale() != 6 || c.hardship() != 18 || c.bonus(sailingSkill) != 0 || c.heroCost() != heroPrice {
		t.Fatal("unexpected combined perks")
	}
}
