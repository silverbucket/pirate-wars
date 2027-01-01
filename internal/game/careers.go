package game

import (
	"cmp"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"pirate-wars/internal/common"
	"pirate-wars/internal/storage"
	"pirate-wars/internal/world"
)

// Every career has files of its own, so a new captain never replaces an old
// one. The names carry the format and chart, so another version of the game
// doesn't touch files it can't read.
const (
	currentSave  = "current"  // The latest moment. Continue loads it.
	previousSave = "previous" // The current file before that, in case it is damaged.
	harbourSave  = "harbour"  // The last departure from a port.
	legacySave   = "voyage.sav"
)

var saveKinds = []string{currentSave, previousSave, harbourSave}

func careerFile(chart int, id, kind string) string {
	return fmt.Sprintf("career-f%d-c%d-%s-%s.sav", saveFormat, chart, id, kind)
}

// careerSaves is one voyage's link to its files.
type careerSaves struct {
	dir string // Empty in tests and when there is nowhere to save.
	id  string
	// owned is the current file as this session last read or wrote it.
	// Anything else on disk belongs to another window or can't be read, so the
	// voyage moves to files of its own instead of replacing it.
	owned   [sha256.Size]byte
	owns    bool
	voyage  [sha256.Size]byte // The saved state, to skip writing it again.
	forked  bool              // The player has been told why it moved.
	started bool              // A captain has taken the helm.
	failed  bool              // The latest write failed. The screen says so.

	changes int // Counts log entries, which mark choices that can't be undone.
	seen    savePoint
	left    bool   // Left port since the last save.
	harbour []byte // A departure not yet written, kept until a write succeeds.
	order   int64  // The order of the latest save.
}

type savePoint struct {
	view, month, changes, page int
	fighting                   bool
	taken                      bool // Tells the first moment of a career from no moment at all.
}

// Once a career is lost or over, its last save stays as it was. A battle is
// saved from its first moment, so quitting one restarts it. So is a mutiny.
func (gs *GameState) canSave() bool {
	return gs.saves.dir != "" && gs.worthSaving()
}

func (gs *GameState) worthSaving() bool {
	return !gs.loss.pending && !gs.season.active && gs.loss.months == 0 && gs.saves.started && gs.ending == sailingCareer && !gs.captainLost &&
		gs.flagship.H > 0 && gs.scene.Kind != defeatScene && ViewType != world.ViewTypeLoss
}

// autosave runs after each frame, when every tick and command is finished. It
// saves on a new month, a changed screen, anything the log records, and the
// first and last moment of a battle.
func (gs *GameState) autosave() {
	s := &gs.saves
	if ViewType == gs.seaView() {
		s.started = true
	}
	now := savePoint{ViewType, gs.month(), s.changes, gs.scene.Page, gs.fighting(), true}
	if s.dir == "" && gs.worthSaving() {
		s.failed = true
	}
	if !gs.canSave() || now == s.seen || now.fighting && s.seen.fighting {
		return
	}
	s.seen = now
	_ = gs.saveCareer()
}

// saveAway saves at once, when the player may not come back.
func (gs *GameState) saveAway() error {
	if !gs.worthSaving() {
		return nil
	}
	if gs.saves.dir == "" {
		return errNotSaved
	}
	if gs.saves.seen.fighting && gs.fighting() {
		if gs.saves.failed {
			return errNotSaved
		}
		return nil
	}
	return gs.saveCareer()
}

// A trial has no persistent career list. Pass its latest save to the
// muted child while the parent's temporary directory is still alive.
func (gs *GameState) saveForRestart(trial bool) (checkpoint string, unsaved bool) {
	if gs.saveAway() != nil {
		return "", true
	}
	if trial && gs.canSave() && gs.saves.id != "" {
		return filepath.Join(gs.saves.dir, careerFile(gs.world.Sea().Chart, gs.saves.id, currentSave)), false
	}
	return "", false
}

func (gs *GameState) saveCareer() error {
	err := gs.writeCareer()
	gs.saves.failed = err != nil
	if err != nil {
		gs.logger.Warnf("Could not save the career: %v", err)
	}
	return err
}

func (gs *GameState) header(kind string) saveHeader {
	return saveHeader{Format: saveFormat, Chart: gs.world.Sea().Chart, Build: buildVersion, Kind: kind, Captain: gs.company.Captain,
		Date: gs.clock.Date().Full(), Ship: strings.ToLower(gs.flagship.Specs().Name), Gold: gs.hold.Gold, Saved: time.Now().Unix(), Order: max(gs.saves.order, time.Now().Unix())}
}

