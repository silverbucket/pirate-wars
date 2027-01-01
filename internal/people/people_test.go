package people

import (
	"os/exec"
	"strings"
	"testing"
)

func TestDependencies(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", ".").CombinedOutput()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, out)
	}
	for _, path := range strings.Fields(string(out)) {
		switch path {
		case "pirate-wars/internal/people", "pirate-wars/internal/common":
			continue
		}
		if strings.HasPrefix(path, "pirate-wars") || strings.Contains(path, "ebiten") {
			t.Errorf("people depends on %s", path)
		}
	}
}

func TestOnePersonKeepsTheirRecordThroughEveryShip(t *testing.T) {
	var b Book
	mara := b.Add(Person{ID: OfficerID(3), Name: "Mara Quill", Calling: Officer})
	mara.Please(Memory{What: Favour, Tick: 5}, 20)
	skipper := b.Add(Person{Name: "Tom Reed", Calling: Captain, Ship: "ship-1"})
	skipper.Hurt(Memory{What: Seized, Tick: 9}, -25)

	b.Command(mara, "ship-1")
	if b.ByID(skipper.ID) != nil || len(b.People) != 1 {
		t.Fatal("kept a stranger who lost the ship")
	}
	if b.Aboard("ship-1", "Mara Quill") != mara || b.Aboard("ship-1", "Tom Reed") != nil {
		t.Fatal("wrong captain aboard")
	}
	if b.Add(Person{ID: OfficerID(3), Name: "Mara Quill"}) != mara || mara.Regard != 20 {
		t.Fatal("copied an officer")
	}
	b.Leave(mara)
	if mara.Ship != "" || b.ByID(OfficerID(3)) != mara {
		t.Fatal("lost an officer with the ship")
	}
	if next := b.Add(Person{Name: "Ann Pike", Ship: "ship-2"}); next.ID == skipper.ID {
		t.Fatal("reused a number")
	}
}

func TestMemoriesKeepTheWorstInjuryAndLastKindness(t *testing.T) {
	p := &Person{}
	p.Hurt(Memory{What: BrokePay, Tick: 2}, -60)
	p.Hurt(Memory{What: MissedPay, Tick: 3}, -60)
	if p.Regard != -100 || p.Injury.What != BrokePay || !p.Enemy() {
		t.Fatalf("lost the worst injury: %+v", p)
	}
	p.Please(Memory{What: Rescued, Tick: 4}, 20)
	p.Please(Memory{What: Released, Tick: 6}, 10)
	if p.Regard != -70 || p.Kindness.What != Released || p.Rescued != 4 || p.Released != 6 || p.Latest() != p.Kindness {
		t.Fatalf("wrong kindness: %+v", p)
	}
}

func TestBookForgetsTheFaintestStrangerFirst(t *testing.T) {
	var b Book
	officer := b.Add(Person{ID: OfficerID(0), Name: "Officer"})
	for range 3 * maxPeople {
		p := b.Add(Person{Name: "Skipper"})
		p.Feel(-25)
	}
	friend := b.Add(Person{Name: "Friend"})
	friend.Feel(50)
	b.Add(Person{Name: "New"})
	if len(b.People) != maxPeople || b.ByID(friend.ID) == nil || b.ByID(OfficerID(0)) != officer || !b.Valid(0) {
		t.Fatalf("%d people", len(b.People))
	}
}

func TestNewCaptainStartsAgainWithEveryoneButTheCrew(t *testing.T) {
	var b Book
	officer := b.Add(Person{ID: OfficerID(1), Name: "Officer", Regard: 30})
	governor := b.Add(Person{ID: "governor", Name: "Governor", Home: "port", Regard: 50, Rescued: 1})
	b.Add(Person{Name: "Skipper", Ship: "ship-1", Regard: -25})
	b.NewCaptain(func(p *Person) bool { return p == officer })
	if len(b.People) != 2 || officer.Regard != 30 || governor.Regard != 0 || governor.Rescued != 0 || governor.Home != "port" {
		t.Fatal("wrong regard for the new captain")
	}
}

func TestInvalidBooks(t *testing.T) {
	for name, people := range map[string][]*Person{
		"missing":       {nil},
		"no name":       {{ID: "a"}},
		"copy":          {{ID: "a", Name: "A"}, {ID: "a", Name: "A"}},
		"shared ship":   {{ID: "a", Name: "A", Ship: "s"}, {ID: "b", Name: "B", Ship: "s"}},
		"dead captain":  {{ID: "a", Name: "A", Ship: "s", Dead: true}},
		"unissued":      {{ID: "person-1", Name: "A"}},
		"regard":        {{ID: "a", Name: "A", Regard: 101}},
		"future injury": {{ID: "a", Name: "A", Injury: Memory{What: Seized, Tick: 12}}},
		"odd kindness":  {{ID: "a", Name: "A", Kindness: Memory{What: Seized, Tick: 1}}},
		"future date":   {{ID: "a", Name: "A", Helped: 12}},
	} {
		if (&Book{People: people}).Valid(10) {
			t.Errorf("accepted %s", name)
		}
	}
}
