package game

import (
	"math"
	"path/filepath"
	"strings"
	"testing"

	"pirate-wars/internal/ship"
	"pirate-wars/internal/world"
)

func captainTrial(t *testing.T) (*GameState, *prizeShip) {
	t.Helper()
	gs := crewVoyage(t, 1)
	gs.saves.dir = t.TempDir()
	if err := gs.openTrial("../../docs/plan/evidence/career-crew.sav"); err != nil {
		t.Fatal(err)
	}
	press(gs, "Y")
	return gs, gs.shownShip()
}

func TestPrizeCaptainAppointment(t *testing.T) {
	gs, p := captainTrial(t)
	h := *gs.company.helmsman()
	base := gs.prizeSpeed(p)
	clickWatch(t, gs, "Appoint Hailey")
	c := &gs.company
	if a := c.prizeCommand(p.ID); a == nil || a.Officer != h || c.helmsman() != nil || len(c.Officers) != 0 || len(c.people()) != 1 {
		t.Fatal("expected one navigator, now commanding the brig")
	}
	if c.aboardHands() != 12 || p.Hands != 8 || gs.payDue() != 10 || gs.mealsLeft() != 3 || math.Abs(gs.prizeSpeed(p)/base-1.10) > 1e-8 {
		t.Fatal("command must change sailing, not headcounts, stores or payroll")
	}
	press(gs, "K")
	cards := gs.crewCardList()
	last := cards[len(cards)-1]
	if last.hero == nil || *last.hero != h || last.title != "Captains "+p.Name {
		t.Fatal("missing captain on the crew board")
	}
	gs.crewIndex = last.at
	press(gs, "Enter")
	if ViewType != world.ViewTypeShips || gs.shownShip() != p {
		t.Fatal("opening the captain did not find the ship")
	}
	press(gs, "Enter")
	path := filepath.Join(t.TempDir(), "command.sav")
	if err := gs.saveVoyage(path); err != nil {
		t.Fatal(err)
	}
	if err := gs.openTrial(path); err != nil {
		t.Fatal(err)
	}
	press(gs, "Y")
	p = gs.shownShip()
	if a := gs.company.prizeCommand(p.ID); a == nil || a.Officer != h {
		t.Fatal("lost the command on reload")
	}
	clickWatch(t, gs, "Recall Hailey")
	if gs.company.helmsman() == nil || *gs.company.helmsman() != h || gs.prizeSpeed(p) != base || len(gs.company.PrizeCaptains) != 0 {
		t.Fatal("recall did not restore the post and pace")
	}
}

func TestPrizeCaptainChoices(t *testing.T) {
	gs, p := captainTrial(t)
	c := &gs.company
	c.Officers = append(c.Officers, gs.recruits[:2]...)
	c.Officers[1].Post = gunner
	h := c.Officers[1]
	c.Officers[0].Profile.TreatBy = 10
	press(gs, "O")
	if !strings.Contains(gs.ships.said, "wound") || len(c.PrizeCaptains) != 0 {
		t.Fatal("wounded officer took command")
	}
	c.Officers[0].Profile.TreatBy = 0
	clickWatch(t, gs, "Next (V)")
	if gs.prizeCandidate() != c.hero(1) {
		t.Fatal("wrong officer preview")
	}
	press(gs, "O")
	if gs.officerShip(h.Home) != p || c.holder(gunner) != nil || gs.canHire(h) || c.berthReason() == "" {
		t.Fatal("captain still works on the flagship or can be hired twice")
	}
	c.Officers[1].Post = gunner
	press(gs, "O")
	if c.holder(gunner).Home == h.Home || c.person(h.Home+1).Post != "" {
		t.Fatal("returning officer displaced a replacement")
	}
}

func TestPrizeCaptainExchangeAndSale(t *testing.T) {
	gs, p := captainTrial(t)
	oldID := p.ID
	press(gs, "O", "C")
	if gs.flagship.Hull != ship.Brig || p.ID == oldID || gs.company.prizeCommand(oldID) != nil || gs.company.prizeCommand(p.ID) == nil || gs.officerShip(0) != p {
		t.Fatal("prize captain did not take the old ship")
	}
	reload(t, gs)
	press(gs, "X", "2")
	if gs.armed != "" {
		t.Fatal("a change of watch must cancel a pending sale")
	}
	press(gs, "X", "X")
	if len(gs.prizes) != 0 || len(gs.company.PrizeCaptains) != 0 || gs.company.helmsman() == nil || gs.company.aboardHands() != 20 {
		t.Fatal("sale lost the captain or deckhands")
	}
	loaded, err := gs.snapshot().restore(gs.logger)
	if err != nil || len(loaded.prizes) != 0 || loaded.company.helmsman() == nil || len(loaded.company.PrizeCaptains) != 0 {
		t.Fatal("sale did not survive reload", err)
	}
}

