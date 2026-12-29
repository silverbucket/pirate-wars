package game

import (
	"encoding/json"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"pirate-wars/internal/storage"
	"pirate-wars/internal/world"
)

// The game saves in states no player would choose to save in. Press keys at
// random and require every state it saves to load back unchanged.
// PIRATE_WARS_SOAK sets how many voyages to play.
func TestRandomPlayAlwaysLoads(t *testing.T) {
	keepView(t)
	voyages, _ := strconv.Atoi(os.Getenv("PIRATE_WARS_SOAK"))
	first, _ := strconv.Atoi(os.Getenv("PIRATE_WARS_SOAK_FROM"))
	keys := []string{"Enter", "Enter", "Escape", "Escape", "Space", "Up", "Down", "Left", "Right", "Tab", "Backspace", "1", "1", "2", "3", "4", "5", "8"}
	for c := 'A'; c <= 'Z'; c++ {
		keys = append(keys, string(c))
	}
	checks, kinds := 0, map[string]int{}
	for seed := first; seed < first+max(2, voyages); seed++ {
		rng := rand.New(rand.NewPCG(uint64(seed), 77))
		dir := t.TempDir()
		gs := atTitle(t, dir, uint64(seed))
		var trail []string
		if seed%4 == 3 {
			gs.beginBattleVoyage()
		} else if seed%4 == 1 {
			gs.settings.Begun = false
			press(gs, "Enter", "Enter", "Enter") // A first career, ashore on the short quay.
			if !gs.shortQuay() || ViewType != world.ViewTypeDock {
				t.Fatal("no first quay")
			}
		} else {
			press(gs, "Space")
		}
		// Gold opens more of the game than a new captain could afford.
		gs.hold.Gold += rng.IntN(300)
		for range 700 {
			before := gs.saves.owned
			if rng.IntN(3) == 0 {
				for range rng.IntN(60) {
					gs.advanceTravel(4) // One tick a call.
					gs.autosave()
				}
			} else {
				k := keys[rng.IntN(len(keys))]
				trail = append(trail, k)
				press(gs, k)
			}
			if ViewType == world.ViewTypeTitle || ViewType == world.ViewTypeLoss || ViewType == world.ViewTypeCreator || ViewType == world.ViewTypeCareers || gs.ending != sailingCareer {
				break
			}
			if gs.saves.failed {
				t.Fatalf("seed %d: could not save after %v", seed, trail)
			}
			if gs.saves.owned == before || rng.IntN(5) != 0 {
				continue
			}
			data, err := storage.Read(filepath.Join(dir, careerFile(gs.world.Sea().Chart, gs.saves.id, currentSave)))
			if err != nil {
				t.Fatal(err)
			}
			again, err := gs.readVoyage(data)
			if err != nil {
				t.Fatalf("seed %d, view %d, tick %d: %v after %v", seed, ViewType, gs.clock.CurrentTick(), err, trail)
			}
			saved, _ := decodeCareer(data)
			want, _ := json.Marshal(saved)
			got, _ := json.Marshal(again.snapshot())
			if string(want) != string(got) {
				t.Fatalf("seed %d, view %d: loaded another state after %v\n%s\n%s", seed, ViewType, trail, want, got)
			}
			checks++
			kinds[strconv.Itoa(ViewType)]++
		}
	}
	if checks == 0 {
		t.Fatal("checked nothing")
	}
	t.Logf("%d saves checked, by view: %v", checks, kinds)
}
