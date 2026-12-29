package economy

import (
	"encoding/json"
	"testing"
)

func TestPackingLimits(t *testing.T) {
	h := NewCargoHold(6)
	if h.Fits(GoodTimber) != 3 || h.Fits(GoodSugar) != 6 || h.Fits(GoodAmmunition) != 6 {
		t.Fatal("wrong empty hold preview")
	}
	h.Load(GoodTimber, 2, 1)
	if h.Used() != 4 || h.Fits(GoodSugar) != 2 || h.Fits(GoodMedicine) != 2 || h.Fits(GoodTimber) != 1 {
		t.Fatal("two heavy cases should fit alongside timber", h)
	}
	if n, hot := h.Load(GoodMedicine, 6, 5); n != 2 || hot != 2 || h.Used() != 6 || h.TotalStolen() != 3 {
		t.Fatal("incorrect partial transfer", h)
	}
	h.SetCapacity(3)
	if h.FreeSpace() != 0 || h.Add(GoodMedicine, 1) != 0 || h.Total() != 4 {
		t.Fatal("a smaller hold must retain its load but accept no more")
	}
	if n, hot := h.Unload(GoodMedicine, 5); n != 2 || hot != 2 || h.TotalStolen() != 1 {
		t.Fatal("stolen cargo was lost or duplicated")
	}
}

func TestManifestFitsMatchesLoad(t *testing.T) {
	for _, a := range AllGoods {
		for _, b := range AllGoods {
			for n := 0; n <= 20; n++ {
				h := NewCargoHold(20)
				h.Add(a, n)
				want := h.Fits(b)
				m := h.Manifest()
				m[b] += want
				if m.Used() > 20 {
					t.Fatalf("%v plus %d %v overfills", h, want, b)
				}
				m[b]++
				if m.Used() <= 20 || h.Add(b, 100) != want {
					t.Fatalf("wrong limit %d for %v, %v", want, h, b)
				}
			}
		}
	}
}

func TestRegularGoods(t *testing.T) {
	var old Manifest
	if err := json.Unmarshal([]byte("[7,5,3]"), &old); err != nil || old != (Manifest{GoodRum: 7, GoodAmmunition: 5, GoodCloth: 3}) || old[GoodPowder] != 5 || old.Used() != 15 {
		t.Fatal(old, err)
	}
	cfg := DefaultConfig()
	if len(AllGoods) != 8 || cfg.Price(GoodProvisions) != 6 {
		t.Fatal("wrong catalogue")
	}
	for i, g := range AllGoods {
		if int(g) != i || !g.Valid() || g.Label() == "?" {
			t.Fatal("invalid id", i, g)
		}
		lo, hi := cfg.StockRange(g)
		var m TownMarket
		m.SetStock(g, hi, cfg)
		ask := m.BuyPrice(g)
		h := NewCargoHold(20)
		gold := 1000
		if ask <= 0 || BuyFromTown(&m, &h, &gold, cfg, g, 5) != 5 || SellToTown(&m, &h, &gold, cfg, g, 5) != 5 || m.Stock(g) != hi || gold > 1000 || h.Used() != 0 {
			t.Fatal("bad round trip", g, m, h, gold)
		}
		m.SetStock(g, lo, cfg)
		if m.SellPrice(g, cfg) <= ask {
			t.Fatal("no profitable route", g)
		}
	}
}
