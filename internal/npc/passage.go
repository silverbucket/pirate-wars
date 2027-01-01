package npc

import (
	"math/rand/v2"
	"slices"
	"strings"
	"unicode"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/entities"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/town"

	"go.uber.org/zap"
)

// Passage keeps the complete trader, including the return port. Only chart
// data such as the route heat maps comes from the regenerated towns.
type Passage struct {
	Ship                entities.Navigation
	Vessel              ship.Ship
	Name, Flag          string
	Byname              string `json:",omitempty"`
	Target, Shipment    int
	Origin, Destination string
	Good                economy.Good
	Amount              int
	Extra               economy.Manifest `json:",omitzero"`
	Parcel              economy.Parcel   `json:",omitzero"`
	Response            DemandResponse
	SparedBy            int
	Waiting             bool
	News                []Report `json:",omitempty"`
}

func (n *Npc) Passage() Passage {
	dest, _ := n.DestinationTown()
	p := Passage{
		Ship: n.avatar.Navigation(), Vessel: n.vessel, Name: n.name, Byname: n.byname, Flag: n.flag,
		Target: n.agenda.tradeTarget, Shipment: n.shipment, Destination: dest.GetID(),
		Good: n.traderGood, Amount: n.traderAmount, Extra: n.extra, Parcel: n.parcel, Response: n.response,
		SparedBy: n.sparedBy, Waiting: n.waiting, News: slices.Clone(n.news),
	}
	if len(n.agenda.tradeRoute) == 2 {
		p.Origin = n.agenda.tradeRoute[p.Target^1].GetID()
	}
	return p
}

// Restore preserves movement order and consumes no draws from the voyage RNG.
// The caller checks identities and positions against the rest of the fleet.
func Restore(passages []Passage, towns *town.Towns, logger *zap.SugaredLogger, rng *rand.Rand, water func(common.Coordinates) bool) (*Npcs, bool) {
	ns := &Npcs{rng: rng, logger: logger, list: make([]Npc, 0, len(passages))}
	for _, p := range passages {
		if !p.Vessel.Valid() || p.Vessel.H == 0 || strings.TrimSpace(p.Name) == "" || strings.IndexFunc(p.Name+p.Byname, unicode.IsControl) >= 0 {
			return nil, false
		}
		i := slices.IndexFunc(common.Flags, func(f common.Flag) bool { return f.Name == p.Flag })
		if i < 0 {
			return nil, false
		}
		flag := common.Flags[i]
		from, to := towns.GetByID(p.Origin), towns.GetByID(p.Destination)
		if p.Shipment < 0 || p.Target < 0 || p.Target > 1 || from == nil || to == nil || !separatePorts(*from, *to, water) {
			return nil, false
		}
		route := make([]town.Town, 2)
		route[p.Target], route[p.Target^1] = *to, *from
		if p.Response > ShipRefused || p.Response == Robbed && p.Amount == 0 || p.Amount < 0 || !p.Good.Valid() || !p.validManifest() {
			return nil, false
		}
		if p.SparedBy < 0 || p.SparedBy != 0 && p.Response != NoDemand && p.Response != SafePassage && p.Response != Robbed {
			return nil, false
		}
		if len(p.News) > carriedNews+1 || slices.ContainsFunc(p.News, func(r Report) bool { return !r.Valid(towns) }) {
			return nil, false
		}
		avatar := entities.CreateAvatarWithID(p.Ship.ID, p.Ship.Position, flag.Ship, flag.Color)
		if !avatar.RestoreNavigation(p.Ship) {
			return nil, false
		}
		ns.list = append(ns.list, Npc{
			eType: "NPC", vessel: p.Vessel, name: p.Name, byname: p.Byname, flag: p.Flag, ship: flag.Ship, logger: logger, avatar: avatar,
			agenda:   Agenda{tradeTarget: p.Target, tradeRoute: route},
			shipment: p.Shipment, traderGood: p.Good, traderAmount: p.Amount, extra: p.Extra, parcel: p.Parcel, response: p.Response, sparedBy: p.SparedBy, waiting: p.Waiting, news: slices.Clone(p.News),
		})
	}
	return ns, true
}
