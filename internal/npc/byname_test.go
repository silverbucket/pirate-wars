package npc

import (
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/ship"
)

func TestBynameKeepsRoutes(t *testing.T) {
	n := Npc{name: "Ada Reed", vessel: ship.New(ship.Sloop)}
	before := n.lot("port", 3)
	n.KnownAs("Red Bobbin")
	if n.GetName() != "Red Bobbin" || n.lot("port", 3) != before {
		t.Fatal("a byname must change what we read and nothing else")
	}
	n.AppointCaptain("Rose Vale")
	if n.GetName() != "Rose Vale" {
		t.Fatal("the next captain kept the old byname")
	}
}

func TestTakeOnWholeLot(t *testing.T) {
	n := Npc{vessel: ship.New(ship.Sloop), traderGood: economy.GoodRum, traderAmount: 4}
	if !n.TakeOn(economy.GoodCloth, 3) || n.Manifest()[economy.GoodCloth] != 3 || n.TraderAmount() != 4 {
		t.Fatalf("cloth went astray: %+v", n.Manifest())
	}
	before := n.Manifest()
	if n.TakeOn(economy.GoodCloth, 100) || n.Manifest() != before {
		t.Fatal("loaded more than she holds")
	}
}