func (gs *GameState) writeCareer() error {
	s, chart := &gs.saves, gs.world.Sea().Chart
	voyage, err := json.Marshal(gs.snapshot())
	if err != nil {
		return err
	}
	digest := sha256.Sum256(voyage)
	if s.id == "" {
		s.id = newCareerID()
	}
	if s.order == 0 {
		for _, e := range listCareers(s.dir) {
			if e.loads {
				s.order = max(s.order, e.Order)
			}
		}
	}
	s.order++
	if s.left {
		if s.harbour, err = encodeCareer(gs.header(harbourSave), voyage); err != nil {
			return err
		}
		s.left = false
	}
	old, err := storage.Read(filepath.Join(s.dir, careerFile(chart, s.id, currentSave)))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		old = nil
	case err == nil && digest == s.voyage && s.harbour == nil:
		// Nothing has happened here, whatever another window has done since.
		return nil
	case err != nil && s.owns:
		return err
	case err != nil || !s.owns || sha256.Sum256(old) != s.owned:
		if !s.forked {
			gs.setNotice("Another window changed this career. Saving yours separately.")
		}
		s.id, s.owns, s.forked, old = newCareerID(), false, true, nil
	}
	if old == nil || digest != s.voyage {
		data, err := encodeCareer(gs.header(currentSave), voyage)
		if err != nil {
			return err
		}
		if old != nil {
			// A full disk may refuse this copy yet still take the newer save.
			_ = storage.Write(filepath.Join(s.dir, careerFile(chart, s.id, previousSave)), old)
		}
		if err := storage.Write(filepath.Join(s.dir, careerFile(chart, s.id, currentSave)), data); err != nil {
			return err
		}
		s.owned, s.owns, s.voyage = sha256.Sum256(data), true, digest
	}
	if s.harbour != nil {
		if err := storage.Write(filepath.Join(s.dir, careerFile(chart, s.id, harbourSave)), s.harbour); err != nil {
			return err
		}
		s.harbour = nil
	}
	return nil
}

func newCareerID() string { return fmt.Sprintf("%016x", rand.Uint64()) }

// The trial source is read-only. The caller supplies an isolated save
// directory so a replay never replaces the source or a regular career.
func (gs *GameState) openTrial(path string) error {
	data, err := storage.Read(path)
	if err != nil {
		return err
	}
	next, err := gs.readVoyage(data)
	if err != nil {
		return err
	}
	gs.replaceVoyage(next)
	gs.settings.Begun = true
	ViewType = gs.seaView()
	if gs.visibleRunner() != nil {
		gs.lineTrial = path
	}
	return nil
}

// readVoyage builds the voyage a file describes. A file from another build may
// trip rules nobody foresaw, and that must not stop the game from opening.
func (gs *GameState) readVoyage(data []byte) (next *GameState, err error) {
	defer func() {
		if r := recover(); r != nil {
			gs.logger.Warnf("Save rejected: %v", r)
			next, err = nil, errInvalidVoyage
		}
	}()
	s, err := decodeCareer(data)
	if err != nil {
		return nil, err
	}
	return s.restore(gs.logger)
}

// openCareer loads the first kind of file that works, and says when that
// wasn't the first choice. The live voyage stays as it is on failure.
func (gs *GameState) openCareer(id string, kinds ...string) error {
	before := gs.saves
	dir := before.dir
	var failure error
	for i, kind := range kinds {
		data, err := storage.Read(filepath.Join(dir, findSave(dir, id, kind)))
		if err != nil {
			if failure == nil || !errors.Is(err, fs.ErrNotExist) {
				failure = err
			}
			continue
		}
		next, err := gs.readVoyage(data)
		if err != nil {
			failure = err
			continue
		}
		gs.replaceVoyage(next)
		s := &gs.saves
		s.started = true
		if id != legacySave {
			s.id = id
			// Going back to a harbour may replace the career's own latest save.
			// A damaged one stays, because the next save won't own it.
			if kind != currentSave {
				data, err = storage.Read(filepath.Join(dir, careerFile(next.world.Sea().Chart, id, currentSave)))
			}
			if err == nil {
				sum := sha256.Sum256(data)
				_, whole := readHeader(data)
				mine := before.id != id || before.owns && before.owned == sum
				if whole && (kind == currentSave || kinds[0] == harbourSave && mine) {
					s.owned, s.owns = sum, true
				}
			}
			s.forked = i > 0
			if voyage, err := json.Marshal(gs.snapshot()); err == nil && kind == currentSave {
				s.voyage = sha256.Sum256(voyage) // Looking in changes nothing.
			}
		}
		ViewType = gs.seaView()
		if gs.stores.Morale == 0 && ViewType == world.ViewTypeMainMap && !gs.checkMutiny() {
			gs.checkLoss() // leaving never ends a mutiny
		}
		if i > 0 {
			gs.setNotice("The latest save can't be read. Opened an earlier one from " + gs.clock.Date().Full() + ".")
		}
		return nil
	}
	return failure
}

