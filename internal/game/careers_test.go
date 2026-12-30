package game

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/storage"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

// saveVoyage and loadVoyage use one named file, for tests of what is saved.
func (gs *GameState) saveVoyage(path string) error {
	voyage, err := json.Marshal(gs.snapshot())
	if err != nil {
		return err
	}
	data, err := encodeCareer(gs.header(currentSave), voyage)
	if err != nil {
		return err
	}
	return storage.Write(path, data)
}

func (gs *GameState) loadVoyage(path string) error {
	data, err := storage.Read(path)
	if err != nil {
		return err
	}
	next, err := gs.readVoyage(data)
	if err != nil {
		return err
	}
	gs.replaceVoyage(next)
	return nil
}

// atTitle starts the game as main does, on the saves in dir.
func atTitle(t *testing.T, dir string, seed uint64) *GameState {
	t.Helper()
	gs := newVoyage(zap.NewNop().Sugar(), seed)
	gs.settings.Begun = true // The first quay has tests of its own.
	gs.saves.dir = dir
	gs.refreshCareers()
	ViewType = world.ViewTypeTitle
	return gs
}

func press(gs *GameState, keys ...string) {
	for _, k := range keys {
		gs.handleKeyPress(k)
		gs.autosave()
	}
}

func sailDays(gs *GameState, ticks int) {
	for range ticks {
		sailTick(gs)
		gs.autosave()
	}
}

func files(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	names, err := storage.List(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		out[name] = string(data)
	}
	return out
}

func keepView(t *testing.T) {
	old := ViewType
	t.Cleanup(func() { ViewType = old })
}

// Losing power at any save point brings back exactly that moment.
func TestEverySavePointReloadsTheSameState(t *testing.T) {
	keepView(t)
	dir := t.TempDir()
	gs := atTitle(t, dir, 42)
	last := map[string]string{}
	check := func(where string, saved bool) {
		t.Helper()
		now := files(t, dir)
		if changed := !reflect.DeepEqual(now, last); changed != saved {
			t.Fatalf("%s: saved = %v, want %v", where, changed, saved)
		}
		last = now
		if !saved {
			return
		}
		view := ViewType
		again := atTitle(t, dir, 1)
		press(again, "Enter")
		if ViewType != world.ViewTypeMainMap || !again.paused || !reflect.DeepEqual(again.snapshot(), gs.snapshot()) {
			t.Fatalf("%s: a different voyage came back", where)
		}
		if !reflect.DeepEqual(files(t, dir), now) {
			t.Fatalf("%s: only opening a career changed its files", where)
		}
		ViewType = view
	}
	press(gs, "Space")
	check("taking the helm", true)
	press(gs, "Enter")
	press(gs, "M", "B")
	check("buying cargo in port", true)
	press(gs, "Escape", "Escape")
	check("leaving port", true)
	if e := listCareers(dir)[0]; e.harbour != "1 March 1690" || e.Captain != gs.company.Captain {
		t.Fatalf("title shows %+v", e)
	}
	sailDays(gs, economy.TicksPerMonth-1)
	last = files(t, dir)
	sailDays(gs, 1)
	check("a new month at sea", true)
	sailDays(gs, 3)
	if err := gs.saveAway(); err != nil {
		t.Fatal(err)
	}
	check("looking away", true)
	sailDays(gs, 3)
	press(gs, "ctrl+q", "Y")
	if !gs.quitting {
		t.Fatal("did not quit")
	}
	check("quitting", true)
}

