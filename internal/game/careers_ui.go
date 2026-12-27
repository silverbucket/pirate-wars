package game

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"pirate-wars/internal/storage"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
)

// refreshCareers rereads the files, which another window may have changed.
func (gs *GameState) refreshCareers() {
	gs.careers = nil
	if gs.saves.dir != "" {
		gs.careers = listCareers(gs.saves.dir)
	}
	gs.careerSel = max(0, min(gs.careerSel, len(gs.careers)-1))
}

// latest is the career that Continue opens.
func (gs *GameState) latest() *careerEntry {
	if len(gs.careers) > 0 && gs.careers[0].loads {
		return &gs.careers[0]
	}
	return nil
}

func (gs *GameState) continueCareer() {
	if e := gs.latest(); e != nil {
		gs.load(e.id, saveKinds...)
	}
}

func (gs *GameState) load(id string, kinds ...string) bool {
	err := gs.openCareer(id, kinds...)
	switch {
	case err == nil:
		return true
	case errors.Is(err, fs.ErrNotExist):
		gs.setNotice("There is no such save.")
	case errors.Is(err, errIncompatible):
		gs.setNotice("This version can't open that career. Your file is safe.")
	default:
		gs.setNotice("That save can't be read. Your files are untouched.")
	}
	return false
}

// confirm reports whether the same command was pressed twice in a row.
func (gs *GameState) confirm(command, warning string) bool {
	if gs.armed == command {
		gs.armed = ""
		return true
	}
	gs.armed = command
	gs.setNotice(warning)
	return false
}

func (gs *GameState) openCareers() {
	gs.notice, gs.armed = notice{}, ""
	gs.refreshCareers()
	ViewType = world.ViewTypeCareers
}

func (gs *GameState) selectedCareer() *careerEntry {
	if gs.careerSel < len(gs.careers) {
		return &gs.careers[gs.careerSel]
	}
	return nil
}

func (gs *GameState) moveCareer(step int) {
	gs.armed = ""
	if n := len(gs.careers); n > 0 {
		gs.careerSel = (gs.careerSel + step + n) % n
	}
}

func hasCareer(gs *GameState) bool    { return gs.selectedCareer() != nil }
func careerLoads(gs *GameState) bool  { return hasCareer(gs) && gs.selectedCareer().loads }
func careerDocked(gs *GameState) bool { return hasCareer(gs) && gs.selectedCareer().harbour != "" }

func careersKeyMap() KeyMap {
	return KeyMap{
		{key: []string{"Enter"}, label: "Continue", barEnabled: careerLoads, disabledReason: "This version can't open that career. Your file is safe.",
			exec: func(gs *GameState) { gs.load(gs.selectedCareer().id, saveKinds...) }},
		{key: []string{"H"}, label: "Last harbour", barEnabled: careerDocked, disabledReason: "This captain has not left a port yet.",
			exec: func(gs *GameState) {
				e := gs.selectedCareer()
				if gs.confirm("harbour"+e.id, "Go back to "+e.harbour+"? Later progress is lost. Press H again.") {
					gs.load(e.id, harbourSave)
				}
			}},
		{key: []string{"F"}, label: "Save to a file", barEnabled: hasCareer, disabledReason: "No careers yet.", exec: (*GameState).exportCareer},
		{key: []string{"X"}, label: "Delete", barEnabled: hasCareer, disabledReason: "No careers yet.", exec: (*GameState).deleteCareer},
		{key: []string{"Escape"}, label: "Back", exec: func(gs *GameState) {
			gs.notice, gs.armed = notice{}, ""
			ViewType = world.ViewTypeTitle
		}},
		{key: []string{"Up"}, exec: func(gs *GameState) { gs.moveCareer(-1) }},
		{key: []string{"Down"}, exec: func(gs *GameState) { gs.moveCareer(1) }},
		quitItem(),
	}
}

func (gs *GameState) exportCareer() {
	e := gs.selectedCareer()
	// The listed header came from the newest file that is whole.
	name := e.files[0]
	for _, f := range e.files {
		if data, err := storage.Read(filepath.Join(gs.saves.dir, f)); err == nil {
			if h, whole := readHeader(data); whole && h == e.saveHeader {
				name = f
				break
			}
		}
	}
	data, err := storage.Read(filepath.Join(gs.saves.dir, name))
	if err == nil {
		file := strings.Map(func(r rune) rune {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				return unicode.ToLower(r)
			}
			return '-'
		}, "captain "+e.name()+" "+e.Date) + ".sav"
		var where string
		if where, err = storage.Export(file, data); err == nil {
			gs.setNotice("Copied to " + where)
			return
		}
	}
	gs.setNotice("Could not write the file.")
}

func (gs *GameState) deleteCareer() {
	e := gs.selectedCareer()
	if !gs.confirm("delete"+e.id+e.Date, "Delete Captain "+e.name()+" for good? Press X again.") {
		return
	}
	failed := false
	for _, name := range e.files {
		failed = storage.Remove(filepath.Join(gs.saves.dir, name)) != nil || failed
	}
	gs.refreshCareers()
	if failed {
		gs.setNotice("Could not delete every file.")
		return
	}
	gs.setNotice("Captain " + e.name() + "'s career is deleted.")
}

