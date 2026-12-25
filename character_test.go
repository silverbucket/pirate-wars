package main

import "testing"

func TestCharactersAreStable(t *testing.T) {
	p := customCharacter()
	for i, background := range backgrounds {
		p.setBackground(i)
		if !p.valid() || p.Background != background {
			t.Fatalf("invalid start for %s: %+v", background, p)
		}
	}
	for id := range 32 {
		p := generatedCharacter(42, id)
		if !p.valid() || p != generatedCharacter(42, id) {
			t.Fatalf("invalid or unstable profile for %d: %+v", id, p)
		}
	}
}
