package economy

import "math/rand"

// TownMarket holds stock and buy prices for a town.
type TownMarket struct {
	stock  Manifest
	prices Manifest // buy prices, recalculated from stock
}

func NewTownMarket(cfg Config, rng *rand.Rand) TownMarket {
	if rng == nil {
		rng = rand.New(rand.NewSource(1))
	}
	m := TownMarket{}
	for _, g := range AllGoods {
		min, max := cfg.StockRange(g)
		if max < min {
			max = min
		}
		stock := min
		if max > min {
			stock = min + rng.Intn(max-min+1)
		}
		m.stock[g] = stock
	}
	m.RecalcBuyPrices(cfg)
	return m
}

func (m *TownMarket) Stock(g Good) int {
	return m.stock[g]
}

// BuyPrice returns the current buy price (player buys from town).
func (m *TownMarket) BuyPrice(g Good) int {
	return m.prices[g]
}

// Price is an alias for BuyPrice.
func (m *TownMarket) Price(g Good) int {
	return m.BuyPrice(g)
}

// SellPrice returns what the town pays per unit when the player sells.
func (m *TownMarket) SellPrice(g Good, cfg Config) int {
	return SellPriceAtBuy(m.BuyPrice(g), cfg.SellPercent)
}

func (m *TownMarket) RecalcBuyPrices(cfg Config) {
	for _, g := range AllGoods {
		min, max := cfg.StockRange(g)
		m.prices[g] = BuyPriceAtStock(cfg, g, m.stock[g], min, max)
	}
}

// SetStock changes one stock and reprices that good. RecalcBuyPrices applies a new config to the whole market.
func (m *TownMarket) SetStock(g Good, stock int, cfg Config) {
	if stock < 0 {
		stock = 0
	}
	m.stock[g] = stock
	low, high := cfg.StockRange(g)
	m.prices[g] = BuyPriceAtStock(cfg, g, stock, low, high)
}

func (m *TownMarket) AddStock(g Good, amount int) {
	if amount > 0 {
		m.stock[g] += amount
	}
}

func (m *TownMarket) RemoveStock(g Good, amount int) int {
	if amount <= 0 {
		return 0
	}
	have := m.stock[g]
	if have <= 0 {
		return 0
	}
	removed := amount
	if removed > have {
		removed = have
	}
	m.stock[g] -= removed
	return removed
}

// BuyFromTown reprices each unit so a batch costs the same as repeated dock clicks.
func BuyFromTown(market *TownMarket, cargo *CargoHold, gold *int, cfg Config, g Good, qty int) int {
	if gold == nil {
		return 0
	}
	bought := 0
	for bought < qty && market.Stock(g) > 0 {
		price := market.BuyPrice(g)
		if price <= 0 || *gold < price || cargo.Add(g, 1) == 0 {
			break
		}
		*gold -= price
		market.SetStock(g, market.Stock(g)-1, cfg)
		bought++
	}
	return bought
}

// SellToTown pays the current offer for each unit as the shortage eases.
func SellToTown(market *TownMarket, cargo *CargoHold, gold *int, cfg Config, g Good, qty int) int {
	if gold == nil {
		return 0
	}
	sold := 0
	for sold < qty && cargo.Remove(g, 1) > 0 {
		*gold += market.SellPrice(g, cfg)
		market.SetStock(g, market.Stock(g)+1, cfg)
		sold++
	}
	return sold
}