// careerEntry describes a career for the title screen.
type careerEntry struct {
	saveHeader
	id      string
	files   []string // Current, previous, harbour.
	harbour string   // The date of the last departure, if there is one.
	loads   bool
}

var careerName = regexp.MustCompile(`^career-f(\d+)-c(\d+)-([0-9a-f]+)-(current|previous|harbour)\.sav$`)

// findSave names the file to open. An older format's file serves until this
// build has written its own.
func findSave(dir, id, kind string) string {
	if id == legacySave {
		return legacySave
	}
	name, best := careerFile(common.WideSea.Chart, id, kind), 0
	names, _ := storage.List(dir)
	for _, n := range names {
		if m := careerName.FindStringSubmatch(n); m != nil && m[3] == id && m[4] == kind && canOpen(m) {
			if format, _ := strconv.Atoi(m[1]); format > best {
				name, best = n, format
			}
		}
	}
	return name
}

// canRead says whether this build can load a whole file with this header.
func canRead(h saveHeader) bool {
	_, known := common.SeaFor(h.Chart)
	return known && h.Format <= saveFormat
}

// canOpen says whether a file's name is one this build can read.
func canOpen(name []string) bool {
	format, _ := strconv.Atoi(name[1])
	chart, _ := strconv.Atoi(name[2])
	return canRead(saveHeader{Format: format, Chart: chart})
}

func listCareers(dir string) []careerEntry {
	names, _ := storage.List(dir)
	groups := map[string]*careerEntry{}
	add := func(group, id string) *careerEntry {
		if groups[group] == nil {
			groups[group] = &careerEntry{id: id}
		}
		return groups[group]
	}
	// Within a career the kind says which file is newer. A clock may not.
	slices.SortFunc(names, func(a, b string) int { return cmp.Or(kindOf(a)-kindOf(b), strings.Compare(b, a)) })
	for _, name := range names {
		m := careerName.FindStringSubmatch(name)
		var e *careerEntry
		kind := currentSave
		if m != nil {
			// A career carried on from an older format is still one career.
			group := strings.Join(m[1:4], "-")
			if canOpen(m) {
				group = m[3]
			}
			e, kind = add(group, m[3]), m[4]
		} else if name == legacySave {
			e = add(legacySave, legacySave)
		} else {
			continue
		}
		e.files = append(e.files, name)
		data, err := storage.Read(filepath.Join(dir, name))
		if err != nil {
			continue
		}
		h, whole := readHeader(data)
		if m != nil && !whole {
			// The name still tells which version wrote a damaged file.
			fmt.Sscanf(name, "career-f%d-c%d-", &h.Format, &h.Chart)
		}
		loads := whole && canRead(h)
		if kind == harbourSave && loads && e.harbour == "" {
			e.harbour = h.Date
		}
		if e.Captain == "" || loads && !e.loads {
			e.saveHeader, e.loads = h, loads
		}
	}
	var out []careerEntry
	for _, e := range groups {
		out = append(out, *e)
	}
	slices.SortFunc(out, func(a, b careerEntry) int {
		switch {
		case a.loads != b.loads:
			if a.loads {
				return -1
			}
			return 1
		case a.Order != b.Order:
			return cmp.Compare(b.Order, a.Order)
		}
		return strings.Compare(a.id, b.id)
	})
	return out
}

// importCareer adds a copy of a file the player dropped on the window.
func (gs *GameState) importCareer(data []byte) error {
	next, err := gs.readVoyage(data)
	if err != nil {
		return err
	}
	for _, e := range listCareers(gs.saves.dir) {
		for _, name := range e.files {
			if have, err := storage.Read(filepath.Join(gs.saves.dir, name)); err == nil && string(have) == string(data) {
				return errAlreadyHere
			}
		}
	}
	if h, _ := readHeader(data); h.Format < saveFormat {
		voyage, err := json.Marshal(next.snapshot())
		if err != nil {
			return err
		}
		if data, err = encodeCareer(next.header(currentSave), voyage); err != nil {
			return err
		}
	}
	return storage.Write(filepath.Join(gs.saves.dir, careerFile(next.world.Sea().Chart, newCareerID(), currentSave)), data)
}

var errNotSaved = errors.New("the voyage was not saved")
var errAlreadyHere = errors.New("career already here")

func kindOf(name string) int {
	if m := careerName.FindStringSubmatch(name); m != nil {
		return slices.Index(saveKinds, m[4])
	}
	return 0
}