func TestBattleRestartsFromItsStart(t *testing.T) {
	keepView(t)
	dir := t.TempDir()
	gs := atTitle(t, dir, 42)
	gs.beginBattleVoyage()
	gs.paused = false
	gs.autosave()
	start, saved := gs.snapshot(), files(t, dir)
	if !gs.fighting() || len(saved) == 0 {
		t.Fatal("the battle's first moment was not saved")
	}
	press(gs, "Space")
	for range 300 {
		gs.advanceTravel(60)
		gs.autosave()
	}
	if gs.duel.now.Step < 20 {
		t.Fatal("the fight did not run")
	}
	press(gs, "ctrl+q")
	if text := gs.quitConfirmScreen().rows[0].subtext; !strings.Contains(text, "start of this battle") {
		t.Fatalf("quitting says %q", text)
	}
	press(gs, "Y")
	if !reflect.DeepEqual(files(t, dir), saved) {
		t.Fatal("saved in the middle of a battle")
	}
	again := atTitle(t, dir, 1)
	press(again, "Enter")
	if !reflect.DeepEqual(again.snapshot(), start) {
		t.Fatal("the battle did not restart from its start")
	}
	if ViewType != world.ViewTypeBattle || again.duel.now.Step != 0 || !reflect.DeepEqual(again.battleSetup(again.quarry()), gs.battleSetup(gs.quarry())) {
		t.Fatal("the same fight did not come back")
	}
	gs.quitting = false
	ViewType = world.ViewTypeMainMap
	endBattle(gs, nil)
	gs.autosave()
	if reflect.DeepEqual(files(t, dir), saved) {
		t.Fatal("the end of the battle was not saved")
	}
}

// career sails far enough to have all three files, each on another day.
func career(t *testing.T, dir string) *GameState {
	t.Helper()
	gs := atTitle(t, dir, 42)
	press(gs, "Space", "Enter", "Escape")
	for range 2 {
		sailDays(gs, economy.TicksPerMonth)
	}
	if len(files(t, dir)) != 3 {
		t.Fatalf("files: %v", len(files(t, dir)))
	}
	return gs
}

func TestDamagedFilesFallBackAndStay(t *testing.T) {
	keepView(t)
	damage := map[string]func([]byte) []byte{
		"empty":     func([]byte) []byte { return nil },
		"cut short": func(b []byte) []byte { return b[:len(b)/2] },
		"one bit":   func(b []byte) []byte { b[len(b)-9] ^= 1; return b },
		"zeros":     func(b []byte) []byte { return make([]byte, len(b)) },
	}
	for name, hurt := range damage {
		dir := t.TempDir()
		id := career(t, dir).saves.id
		for i, kind := range saveKinds {
			path := filepath.Join(dir, careerFile(common.WideSea.Chart, id, kind))
			data, _ := os.ReadFile(path)
			if err := os.WriteFile(path, hurt(data), 0600); err != nil {
				t.Fatal(err)
			}
			before := files(t, dir)
			gs := atTitle(t, dir, 1)
			if i == len(saveKinds)-1 {
				if gs.latest() != nil || gs.load(id, saveKinds...) {
					t.Fatalf("%s: loaded a career with nothing left", name)
				}
				continue
			}
			press(gs, "Enter")
			want := []int{2, 1}[i]
			if (1+gs.month()) != want || !strings.Contains(gs.activeNotice(), "earlier one") {
				t.Fatalf("%s %s: day %d, said %q", name, kind, (1 + gs.month()), gs.activeNotice())
			}
			// Sailing on must not touch the evidence.
			press(gs, "Space")
			sailDays(gs, economy.TicksPerMonth)
			after := files(t, dir)
			for file, data := range before {
				if after[file] != data {
					t.Fatalf("%s %s: sailing on replaced %s", name, kind, file)
				}
			}
			// Take the recovered career away again to damage the next file.
			for file := range after {
				if _, old := before[file]; !old {
					os.Remove(filepath.Join(dir, file))
				}
			}
		}
	}
}

func TestTwoWindowsKeepBothCareers(t *testing.T) {
	keepView(t)
	dir := t.TempDir()
	career(t, dir)
	a, b := atTitle(t, dir, 1), atTitle(t, dir, 2)
	press(a, "Enter")
	ViewType = world.ViewTypeTitle
	press(b, "Enter")
	press(a, "Space")
	sailDays(a, 2*economy.TicksPerMonth)
	b.paused = false
	sailDays(b, economy.TicksPerMonth)
	if !strings.Contains(b.activeNotice(), "Another window") {
		t.Errorf("said %q", b.activeNotice())
	}
	sailDays(a, 1)
	_ = a.saveAway()
	ahead := a.snapshot()
	list := listCareers(dir)
	if len(list) != 2 || a.saves.id == b.saves.id {
		t.Fatalf("%d careers", len(list))
	}
	for _, c := range []struct {
		id   string
		want voyageSave
	}{{a.saves.id, ahead}, {b.saves.id, b.snapshot()}} {
		gs := atTitle(t, dir, 3)
		if !gs.load(c.id, saveKinds...) || !reflect.DeepEqual(gs.snapshot(), c.want) {
			t.Fatal("a window lost its voyage")
		}
	}
}

