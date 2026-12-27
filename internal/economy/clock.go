package economy

// Clock tracks world time in ticks. See Date for how the player reads it.
type Clock struct {
	tick int
}

func NewClock() *Clock { return &Clock{} }

// ClockAt resumes an existing voyage without replaying elapsed ticks.
func ClockAt(tick int) *Clock { return &Clock{tick: tick} }

func (c *Clock) Tick() { c.tick++ }

func (c *Clock) CurrentTick() int { return c.tick }

// Date is today's date.
func (c *Clock) Date() Date { return DateAt(c.tick) }
