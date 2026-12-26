package main

import "fmt"

// Quarters carries the unpaid fraction of one gold across sales, so
// selling a shipment crate by crate cannot change the harbour's share.
type rescueDebt struct {
	Owed, Quarters int
}

func (d rescueDebt) valid() bool {
	return d.Owed >= 0 && d.Owed <= 120 && d.Quarters >= 0 && d.Quarters < 4 && (d.Owed != 0 || d.Quarters == 0)
}

// Quote on a copy. Commit the new balance only when the sale goes through.
func (d rescueDebt) split(gross int) (int, rescueDebt) {
	if d.Owed == 0 {
		return gross, d
	}
	d.Quarters += gross % 4
	cut := min(d.Owed, gross/4+d.Quarters/4)
	d.Owed -= cut
	d.Quarters %= 4
	if d.Owed == 0 {
		d.Quarters = 0
	}
	return gross - cut, d
}

// Cargo taken as a prize pays on sale. Cash prizes pay on collection.
func (gs *GameState) creditSale(gross int) int {
	net, next := gs.debt.split(gross)
	gs.debt = next
	paid := gs.creditGold(net)
	if cut := gross - net; cut > 0 {
		gs.record(logEntry{Event: logEvent(fmt.Sprintf("Rescue debt · %dg of %dg withheld · %dg left", cut, gross, next.Owed))})
	}
	return paid
}
