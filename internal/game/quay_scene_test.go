package game

import (
	"image"
	"strings"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

// quayside opens Fleet with three officers. The last one won't take orders yet.
func quayside(t *testing.T, pasts ...string) (*GameState, func(...string)) {
	t.Helper()
	old := ViewType
	t.Cleanup(func() { ViewType = old })
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	c := &gs.company
	c.Officers = append(c.Officers[:1:1], gs.recruits[0], gs.recruits[1])
	for i := range c.Officers {
		h := c.hero(i)
		h.Post = posts[i]
		setTrust(&gs.company, h, 3-3*(i/2))
		if i < len(pasts) {
			h.Background = pasts[i]
		}
	}
	gs.hold.Gold = 60
	gs.hold.Cargo.Add(economy.GoodRum, 9)
	ViewType = world.ViewTypeMainMap
	keys := func(names ...string) {
		for _, key := range names {
			gs.handleKeyPress(key)
		}
	}
	keys("Enter", "S", "L")
	return gs, keys
}

func touch(t *testing.T, gs *GameState, label string) button {
	t.Helper()
	for _, b := range gs.buttons {
		if strings.HasPrefix(b.label, label) {
			at := b.rect.Min.Add(b.rect.Size().Div(2))
			gs.tap(at.X, at.Y)
			return b
		}
	}
	t.Fatalf("no button starts with %q", label)
	return button{}
}

func TestSloopNeedsACaptain(t *testing.T) {
	gs, keys := quayside(t)
	c := &gs.company
	touch(t, gs, "Buy")
	if gs.fleet.Port != "" || gs.sloopCaptain() != nil || gs.buyReason() != "Choose who will captain her." {
		t.Fatal("the sloop must wait for a captain")
	}
	keys("O", "D", "P", "Left", "Space")
	if gs.order.charting || gs.order.mission != tradeMission || gs.order.index != 0 || gs.order.hands != 0 {
		t.Fatal("took orders for a sloop nobody owns")
	}
	// Someone who won't serve still shows what they would bring.
	touch(t, gs, c.Officers[2].Name)
	touch(t, gs, "Buy")
	if _, sloop := gs.quayNotes(); gs.fleet.Port != "" || !strings.Contains(sloop.title, firstName(c.Officers[2].Name)) {
		t.Fatal("an officer who doesn’t trust you took the sloop")
	}
	touch(t, gs, c.Officers[1].Name)
	if b := touch(t, gs, "Buy"); !strings.Contains(b.label, firstName(c.Officers[1].Name)) {
		t.Fatalf("the price must name the captain: %s", b.label)
	}
	keys("B")
	if gs.hold.Gold != 60-sloopCost || gs.fleet.Port != gs.dockTown.GetID() || gs.fleet.Captain != c.Officers[1].Home+1 {
		t.Fatal("expected one purchase with the chosen captain")
	}

	// She changes hands for free until she sails, but never to somebody unfit.
	touch(t, gs, c.Officers[2].Name)
	if gs.fleet.Captain != c.Officers[1].Home+1 || gs.dispatchReason() == "" {
		t.Fatal("an officer who won’t serve took over")
	}
	touch(t, gs, c.Officers[0].Name)
	if gs.fleet.Captain != c.Officers[0].Home+1 || gs.hold.Gold != 60-sloopCost || len(c.Officers) != 3 {
		t.Fatal("changing captain must be free")
	}
	v, err := gs.snapshot().restore(gs.logger)
	if err != nil || v.sloopCaptain() == nil || v.sloopCaptain().Name != c.Officers[0].Name {
		t.Fatal("the save forgot the captain", err)
	}
	// A sloop from an older save has no captain and has to ask for one.
	save := gs.snapshot()
	save.Fleet.Captain = 0
	if v, err = save.restore(gs.logger); err != nil {
		t.Fatal(err)
	}
	v.openDock(v.adjacentDockTown())
	v.openFleet()
	if v.sloopCaptain() != nil || v.dispatchReason() == "" {
		t.Fatal("chose a captain for the player")
	}
	for _, bad := range []int{-1, gs.company.lastHero() + 2} {
		save.Fleet.Captain = bad
		if _, err := save.restore(gs.logger); err == nil {
			t.Fatal("accepted an unknown captain")
		}
	}
}

func TestSloopTrades(t *testing.T) {
	for past := range favors {
		if _, ok := sloopTrades[past]; !ok && past != "Deckhand" {
			t.Errorf("%s brings nothing to the sloop", past)
		}
	}
	plain := &officer{Background: "Deckhand"}
	smuggler, sailmaker := &officer{Background: "Former smuggler"}, &officer{Background: "Sailmaker"}
	diver, guide := &officer{Background: "Pearl diver"}, &officer{Background: "Harbour guide"}
	for _, v := range []struct {
		name      string
		got, want int
	}{
		{"raid", raidStrength(1, plain), 12}, {"smuggler", raidStrength(1, smuggler), 13},
		{"hold", plain.sloopSpace(), 5}, {"sailmaker", sailmaker.sloopSpace(), 7},
		{"sight", plain.lookout(), 12}, {"diver", diver.lookout(), 16},
		{"fee", legCost(0, plain), 3}, {"guide", legCost(0, guide), 2}, {"one hand", legCost(1, guide), 1}, {"two hands", legCost(2, guide), 1},
	} {
		if v.got != v.want {
			t.Errorf("%s: %d, want %d", v.name, v.got, v.want)
		}
	}

	// A sailmaker’s seven goods survive the trip, a reload and the sale.
	gs, keys := quayside(t, "Sailmaker", "Packet runner")
	keys("N", "B", "O", "Left")
	if keys("D"); gs.fleet.Units != 7 || gs.hold.Cargo.Total() != 2 {
		t.Fatal("the sailmaker left goods behind", gs.fleet.Units)
	}
	if _, err := gs.snapshot().restore(gs.logger); err != nil {
		t.Fatal(err)
	}
	sail := func(past string) int {
		v, err := gs.snapshot().restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		v.company.Away.Background = past
		n := 0
		for ; len(v.fleet.Route) > 0 && n < 5000; n++ {
			v.fleetTick()
		}
		return n
	}
	if slow, fast := sail("Sailmaker"), sail("Packet runner"); fast*105 > slow*100 {
		t.Fatalf("a packet runner took %d ticks, a sailmaker %d", fast, slow)
	}
}

// The command and Back keep their places through a sloop's whole life, and
// every word on the page has room.
func TestQuayHoldsStill(t *testing.T) {
	gs, keys := quayside(t, "Harbour guide", "Former smuggler")
	check := func(state string) {
		t.Helper()
		gs.refreshActionBar()
		faces := len(gs.quayFaces())
		found := 0
		for i, b := range gs.buttons {
			if b.rect == quayDo || b.rect == quayBack {
				found++
			}
			if i >= faces && gfx.TextWidthFace(b.label, gfx.FaceMedium())+18 > b.rect.Dx() {
				t.Errorf("%s: %q is wider than its button", state, b.label)
			}
			for _, other := range gs.buttons[i+1:] {
				if b.rect.Overlaps(other.rect) {
					t.Errorf("%s: %q covers %q", state, b.label, other.label)
				}
			}
		}
		if found != 2 {
			t.Errorf("%s: the command or Back moved", state)
		}
		command, note := gs.quayCommand()
		if command.disabled && (command.disabledReason == "" || note != command.disabledReason) {
			t.Errorf("%s: %q doesn’t say why it is off", state, command.label)
		}
		if n := len(wrapTextPixels(note, quayDo.Min.X-56, gfx.FaceTitle())); n > 2 {
			t.Errorf("%s: %d lines beside the command: %s", state, n, note)
		}
		if gs.order.charting {
			for _, r := range gs.quayRows() {
				if n := len(wrapTextPixels(r.subtext, quayOrders.Dx()-252, gfx.FaceBody())); n > 2 {
					t.Errorf("%s: %d lines: %s", state, n, r.subtext)
				}
				for _, s := range []struct {
					text string
					w    int
				}{{r.text, gfx.TextWidthFace(r.text, gfx.FaceTitle())}, {r.detail, gfx.TextWidthFace(r.detail, gfx.FaceHeading())}} {
					if s.w > quayOrders.Dx()-62 {
						t.Errorf("%s: %q runs off the board", state, s.text)
					}
				}
			}
			gain, loss := gs.captainLines()
			for _, s := range []string{gain.text, loss.text} {
				if gfx.TextWidthFace(s, gfx.FaceHeading()) > quayOrders.Dx() {
					t.Errorf("%s: %q runs off the board", state, s)
				}
			}
			if gfx.TextWidthFace(gs.sloopJob().about, gfx.FaceTitle()) > quayOrders.Dx() {
				t.Errorf("%s: %q runs off the board", state, gs.sloopJob().about)
			}
			return
		}
		own, sloop := gs.quayNotes()
		for _, n := range []quayNote{own, sloop} {
			if bottom := quayOwnNote.Min.Y + noteHeight(n, quayOwnNote.Dx()); bottom > 330 {
				t.Errorf("%s: %q hangs down to %d", state, n.title, bottom)
			}
		}
	}
	check("nobody chosen")
	for range gs.company.Officers {
		keys("N")
		check("comparing " + gs.sloopCaptain().Name)
	}
	keys("N", "B")
	check("bought")
	for _, job := range sloopJobs {
		keys(job.key)
		for range 3 {
			keys("Space", "N")
			check(job.label)
		}
	}
	keys("N", "1")
	plan := gs.snapshot()
	for _, job := range []string{"1", "X", "P", "F", "E"} {
		v, err := plan.restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		*gs = *v
		gs.enterDock(gs.adjacentDockTown())
		keys("S", "L", job, "Left", "D")
		if gs.fleet.Destination == "" {
			t.Fatal("she stayed in port: " + gs.dispatchReason())
		}
		check("sent " + job)
		if !gs.fleet.following() {
			keys("C")
			check("called back " + job)
		}
	}
	gs.fleet.MissedPay = sloopPatience(gs.company.regardFor(&gs.company.Away, gs.fleet.OrderedBy))
	check("claimed")
}

// Send and Call her here share a place. One double click must not do both.
func TestDoubleClickSendsOnce(t *testing.T) {
	gs, keys := quayside(t)
	keys("N", "B", "O")
	gold := gs.hold.Gold
	at := quayDo.Min.Add(quayDo.Size().Div(2))
	gs.tap(at.X, at.Y)
	gs.tap(at.X, at.Y)
	if gs.fleet.Destination == "" || gs.fleet.ReturnPort != "" || gs.hold.Gold != gold-passageCost {
		t.Fatal("a double click sent her and called her back")
	}
	gs.order.age += quayGuard
	gs.tap(at.X, at.Y)
	if gs.fleet.ReturnPort == "" {
		t.Fatal("the button stopped working")
	}
}

// Touching a port on the chart sends her there.
func TestTripChart(t *testing.T) {
	gs, keys := quayside(t)
	keys("N", "B", "O")
	want := len(gs.order.ports) - 1
	at := gs.chartPoint(quayTrip, gs.order.ports[want].Port.GetPos())
	gs.tap(at.X, at.Y)
	if gs.order.index != want {
		t.Fatalf("chose port %d, want %d", gs.order.index, want)
	}
	if route := gs.tripRoute(); len(route) == 0 || gs.towns.AdjacentTown(route[len(route)-1], gs.world) != gs.order.ports[want].Port {
		t.Fatal("the line on the chart goes somewhere else")
	}
	keys("F")
	if len(gs.quayTargets()) != 0 {
		t.Fatal("a sloop that follows you has no port to choose")
	}
	keys("Escape")
	if gs.order.charting || gs.dockPage != dockPageFleet {
		t.Fatal("Back from the chart should lead to the quay")
	}
	keys("Escape")
	if gs.dockPage != dockPageMenu {
		t.Fatal("Back from the quay should lead to the port")
	}
}

// Every painted face needs its cut-out, or somebody would vanish on the quay.
func TestPortraitMasks(t *testing.T) {
	names := captainSheets[:]
	for _, p := range portraits {
		names = append(names[:len(names):len(names)], p.file)
	}
	for _, name := range names {
		mask, _, err := image.Decode(strings.NewReader(string(menuFile(maskName(name)))))
		if err != nil {
			t.Fatal(name, err)
		}
		painting := menuImage(name).Bounds()
		if mask.Bounds() != painting {
			t.Fatalf("%s: mask is %v, painting is %v", name, mask.Bounds(), painting)
		}
		cell := painting.Dx() / 5
		for i := range 25 {
			solid := 0
			for y := range cell {
				for x := range cell {
					if a, _, _, _ := mask.At(i%5*cell+x, i/5*cell+y).RGBA(); a > 0x8000 {
						solid++
					}
				}
			}
			if share := 100 * solid / (cell * cell); share < 25 || share > 97 {
				t.Errorf("%s face %d fills %d%% of its cell. Run scripts/cut-portraits again.", name, i, share)
			}
		}
	}
}

// The sloop page knows only what ships have told this harbour.
func TestSloopQuoteUsesReportedPrices(t *testing.T) {
	gs, keys := quayside(t)
	keys("N", "B", "O", "1")
	gs.order.good = economy.GoodRum
	dest := gs.order.ports[gs.order.index].Port
	board := gs.news[gs.dockTown.GetID()]
	says := func(want string) {
		t.Helper()
		row := gs.sloopTaskRow()
		if n := len(wrapTextPixels(row.subtext, quayOrders.Dx()-252, gfx.FaceBody())); n > 2 || !strings.Contains(row.subtext, want) {
			t.Fatalf("%d lines: %q, want %q", n, row.subtext, want)
		}
	}
	report := npc.Report{Port: dest.GetID(), Tick: gs.clock.CurrentTick()}
	board[dest.GetID()] = report
	here, net, _ := gs.sloopQuote(dest)
	dest.Market().SetStock(economy.GoodRum, 500, gs.economyCfg) // No ship has told anyone yet.
	if h, n, _ := gs.sloopQuote(dest); h != here || n != net {
		t.Fatalf("quote moved with the live market: %d %d, want %d %d", h, n, here, net)
	}
	says("At prices seen today, the sloop earns")
	report.Tick -= npc.StaleNews - 1
	board[dest.GetID()] = report
	says("At prices seen 5 months ago")
	report.Tick--
	board[dest.GetID()] = report
	says("no recent prices from " + dest.GetName())
	delete(board, dest.GetID())
	says("no recent prices from " + dest.GetName())
}
