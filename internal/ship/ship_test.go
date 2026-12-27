package ship

import (
	"os/exec"
	"strings"
	"testing"
)

func TestVoyageSloopSpeed(t *testing.T) {
	s := New(Sloop)
	for damage := 0; damage < 100; damage++ {
		s.H = 100 - damage
		for _, fitted := range []bool{false, true} {
			s.Fittings.FineSails = fitted
			base := .55
			if fitted {
				base += .1
			}
			want := base * (1 - float64(damage/10*5)/100)
			if got := s.BaseSpeed(.55, .1); got != want {
				t.Fatalf("damage %d, fitted %v: speed %v want %v", damage, fitted, got, want)
			}
		}
	}
}

func TestShipDependencies(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", ".").CombinedOutput()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, out)
	}
	for _, path := range strings.Fields(string(out)) {
		switch path {
		case "pirate-wars/internal/ship", "pirate-wars/internal/common", "pirate-wars/internal/economy":
			continue
		}
		if strings.HasPrefix(path, "pirate-wars") || strings.Contains(path, "ebiten") {
			t.Errorf("ship depends on %s", path)
		}
	}
}
