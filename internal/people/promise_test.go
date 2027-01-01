package people

import "testing"

func TestEscortNeedsTheLastDayBesideThem(t *testing.T) {
	p := Promise{Ship: "s", Port: "p", Made: 1}
	for tick := 1; tick <= 100; tick++ {
		p.Watch(EscortRange)
	}
	if !p.Kept(100) {
		t.Fatal("refused a full escort")
	}
	p.Watch(EscortRange + 1)
	for tick := 102; tick < 101+EscortTicks; tick++ {
		p.Watch(0)
	}
	if p.Kept(100 + EscortTicks) {
		t.Fatal("forgot that you left")
	}
	p.Watch(0)
	if !p.Kept(101 + EscortTicks) {
		t.Fatal("refused a full last day")
	}
	late := Promise{Ship: "s", Port: "p", Made: 101}
	late.Watch(3)
	late.Watch(3)
	if !late.Kept(102) || (Promise{}).Kept(5) {
		t.Fatal("wrong late promise")
	}
}

func TestBetrayalLocksHelpUntilItIsMadeGood(t *testing.T) {
	for _, amends := range []Event{Rescued, Repaid} {
		p := Person{Regard: 90}
		p.Hurt(Memory{What: BrokeWord, Tick: 3}, -40)
		p.Hurt(Memory{What: Seized, Tick: 4}, 0)
		if !p.Friend() || p.Helps() {
			t.Fatal("helped somebody who betrayed them")
		}
		p.Please(Memory{What: Released, Tick: 5}, 10)
		if p.Helps() {
			t.Fatal("a small kindness settled a betrayal")
		}
		p.Please(Memory{What: amends, Tick: 6}, 15)
		if !p.Helps() || p.Injury != (Memory{}) {
			t.Fatalf("%s settled nothing", amends)
		}
	}
}

func TestPromiseEndsWithTheShipOrTheCaptain(t *testing.T) {
	word := Promise{Ship: "s", Port: "p", Made: 1}
	var b Book
	p := b.Add(Person{ID: Bobbin, Name: "Red Bobbin", Ship: "s", Promise: word})
	b.Command(p, "s")
	if p.Promise != word || !b.Valid(3) {
		t.Fatal("lost a promise still running")
	}
	b.Leave(p)
	p.Due = 50
	if p.Promise.Held() || !b.Valid(3) {
		t.Fatal("kept a promise about a lost ship")
	}
	b.NewCaptain(func(*Person) bool { return false })
	if p.Due != 50 {
		t.Fatal("a new captain changed their next command")
	}
	b.Command(p, "s2")
	p.Promise = Promise{Ship: "s2", Port: "p", Made: 1}
	b.NewCaptain(func(*Person) bool { return false })
	if p.Due != 0 || p.Promise.Held() {
		t.Fatal("your heir inherited your word")
	}
}

func TestInvalidPromises(t *testing.T) {
	for name, p := range map[string]Person{
		"no ship":     {Promise: Promise{Port: "p", Made: 1}},
		"no port":     {Promise: Promise{Ship: "s", Made: 1}},
		"future":      {Promise: Promise{Ship: "s", Port: "p", Made: 12}},
		"undated":     {Promise: Promise{Ship: "s", Port: "p"}},
		"too long":    {Promise: Promise{Ship: "s", Port: "p", Made: 5, Beside: 7}},
		"due at sea":  {Ship: "s", Due: 20},
		"due and bad": {Due: -1},
	} {
		p.ID, p.Name = Bobbin, "Red Bobbin"
		if (&Book{People: []*Person{&p}}).Valid(10) {
			t.Errorf("accepted %s", name)
		}
	}
}