func TestPrizeCaptainPassage(t *testing.T) {
	gs, p := brigAtQuay(t)
	dest := gs.markedPort().GetID()
	press(gs, "Y", "O", "R")
	clickWatch(t, gs, "Send to "+gs.markedPort().GetName())
	if p.Order != toPort || p.Port != dest || len(p.Route) == 0 || gs.company.prizeCommand(p.ID) == nil {
		t.Fatal("expected captain in transit to the marked port")
	}
	loaded, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	gs, p = loaded, loaded.prizes[0]
	for i := 0; i < 20000 && p.Order == toPort; i++ {
		gs.prizeTick()
	}
	if p.Order != berthed || p.Port != dest {
		t.Fatal("the captain did not reach the marked port")
	}
	gs.openShips(p)
	press(gs, "O")
	if gs.ships.said == "" || gs.company.prizeCommand(p.ID) == nil {
		t.Fatal("captain teleported from another port")
	}
	gs.player.SetPos(berthAt(t, gs, p.Port))
	press(gs, "O")
	if gs.company.prizeCommand(p.ID) != nil || gs.company.helmsman() == nil {
		t.Fatal("could not bring the captain aboard at the yard")
	}
}

func TestPrizeCaptainSaveValidation(t *testing.T) {
	gs, p := captainTrial(t)
	press(gs, "O")
	for _, spoil := range []func(*shipCompany){
		func(c *shipCompany) { c.PrizeCaptains[0].ShipID = "missing" },
		func(c *shipCompany) { c.PrizeCaptains[0].Officer.Post = "imaginary" },
		func(c *shipCompany) { c.PrizeCaptains[0].Officer.Profile.TreatBy = 50 },
		func(c *shipCompany) { c.Officers = append(c.Officers, c.PrizeCaptains[0].Officer) },
		func(c *shipCompany) {
			c.PrizeCaptains = append(c.PrizeCaptains, prizeCaptain{ShipID: p.ID, Officer: gs.recruits[0]})
		},
	} {
		s := gs.snapshot()
		spoil(s.Company)
		if _, err := s.restore(gs.logger); err == nil {
			t.Fatal("accepted invalid command")
		}
	}
	reload(t, gs)
}

func TestPrizeCaptainsOnTwoShips(t *testing.T) {
	gs, p := captainTrial(t)
	c := &gs.company
	h := gs.recruits[0]
	c.Officers = append(c.Officers, h)
	second := gs.manPrize(&prizeShip{ID: gs.shipIDs.Next(), Vessel: ship.New(ship.Sloop)}, "a trader")
	press(gs, "O", "N", "O")
	if gs.officerShip(0) != p || gs.officerShip(h.Home) != second || len(c.people()) != 2 || len(c.Officers) != 0 {
		t.Fatal("the second order changed the wrong captain")
	}
	reload(t, gs)
	press(gs, "N", "O")
	if c.helmsman() == nil || gs.officerShip(h.Home) != second || len(c.PrizeCaptains) != 1 {
		t.Fatal("the second captain returned with the first")
	}
}

func TestPrizeCaptainLeavesTradingAppointment(t *testing.T) {
	gs, p := captainTrial(t)
	h := *gs.company.helmsman()
	gs.fleet = tradeSloop{Port: gs.adjacentDockTown().GetID(), Captain: h.Home + 1}
	gs.order.captain = h.Home + 1
	press(gs, "O")
	if gs.sloopCaptain() != nil || gs.fleet.Captain != 0 || gs.order.captain != 0 || gs.officerShip(h.Home) != p {
		t.Fatal("captain assigned to two commands")
	}
	reload(t, gs)
}

func TestPrizeCaptainBalance(t *testing.T) {
	gs, p := captainTrial(t)
	press(gs, "O", "B")
	readScene(gs)
	if !gs.scene.rosterOpen() || len(gs.scene.Crew) == 0 || gs.company.prizeCommand(p.ID) == nil {
		t.Fatal("balancing should preview crew changes without recalling the officer")
	}
	before := p.Hands
	clickFleet(gs, "Apply changes")
	if p.Hands == before || gs.company.prizeCommand(p.ID) == nil || gs.mealsLeft() != 3 || gs.payDue() != 10 {
		t.Fatal("balancing should move deckhands and preserve the captain, pay and food")
	}
	press(gs, "O")
	if gs.company.helmsman() == nil {
		t.Fatal("recall after balancing did not restore the navigator")
	}
}
