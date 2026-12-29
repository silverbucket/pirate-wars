package mutiny

// EventKind names something a player should see, hear or be told.
type EventKind int

const (
	Hit EventKind = iota
	Clash
	Fallen
	Parried
	Blocked
	Broken // your guard
	Turned // your strike met theirs
	Cracked
	Swung
	Behind
	Rounding // the ringleader swings all the way round
	Spun
	Joined
	Armed
	Through
	Saving
	Clearing
	Doubted
	RallyWon
	LetGoStrike // a held Strike does nothing against a guard
	GaveUp
	Interrupted
	Relieved
	Harried
	Shoved
	WindUp
	KeepOff // the ringleader cuts at everyone who comes near
	Reserve
	Hauling
	Loosened
	Lurched
	Jabbed
	LetGo
	LockedBelow
	Shamed
	Paid // an earlier choice helps you now
	ToTheHelm
	HelmTaken
	OffTheWheel
	Lunged
	Threw
	HeldBack
	Decided
	Spent
	Risen
	PathCleared
	OneMore
	Pinned
	TookBack
	PressedIn
	GotUp
	Grabbed
	StageBegan
	Over
	BrokenPlank
	FromHatch
	LastStand
	Protected
	FlagAlarm
	PowderLit
	TrapBurst
	LastExchange
	Signature
	RunnerDown
)

type Event struct {
	Kind EventKind
	Vec
	Who  *Man
	By   []*Man
	N    int
	What string
	// What was particular about it.
	First, Last, Tired, Both, Turned, Struck, Off, Again bool
}

func (g *Fight) say(e Event) { g.Events = append(g.Events, e) }

// pay notes the one time each opening helps you again later.
func (g *Fight) pay(what string) {
	if !g.paid[what] {
		g.paid[what] = true
		g.say(Event{Kind: Paid, What: what})
	}
}
