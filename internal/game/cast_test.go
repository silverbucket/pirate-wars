package game

import (
	"slices"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestGalleryDealsEveryCaptainOnce(t *testing.T) {
	var firsts []int
	for seed := range uint64(200) {
		order := gallery(seed)
		sorted := slices.Sorted(slices.Values(order))
		if len(order) != portraitCount/2 || len(slices.Compact(sorted)) != len(order) || !slices.Equal(order, gallery(seed)) {
			t.Fatalf("seed %d deals %v", seed, order)
		}
		firsts = append(firsts, order[0])
	}
	slices.Sort(firsts)
	if len(slices.Compact(firsts)) != portraitCount/2 {
		t.Fatal("some captains never come first")
	}
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	old := ViewType
	defer func() { ViewType = old }()
	gs.openCreator()
	ViewType = world.ViewTypeCreator
	seen := map[int]bool{}
	for range portraitCount / 2 {
		seen[gs.creator.face] = true
		gs.creatorKey("Right")
	}
	if len(seen) != portraitCount/2 || gs.creator.face != gs.face(0) {
		t.Fatal("the gallery skips captains or doesn’t come round")
	}
}

func TestSailorsMetTogetherLookDifferent(t *testing.T) {
	repeats, pairs := 0, 0
	for seed := range uint64(200) {
		gs := GameState{seed: seed, faces: dealFaces(seed)}
		gs.company, gs.recruits = generateCompany(seed, gs.faces, common.WideSea.Ports)
		gs.castPortraits()
		for home := 2; home <= len(gs.recruits)+1; home++ {
			a, b := officerCast[gs.portraits[gs.face(home-1)]], officerCast[gs.portraits[gs.face(home)]]
			pairs++
			if a.hue == b.hue {
				repeats++
			}
		}
	}
	if repeats*100 > pairs {
		t.Fatalf("%d of %d neighbours share a backdrop", repeats, pairs)
	}
}

func TestNewCareersOfferStrangers(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	for home := range 5 {
		gs.meetFace(home)
	}
	if len(gs.settings.Met) != 5 || familiar(42, gs.settings.Met) != 5 {
		t.Fatalf("met %v, familiar %d", gs.settings.Met, familiar(42, gs.settings.Met))
	}
	if n := familiar(strangerSeed(gs.settings.Met), gs.settings.Met); n > 1 {
		t.Fatalf("a new career repeats %d of 5 faces", n)
	}
	for home := range 60 {
		gs.settings.Met = append(gs.settings.Met, 1000+home)
	}
	gs.meetFace(0)
	if n := len(gs.settings.Met); n != facesRemembered {
		t.Fatalf("remembers %d faces", n)
	}
}

func TestEveryoneAboardIsRemembered(t *testing.T) {
	keepView(t)
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	aboard := func(when string) {
		t.Helper()
		if n := familiar(gs.seed, gs.settings.Met); n < 2 {
			t.Fatalf("%s remembers %d of the captain and first officer", when, n)
		}
	}
	gs.settings.Begun = true
	ViewType = world.ViewTypeTitle
	gs.handleKeyPress("Space")
	aboard("a quick voyage")

	gs.company.Teacher, gs.company.Training = gs.company.Officers[0].Name, trainingGoal
	gs.companyPage = crewPage
	met := len(gs.settings.Met)
	gs.promoteHand()
	if len(gs.settings.Met) != met+1 {
		t.Fatalf("a promotion left %v", gs.settings.Met)
	}

	for _, item := range lossKeyMap() {
		if item.label == "New voyage" {
			item.exec(gs)
		}
	}
	aboard("a voyage after a loss")
}

func TestPastsBelongToThePerson(t *testing.T) {
	pasts := map[string]bool{}
	for _, s := range slices.Concat(captainCast[:], officerCast[:]) {
		for _, p := range s.pasts {
			if p == "" || pasts[p] {
				t.Fatalf("empty or repeated past %q", p)
			}
			pasts[p] = true
		}
	}
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	loaded, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	for home := range 18 {
		if face := gs.face(home); gs.pastOf(face) != loaded.pastOf(face) {
			t.Fatal("a past changed on load")
		}
	}
}
