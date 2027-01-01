package npc

import "pirate-wars/internal/economy"

// TraderGood and TraderAmount still describe the lead lot. Reports of
// incoming powder must never include a second lot of cloth or a chest.
func (n *Npc) Manifest() economy.Manifest {
	goods := n.extra
	goods[n.traderGood] = n.traderAmount
	return goods
}

func (n *Npc) Parcel() economy.Parcel { return n.parcel }

func (n *Npc) Mixed() bool { return n.extra != (economy.Manifest{}) || n.parcel.Space() != 0 }

func (n *Npc) LoadSize() int {
	return n.traderAmount + n.extra.Total() + n.parcel.Space()
}

// room is what her hold can carry besides shot and a sealed parcel.
func (p Passage) room() int {
	return p.Vessel.Specs().Hold + p.Vessel.Fittings.Special.Space() - p.Parcel.Space() - p.Vessel.AmmoSpace()
}

func (p Passage) validManifest() bool {
	if p.Extra == (economy.Manifest{}) && p.Parcel.Space() == 0 {
		return true // Older voyages keep their load even after a refit.
	}
	if p.Extra[p.Good] != 0 {
		return false
	}
	if c := p.Parcel; c.Space() > 0 && (!c.Valid() || c.Stolen || c.Ship != p.Ship.ID || c.Voyage != p.Shipment || c.Buyer != p.Destination) {
		return false
	}
	load := p.Extra
	load[p.Good] = p.Amount
	room := p.room()
	for _, units := range load {
		if units < 0 || units > room {
			return false
		}
	}
	return load.Used() <= room
}

// CargoOrder previews a transfer. The seal is indivisible.
type CargoOrder struct {
	Goods economy.Manifest
	Seal  bool
}

func (o CargoOrder) Size() int {
	n := o.Goods.Total()
	if o.Seal {
		n++
	}
	return n
}

func (n *Npc) ClaimLimit(hold *economy.CargoHold, victory bool) int {
	limit := n.LoadSize()
	if !victory {
		limit /= 2
	}
	return min(hold.Fits(n.traderGood), n.traderAmount, limit)
}

func (n *Npc) Fits(hold *economy.CargoHold, o CargoOrder, victory bool) bool {
	room := n.LoadSize()
	if !victory {
		room /= 2
	}
	projected := *hold
	if o.Seal {
		if n.parcel.Space() == 0 || hold.Parcel.Space() != 0 || hold.FreeSpace() == 0 {
			return false
		}
		projected.Parcel = n.parcel
		room--
	}
	aboard := n.Manifest()
	for g, units := range o.Goods {
		if units < 0 || units > aboard[g] || units > room || projected.Add(economy.Good(g), units) != units {
			return false
		}
		room -= units
	}
	return true
}

// TransferManifest validates the entire order before either ship moves a
// crate. The caller knows whether this is a toll or a victory.
func (n *Npc) TransferManifest(hold *economy.CargoHold, o CargoOrder, victory, stolen bool) bool {
	if n.response != Yielded || !n.Fits(hold, o, victory) || o.Size() == 0 {
		return false
	}
	if o.Seal {
		n.parcel.MoveTo(&hold.Parcel, hold.FreeSpace())
		hold.Parcel.Stolen = stolen
	}
	for _, g := range economy.AllGoods {
		hot := 0
		if stolen {
			hot = o.Goods[g]
		}
		hold.Load(g, o.Goods[g], hot)
		if g == n.traderGood {
			n.traderAmount -= o.Goods[g]
		} else {
			n.extra[g] -= o.Goods[g]
		}
	}
	n.response = Claimed
	return true
}

// TakeOn loads goods handed across at sea. The whole lot fits or none of it.
func (n *Npc) TakeOn(g economy.Good, units int) bool {
	if units <= 0 || !g.Valid() {
		return false
	}
	p := n.Passage()
	load := n.Manifest()
	load[g] += units
	if load.Used() > p.room() {
		return false
	}
	if n.traderAmount == 0 {
		n.traderGood = g // An empty lead lot gives way.
	}
	n.traderAmount = load[n.traderGood]
	load[n.traderGood] = 0
	n.extra = load
	return true
}
