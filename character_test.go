package main

import "testing"

func TestCharacterStartsWithEqualBudget(t *testing.T) {
	p := customCharacter()
	for i, background := range backgrounds {
		p.setBackground(i)
		if !p.valid() || p.Background != background || p.Spent != 0 {
			t.Fatalf("invalid starting allocation for %s: %+v", background, p)
		}
	}
	for id := range 32 {
		p := generatedCharacter(42, id)
		if !p.valid() || p.Spent != 0 || p != generatedCharacter(42, id) {
			t.Fatalf("invalid or unstable profile for %d: %+v", id, p)
		}
	}
}

func TestCharacterSpendsOnlyEarnedPoints(t *testing.T) {
	p := customCharacter()
	before := p
	if p.level(2) != 1 || p.improve(0, 2) || p.improve(-1, 3) || p.improve(8, 3) || p != before {
		t.Fatal("invalid improvement changed the character")
	}
	if p.level(3) != 2 || p.points(3) != 1 || !p.improve(0, 3) || !p.valid() ||
		p.Attributes[0] != before.Attributes[0]+1 || p.improve(1, 3) || p.points(3) != 0 {
		t.Fatalf("first level should award one point: %+v", p)
	}
	for p.Attributes[0] < maxAttribute {
		if !p.improve(0, 30) {
			t.Fatal("could not spend banked points")
		}
	}
	before = p
	if p.improve(0, 30) || p != before || !p.improve(1, 30) || !p.valid() {
		t.Fatal("a capped attribute should leave the point available")
	}
	p.Spent--
	if p.valid() {
		t.Fatal("accepted a character with an unaccounted improvement")
	}
}