func TestNewCaptainKeepsTheOldOne(t *testing.T) {
	keepView(t)
	dir := t.TempDir()
	first := career(t, dir)
	before := files(t, dir)
	gs := atTitle(t, dir, 7)
	press(gs, "Space", "Enter", "Escape")
	after := files(t, dir)
	for name, data := range before {
		if after[name] != data {
			t.Fatalf("a new voyage changed %s", name)
		}
	}
	gs = atTitle(t, dir, 1)
	if len(gs.careers) != 2 || !gs.load(first.saves.id, saveKinds...) || (1+gs.month()) != 3 {
		t.Fatal("the first captain is gone")
	}
}

func TestLastHarbourAndDelete(t *testing.T) {
	keepView(t)
	dir := t.TempDir()
	gs := career(t, dir)
	press(gs, "V", "R")
	if (1 + gs.month()) != 3 {
		t.Fatal("went back without asking")
	}
	press(gs, "R")
	if (1+gs.month()) != 1 || gs.adjacentDockTown() == nil {
		t.Fatalf("back on day %d", (1 + gs.month()))
	}
	id := gs.saves.id
	press(gs, "Space")
	sailDays(gs, 1)
	_ = gs.saveAway()
	if gs.saves.id != id || len(listCareers(dir)) != 1 {
		t.Fatal("going back split the career")
	}
	gs = atTitle(t, dir, 1)
	press(gs, "R", "X")
	if len(files(t, dir)) != 3 {
		t.Fatal("deleted without asking")
	}
	press(gs, "X")
	if len(files(t, dir)) != 0 || ViewType != world.ViewTypeCareers {
		t.Fatal("not deleted")
	}
}

func TestFailedSaveKeepsTheOldFileAndSaysSo(t *testing.T) {
	keepView(t)
	if os.Geteuid() == 0 {
		t.Skip("root can write anywhere")
	}
	dir := t.TempDir()
	gs := career(t, dir)
	before := files(t, dir)
	if err := os.Chmod(dir, 0500); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0700)
	sailDays(gs, economy.TicksPerMonth)
	if !gs.saves.failed || !reflect.DeepEqual(files(t, dir), before) {
		t.Fatal("a failed save went unnoticed or changed a file")
	}
	press(gs, "ctrl+q", "Y")
	if gs.quitting {
		t.Fatal("quit without saying the voyage isn't saved")
	}
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	press(gs, "Escape")
	if gs.saves.failed || listCareers(dir)[0].Date != "1 June 1690" {
		t.Fatal("did not recover")
	}
}

// A lost ship must not replace the last good save.
func TestLossKeepsTheLastSave(t *testing.T) {
	keepView(t)
	dir := t.TempDir()
	gs := career(t, dir)
	before := files(t, dir)
	gs.flagship.H = 0
	gs.checkLoss()
	gs.autosave()
	press(gs, "G", "Escape", "ctrl+q", "Escape")
	_ = gs.saveAway()
	if !reflect.DeepEqual(files(t, dir), before) {
		t.Fatal("saved a lost ship")
	}
	press(gs, "R")
	if ViewType != world.ViewTypeMainMap || (1+gs.month()) != 3 {
		t.Fatal("the last save did not open")
	}
}

