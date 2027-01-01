package economy

// CargoHold tracks goods with a fixed capacity.
type CargoHold struct {
	capacity  int
	OpenCrate bool // Reserved by the guns. Only sealed goods can change hands.
	Parcel    Parcel
	items     Manifest
	stolen    Manifest // How many of those you robbed somebody of.
	bought    Manifest // How many of the rest you paid for.
}

func NewCargoHold(capacity int) CargoHold {
	return CargoHold{capacity: capacity}
}

func (c *CargoHold) Capacity() int {
	return c.capacity
}

// SetCapacity refits the hold. Goods already aboard stay.
func (c *CargoHold) SetCapacity(n int) { c.capacity = n }

// Total counts pieces for tolls, sales and crew shares. Used measures space.
func (c CargoHold) Total() int { return c.items.Total() + c.Parcel.Space() }
func (c CargoHold) Used() int  { return c.items.Used() + c.Reserved() }

// Reserved counts occupied spaces outside the manifest.
func (c CargoHold) Reserved() int {
	n := c.Parcel.Space()
	if c.OpenCrate {
		n++
	}
	return n
}

func (c CargoHold) Manifest() Manifest { return c.items }
func (c CargoHold) Fits(g Good) int    { return c.items.Fits(g, c.capacity-c.Reserved()) }

// FreeSpace is the displayed headroom. Always use Fits for a particular good.
func (c CargoHold) FreeSpace() int { return max(0, c.capacity-c.Used()) }

func (c *CargoHold) Amount(g Good) int {
	if int(g) < 0 || int(g) >= len(c.items) {
		return 0
	}
	return c.items[g]
}

func (c *CargoHold) Set(g Good, amount int) {
	if int(g) >= 0 && int(g) < len(c.items) {
		c.items[g] = max(0, amount)
		c.SetStolen(g, c.stolen[g])
	}
}

func (c *CargoHold) Stolen(g Good) int {
	if int(g) < 0 || int(g) >= len(c.stolen) {
		return 0
	}
	return c.stolen[g]
}

// SetStolen says how many of the units aboard are stolen.
func (c *CargoHold) SetStolen(g Good, n int) {
	if int(g) >= 0 && int(g) < len(c.stolen) {
		c.stolen[g] = max(0, min(n, c.items[g]))
		c.SetBought(g, c.bought[g])
	}
}

// SameGoods compares two holds without asking who paid for what.
func (c CargoHold) SameGoods(other CargoHold) bool {
	other.bought = c.bought
	return c == other
}

func (c *CargoHold) Bought() Manifest { return c.bought }

// SetBought says how many of the units aboard you paid for. None of those are
// stolen.
func (c *CargoHold) SetBought(g Good, n int) {
	if int(g) >= 0 && int(g) < len(c.bought) {
		c.bought[g] = max(0, min(n, c.items[g]-c.stolen[g]))
	}
}

func (c *CargoHold) TotalStolen() int {
	n := c.stolen.Total()
	if c.Parcel.Stolen {
		n++
	}
	return n
}

// Load adds units that are partly stolen, stolen ones first. It returns how
// many came aboard and how many of those were stolen.
func (c *CargoHold) Load(g Good, amount, stolen int) (added, hot int) {
	added = c.Add(g, amount)
	hot = max(0, min(added, stolen))
	c.SetStolen(g, c.Stolen(g)+hot)
	return added, hot
}

// Unload removes units and says how many were stolen. Those go first.
func (c *CargoHold) Unload(g Good, amount int) (removed, hot int) {
	was := c.Stolen(g)
	removed = c.Remove(g, amount)
	return removed, was - c.Stolen(g)
}

// Add returns how many units were actually added.
func (c *CargoHold) Add(g Good, amount int) int {
	if amount <= 0 {
		return 0
	}
	space := c.Fits(g)
	if space <= 0 {
		return 0
	}
	added := amount
	if added > space {
		added = space
	}
	c.items[g] += added
	return added
}

// Remove returns how many units were actually removed. Stolen ones go first,
// then those you paid for.
func (c *CargoHold) Remove(g Good, amount int) int {
	if amount <= 0 {
		return 0
	}
	have := c.Amount(g)
	if have <= 0 {
		return 0
	}
	removed := amount
	if removed > have {
		removed = have
	}
	c.items[g] -= removed
	c.bought[g] -= max(0, removed-c.stolen[g])
	c.SetStolen(g, c.stolen[g]-removed)
	return removed
}

func (c CargoHold) Summary() string {
	return formatCargoSummary(c.items[:])
}

func formatCargoSummary(items []int) string {
	parts := make([]string, 0, len(AllGoods))
	for i, g := range AllGoods {
		if items[i] > 0 {
			parts = append(parts, g.Label()+":"+itoa(items[i]))
		}
	}
	if len(parts) == 0 {
		return "empty"
	}
	out := parts[0]
	for _, p := range parts[1:] {
		out += ", " + p
	}
	return out
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var digits [20]byte
	i := len(digits)
	for n > 0 {
		i--
		digits[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		digits[i] = '-'
	}
	return string(digits[i:])
}

// Pack previews the units that would fit in this hold, in manifest order.
func (c CargoHold) Pack(from Manifest) Manifest {
	return c.items.Pack(from, c.capacity-c.Reserved())
}