func (e careerEntry) name() string {
	if e.Captain == "" {
		return "Unknown"
	}
	return e.Captain
}

func (e careerEntry) summary() string {
	return fmt.Sprintf("Captain %s   ·   %s   ·   %dg", e.name(), e.Date, e.Gold)
}

const classicNotice = "Open this 800×800 career in Pirate Wars Classic. Your file is safe."

func (e careerEntry) detail() string {
	switch {
	case !e.loads && e.Chart == 2:
		return classicNotice
	case !e.loads && (e.Format > saveFormat || e.Chart != voyageVersion) && e.Build != "":
		return "Sails in version " + e.Build + ". This version can't open it. Your file is safe."
	case !e.loads && e.Chart != 0 && e.Chart != voyageVersion:
		return "From an older version. This version can't open it. Your file is safe."
	case !e.loads:
		return "These files are damaged. Nothing was deleted."
	case e.Saved == 0:
		return "From an older version. Continuing leaves the old file as it is."
	}
	text := "Last played " + time.Unix(e.Saved, 0).Format("2 Jan 2006")
	if e.harbour != "" {
		text += "   ·   Left port on " + e.harbour
	}
	return text
}

const careersPerPage = 5

func (gs *GameState) careersScreen() overlayScreen {
	var rows []overlayRow
	if len(gs.careers) == 0 {
		rows = append(rows, overlayRow{kind: rowCallout, icon: bookIcon, text: "No careers yet", subtext: "The game saves as you sail. Your captains appear here."})
	}
	first := gs.careerSel / careersPerPage * careersPerPage
	for i := first; i < min(first+careersPerPage, len(gs.careers)); i++ {
		e := gs.careers[i]
		row := overlayRow{kind: rowCallout, icon: shipIcon, text: e.summary(), subtext: e.detail(), selected: i == gs.careerSel,
			cardAction: func() { gs.armed, gs.careerSel = "", i }}
		if i == gs.careerSel {
			row.accentColor = menuGold
		}
		if !e.loads {
			row.icon = bookIcon
			row.dim = true
		}
		rows = append(rows, row)
	}
	hint := "↑ ↓ choose a captain. To bring back a file, drop it on this window."
	if len(gs.careers) > careersPerPage {
		hint = fmt.Sprintf("%d of %d   ·   %s", gs.careerSel+1, len(gs.careers), hint)
	}
	rows = append(rows, overlayRow{text: hint})
	styles := []buttonStyle{btnPrimary, btnDefault, btnInfo, btnDanger, btnGhost}
	var buttons []overlayAction
	for i, item := range careersKeyMap()[:len(styles)] {
		off := item.barEnabled != nil && !item.barEnabled(gs)
		buttons = append(buttons, overlayAction{label: item.barLabel(), style: styles[i], disabled: off, disabledReason: item.disabledReason, do: func() { item.exec(gs) }})
	}
	rows = append(rows, overlayRow{buttons: buttons})
	return overlayScreen{icon: bookIcon, title: "Captains", subtitle: "Every career kept here", rows: rows}
}

// acceptDrop imports career files dropped on the title or this screen.
func (gs *GameState) acceptDrop() {
	if ViewType != world.ViewTypeTitle && ViewType != world.ViewTypeCareers {
		return
	}
	dropped := ebiten.DroppedFiles()
	if dropped == nil {
		return
	}
	gs.openCareers()
	gs.importFiles(dropped)
	gs.refreshActionBar()
}

func (gs *GameState) importFiles(files fs.FS) {
	if gs.saves.dir == "" {
		gs.setNotice(storage.SaveFailed)
		return
	}
	added, refused := 0, 0
	_ = fs.WalkDir(files, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil || info.Size() > maxSaveBytes {
			refused++
			gs.setNotice("That isn't a Pirate Wars career.")
			return nil
		}
		data, err := fs.ReadFile(files, path)
		if err == nil {
			err = gs.importCareer(data)
		}
		if err == nil {
			added++
		} else {
			refused++
		}
		switch {
		case err == nil:
			gs.setNotice("Career added from " + filepath.Base(path))
		case errors.Is(err, errAlreadyHere):
			gs.setNotice("That career is already here.")
		case errors.Is(err, errIncompatible):
			if h, _ := readHeader(data); h.Chart == 2 {
				gs.setNotice(classicNotice)
			} else {
				gs.setNotice("This version can't open that career. Your file is safe.")
			}
		case errors.Is(err, errInvalidVoyage):
			gs.setNotice("That isn't a career this game can read.")
		default:
			gs.setNotice(storage.SaveFailed)
		}
		return nil
	})
	if added+refused > 1 {
		gs.setNotice(fmt.Sprintf("Careers added: %d. Files not added: %d.", added, refused))
	}
	gs.refreshCareers()
}