func TestOlderAndNewerFilesStayUntouched(t *testing.T) {
	keepView(t)
	dir := t.TempDir()
	old, err := os.ReadFile("testdata/voyage-88b2ee7.sav")
	if err != nil {
		t.Fatal(err)
	}
	h := saveHeader{Format: 9, Chart: 8, Build: "2.0", Captain: "Mara Bell", Date: "July 1697", Ship: "brig", Saved: 1 << 40}
	future, _ := encodeCareer(h, []byte(`{"whatever":1}`))
	name := "career-f9-c8-00ff-current.sav"
	for n, data := range map[string][]byte{legacySave: old, name: future} {
		if err := os.WriteFile(filepath.Join(dir, n), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	gs := atTitle(t, dir, 1)
	if len(gs.careers) != 2 || gs.latest() != nil {
		t.Fatal("wrong chart offered for Continue")
	}
	for _, e := range gs.careers {
		if e.id == legacySave {
			if !strings.Contains(e.detail(), "Classic") {
				t.Fatal(e.detail())
			}
		} else if e.Captain != "Mara Bell" || !strings.Contains(e.detail(), "Sails in version 2.0") {
			t.Fatal(e.detail())
		}
	}
	press(gs, "R", "Enter", "Down", "Enter")
	if ViewType != world.ViewTypeCareers {
		t.Fatal("opened an incompatible career")
	}
	press(gs, "Escape", "Space")
	sailDays(gs, economy.TicksPerMonth)
	after := files(t, dir)
	if after[legacySave] != string(old) || after[name] != string(future) || len(after) < 3 {
		t.Fatal("sailing on changed another version's file")
	}
	if gs = atTitle(t, dir, 1); gs.careers[0].id == legacySave {
		t.Fatal("Continue went back to the old file")
	}
}

// Balance changes reach careers under way, and never end them.
func TestCareerFollowsTheBuildsRules(t *testing.T) {
	keepView(t)
	dir := t.TempDir()
	gs := atTitle(t, dir, 42)
	press(gs, "Space", "Enter", "M", "B", "B", "B", "Escape", "Escape", "Enter", "J", "Escape")
	aboard := gs.hold.Cargo.Total()
	if aboard != 3 || !gs.job.accepted {
		t.Fatal("needs cargo and a letter")
	}
	reward := gs.job.reward
	t.Chdir(t.TempDir())
	for name, text := range map[string]string{
		"economy.cfg": "cargo_capacity=2\nstarting_gold=90\nrum_price=11\ncloth_price=13\npowder_price=2\nsail_upgrade_hull_bonus=0.3\nrum_stock_max=12\n",
		"sailing.cfg": "hull_speed=0.7\nwind_drift_ticks=60\n",
	} {
		if err := os.WriteFile(name, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	again := atTitle(t, dir, 1)
	press(again, "Enter")
	if ViewType != world.ViewTypeMainMap {
		t.Fatalf("rejected: %s", again.activeNotice())
	}
	if again.economyCfg.StartingGold != 90 || again.sailingCfg.HullSpeed != 0.7 {
		t.Fatal("test did not change the rules")
	}
	if again.purse != 50 || again.hold.Cargo.Total() != aboard || again.job.reward != reward || again.hold.Cargo.FreeSpace() > 0 {
		t.Fatalf("lost what the captain owned: purse %d, cargo %d, letter %d", again.purse, again.hold.Cargo.Total(), again.job.reward)
	}
	press(again, "Space")
	sailDays(again, 30)
	_ = again.saveAway()
	if last := atTitle(t, dir, 1); !last.load(again.saves.id, saveKinds...) {
		t.Fatal("did not load twice")
	}
}

func TestImportCareer(t *testing.T) {
	keepView(t)
	dir := t.TempDir()
	src := career(t, dir)
	data, _ := os.ReadFile(filepath.Join(dir, careerFile(common.WideSea.Chart, src.saves.id, currentSave)))
	old, _ := os.ReadFile("testdata/voyage-88b2ee7.sav")
	there := t.TempDir()
	gs := atTitle(t, there, 1)
	drop := func(data []byte) string {
		gs.importFiles(fstest.MapFS{"mine.sav": {Data: data}})
		return gs.activeNotice()
	}
	if said := drop(old); !strings.Contains(said, "Classic") || len(gs.careers) != 0 {
		t.Fatal(said)
	}
	if said := drop(data); !strings.Contains(said, "added") || len(gs.careers) != 1 {
		t.Fatal(said)
	}
	if said := drop(data); !strings.Contains(said, "already") || len(gs.careers) != 1 {
		t.Fatalf("second import said %q", said)
	}
	for _, junk := range [][]byte{nil, []byte("hello"), bytes.Repeat([]byte{7}, 500), data[:300]} {
		if said := drop(junk); !strings.Contains(said, "isn't a career") || len(gs.careers) != 1 {
			t.Fatalf("junk said %q", said)
		}
	}
	for _, e := range gs.careers {
		if !gs.load(e.id, saveKinds...) {
			t.Fatal(fmt.Sprint("imported career does not open: ", e.saveHeader))
		}
	}
}

// A window left open on an old day must not become the career Continue opens.
func TestIdleWindowSavesNothing(t *testing.T) {
	keepView(t)
	dir := t.TempDir()
	career(t, dir)
	idle, a := atTitle(t, dir, 2), atTitle(t, dir, 1)
	press(idle, "Enter")
	ViewType = world.ViewTypeTitle
	press(a, "Enter", "Space")
	sailDays(a, 2*economy.TicksPerMonth)
	_ = a.saveAway()
	before := files(t, dir)
	if err := idle.saveAway(); err != nil || !reflect.DeepEqual(files(t, dir), before) {
		t.Fatal("an idle window saved its old day")
	}
}

func TestLastHarbourAsksAfterALoss(t *testing.T) {
	keepView(t)
	gs := career(t, t.TempDir())
	gs.flagship.H = 0
	gs.checkLoss()
	press(gs, "H")
	if (1+gs.month()) != 3 || !strings.Contains(gs.activeNotice(), "again to confirm") {
		t.Fatalf("day %d, said %q", (1 + gs.month()), gs.activeNotice())
	}
	press(gs, "H")
	if (1+gs.month()) != 1 || ViewType != world.ViewTypeMainMap {
		t.Fatal("did not go back")
	}
}

func TestUnreadableCurrentStillSaves(t *testing.T) {
	keepView(t)
	dir := t.TempDir()
	path := filepath.Join(dir, careerFile(common.WideSea.Chart, career(t, dir).saves.id, currentSave))
	// A folder in its place can't be read by anyone, root included.
	if err := os.Rename(path, path+".away"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	gs := atTitle(t, dir, 1)
	press(gs, "R", "Enter", "Space")
	sailDays(gs, economy.TicksPerMonth)
	if gs.saves.failed || atTitle(t, dir, 1).latest().Date != "1 May 1690" {
		t.Fatal("a career recovered from an earlier file can't save")
	}
}

// Correcting a clock that ran ahead must not bring back old days.
func TestClockGoingBack(t *testing.T) {
	keepView(t)
	dir := t.TempDir()
	id := career(t, dir).saves.id
	for _, kind := range saveKinds {
		path := filepath.Join(dir, careerFile(common.WideSea.Chart, id, kind))
		data, _ := os.ReadFile(path)
		h, _ := readHeader(data)
		s, err := decodeCareer(data)
		if err != nil {
			t.Fatal(err)
		}
		h.Saved, h.Order = h.Saved+3600, h.Order+3600
		if kind != currentSave {
			h.Order += 60
		}
		voyage, _ := json.Marshal(s)
		data, _ = encodeCareer(h, voyage)
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if e := atTitle(t, dir, 1).latest(); e.Date != "1 May 1690" || e.Kind != currentSave {
		t.Fatalf("shows %+v", e.saveHeader)
	}
	gs := atTitle(t, dir, 7)
	press(gs, "Space")
	if e := atTitle(t, dir, 1).latest(); e.id != gs.saves.id {
		t.Fatal("Continue opens the career played before")
	}
}

func TestLeavingTheCreatorKeepsContinue(t *testing.T) {
	keepView(t)
	gs := career(t, t.TempDir())
	gs.flagship.H = 0
	gs.checkLoss()
	press(gs, "C", "N", "Escape")
	if ViewType != world.ViewTypeTitle || gs.latest() == nil {
		t.Fatal("the title hides the careers on disk")
	}
}

// The harbour file must hold the departure, even if writing it takes a while.
func TestHarbourSaveRetries(t *testing.T) {
	keepView(t)
	dir := t.TempDir()
	gs := career(t, dir)
	path := filepath.Join(dir, careerFile(common.WideSea.Chart, gs.saves.id, harbourSave))
	if err := os.Rename(path, path+".away"); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(path, "x"), 0700); err != nil {
		t.Fatal(err)
	}
	gs.saves.left = true
	gs.record(logEntry{Event: "Left port"})
	gs.autosave()
	if !gs.saves.failed {
		t.Fatal("a failed harbour save went unnoticed")
	}
	if err := os.RemoveAll(path); err != nil {
		t.Fatal(err)
	}
	sailDays(gs, economy.TicksPerMonth)
	data, _ := os.ReadFile(path)
	again, err := gs.readVoyage(data)
	if gs.saves.failed || err != nil || (1+again.month()) != 3 {
		t.Fatalf("the departure was not kept: %v", err)
	}
}

func TestVoyageWithNowhereToSaveSaysSo(t *testing.T) {
	keepView(t)
	gs := atTitle(t, "", 42)
	press(gs, "Space")
	keyQuit(gs)
	gs.confirmQuit()
	if !gs.saves.failed || gs.quitting {
		t.Fatal("left without a warning")
	}
	if gs.confirmQuit(); !gs.quitting {
		t.Fatal("can't leave")
	}
}

func TestCareerFromAnOlderFormatIsOneCareer(t *testing.T) {
	keepView(t)
	dir := t.TempDir()
	id := career(t, dir).saves.id
	for _, kind := range saveKinds {
		name := careerFile(common.WideSea.Chart, id, kind)
		if err := os.Rename(filepath.Join(dir, name), filepath.Join(dir, strings.Replace(name, fmt.Sprintf("-f%d-", saveFormat), "-f1-", 1))); err != nil {
			t.Fatal(err)
		}
	}
	old := files(t, dir)
	gs := atTitle(t, dir, 1)
	press(gs, "Enter", "Space")
	sailDays(gs, economy.TicksPerMonth)
	after := files(t, dir)
	for name, data := range old {
		if after[name] != data {
			t.Fatalf("changed %s", name)
		}
	}
	if list := listCareers(dir); len(list) != 1 || list[0].Date != "1 June 1690" || list[0].harbour != "1 March 1690" {
		t.Fatalf("listed %+v", list)
	}
}

func TestImportingSeveralFilesCountsFailures(t *testing.T) {
	keepView(t)
	dir := t.TempDir()
	data, _ := os.ReadFile(filepath.Join(dir, careerFile(common.WideSea.Chart, career(t, dir).saves.id, currentSave)))
	gs := atTitle(t, t.TempDir(), 1)
	gs.importFiles(fstest.MapFS{"a.sav": {Data: data[:len(data)-5]}, "b.sav": {Data: data}})
	if said := gs.activeNotice(); said != "Careers added: 1. Files not added: 1." {
		t.Fatalf("said %q", said)
	}
}

// Deadlines in a save count the clock that set them, so another length of day
// can't be converted.
func TestCustomClockIsRefusedByName(t *testing.T) {
	keepView(t)
	dir := t.TempDir()
	old, err := os.ReadFile("testdata/voyage-08a4d1d.sav")
	if err != nil {
		t.Fatal(err)
	}
	body := bytes.Replace(old[sha256.Size:], []byte(`"TicksPerDay":240`), []byte(`"TicksPerDay":480`), 1)
	if bytes.Equal(body, old[sha256.Size:]) {
		t.Fatal("the save has no clock to change")
	}
	sum := sha256.Sum256(body)
	if err := os.WriteFile(filepath.Join(dir, legacySave), append(sum[:], body...), 0600); err != nil {
		t.Fatal(err)
	}
	before := files(t, dir)
	gs := atTitle(t, dir, 1)
	if gs.latest() != nil || len(gs.careers) != 1 || gs.careers[0].Captain == "" || !strings.Contains(gs.careers[0].detail(), "can't open it") {
		t.Fatalf("listed %+v", gs.careers)
	}
	if gs.load(legacySave, currentSave) || !strings.Contains(gs.activeNotice(), "Your file is safe") || !reflect.DeepEqual(files(t, dir), before) {
		t.Fatalf("said %q", gs.activeNotice())
	}
	if h, ok := readHeader(old); !ok || h.Chart != 2 {
		t.Fatal("ordinary Classic clock was not recognized")
	}
}

func TestTrimmedCareerKeepsFormatFourCheckpoint(t *testing.T) {
	keepView(t)
	dir := t.TempDir()
	gs := atTitle(t, dir, 42)
	id := newCareerID()
	oldPath := filepath.Join(dir, fmt.Sprintf("career-f4-c%d-%s-current.sav", common.WideSea.Chart, id))
	legacy := gs.snapshot()
	legacy.Progress = nil
	legacy.History = []logEntry{{Event: paidLetter}}
	for range maxLogEntries {
		legacy.History = append(legacy.History, logEntry{Event: "Later"})
	}
	raw, err := json.Marshal(legacy)
	if err != nil {
		t.Fatal(err)
	}
	h := gs.header(currentSave)
	h.Format, h.Build = 4, "0.3"
	old, err := encodeCareer(h, raw)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(oldPath, old, 0600); err != nil {
		t.Fatal(err)
	}
	if err := gs.openCareer(id, currentSave); err != nil {
		t.Fatal(err)
	}
	gs.record(logEntry{Event: "After upgrade"})
	if err := gs.writeCareer(); err != nil {
		t.Fatal(err)
	}
	current := filepath.Join(dir, findSave(dir, id, currentSave))
	data, err := os.ReadFile(current)
	if err != nil {
		t.Fatal(err)
	}
	header, ok := readHeader(data)
	if !ok || header.Format <= 4 || header.Build == h.Build || current == oldPath {
		t.Fatal("previous build can mistake the trimmed log for a complete career")
	}
	if retained, err := os.ReadFile(oldPath); err != nil || !bytes.Equal(old, retained) {
		t.Fatal("upgrade replaced original career")
	}
	// A previous build can still write its own file after the upgrade.
	h.Order = header.Order + 1
	rewritten, err := encodeCareer(h, raw)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(oldPath, rewritten, 0600); err != nil {
		t.Fatal(err)
	}
	next := atTitle(t, dir, 42)
	if err := next.openCareer(id, currentSave); err != nil {
		t.Fatal(err)
	}
	if next.company.Deliveries != 1 || len(next.history) != maxLogEntries || next.history[len(next.history)-1].Event != "After upgrade" {
		t.Fatal("lost delivery service across rollback")
	}
	missing, err := encodeCareer(header, raw)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decodeCareer(missing); err != errInvalidVoyage {
		t.Fatal("accepted a new-format file without career totals")
	}
}

func TestPirateCrossingKeepsFormatSixCheckpoint(t *testing.T) {
	keepView(t)
	dir := t.TempDir()
	old, err := os.ReadFile("../../docs/plan/evidence/wp-1-crane.sav")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "career-f6-c3-abcd-current.sav")
	if err := os.WriteFile(path, old, 0600); err != nil {
		t.Fatal(err)
	}
	gs := atTitle(t, dir, 2)
	press(gs, "Enter")
	if gs.saves.id != "abcd" || gs.pirate == nil {
		t.Fatal("could not resume format 6")
	}
	if err := gs.writeCareer(); err != nil {
		t.Fatal(err)
	}
	current, err := os.ReadFile(filepath.Join(dir, careerFile(common.SmallSea.Chart, "abcd", currentSave)))
	if err != nil {
		t.Fatal(err)
	}
	if h, ok := readHeader(current); !ok || h.Format <= 6 {
		t.Fatal("new voyage is still visible to the format 6 reader")
	}
	if kept, err := os.ReadFile(path); err != nil || !bytes.Equal(old, kept) || len(listCareers(dir)) != 1 {
		t.Fatal("lost or duplicated the old career")
	}
}

func TestRepeatStagedCrossing(t *testing.T) {
	keepView(t)
	dir := t.TempDir()
	data, err := os.ReadFile("../../docs/plan/evidence/wp-2-crossing.sav")
	if err != nil {
		t.Fatal(err)
	}
	gs := atTitle(t, dir, 2)
	gs.importFiles(fstest.MapFS{"crossing.sav": {Data: data}})
	gs = atTitle(t, dir, 2)
	press(gs, "R", "X", "X")
	if len(listCareers(dir)) != 0 {
		t.Fatal("staged career still present")
	}
	gs.importFiles(fstest.MapFS{"crossing.sav": {Data: data}})
	press(gs, "Enter")
	if !gs.canDivertPirate() {
		t.Fatal("could not replay the crossing")
	}
}
