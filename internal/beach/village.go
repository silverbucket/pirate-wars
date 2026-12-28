package beach

import (
	"hash/fnv"
	"slices"
	"strconv"
	"strings"
)

// Who is somebody who lives on the beach.
type Who string

const (
	Mags   Who = "mags"
	Nan    Who = "nan"
	Tobias Who = "tobias"
	Pip    Who = "pip"
	Ines   Who = "ines"
)

// Founders are the four hands who stay behind with her.
var Founders = [...]Who{Mags, Nan, Tobias, Pip}

type Person struct{ Name, Job string }

var People = map[Who]Person{
	Mags:   {"Mags", "Keeps the tavern"},
	Nan:    {"Nan", "Watches the sea"},
	Tobias: {"Tobias", "Builds things"},
	Pip:    {"Pip", "Lights the fires"},
	Ines:   {"Ines", "Bakes the bread"},
}

// Village is the tavern and everything that has happened round her. All of it
// is saved.
type Village struct {
	Ship    string
	Hull    string // sloop, brig, merchantman or frigate
	At      Vec
	Heading float64
	Cracks  int
	Seed    uint32
	Visits  int // 0 is opening night, which lasts until you leave
	Met     map[Who]bool
	Faces   map[Who]int
	Lit     bool // you lit the fire on opening night
	Story   []Happening
}

// Happening is one thing that changed. Pick stays empty while a question is
// open, and Alone means they answered it without you.
type Happening struct {
	Beat    string
	Visit   int
	Pick    string `json:",omitempty"`
	Settled int    `json:",omitempty"` // the visit on which it was answered
	Alone   bool   `json:",omitempty"`
}

// Facts are what people on the beach have heard about you.
type Facts struct {
	Captain string
	Officer string
	Fallen  string // an officer who died since you were last here
	Newship string // what you sail now, if it changed
	Wanted  bool
}

func (v *Village) Valid() bool {
	if strings.TrimSpace(v.Ship) == "" || v.Cracks < 0 || v.Cracks > MaxCrack || v.Visits < 0 ||
		!(v.At.X >= 0 && v.At.X <= Width && v.At.Y >= 0 && v.At.Y <= Width) || !(v.Heading >= -4 && v.Heading <= 4) {
		return false
	}
	seen := map[string]bool{}
	for _, h := range v.Story {
		b := beatByID(h.Beat)
		if b == nil || seen[h.Beat] || h.Visit < 1 || h.Visit > v.Visits || h.Settled > v.Visits || h.Pick != "" && b.choice(h.Pick) == nil || h.Alone && b.ask == nil {
			return false
		}
		seen[h.Beat] = true
	}
	return true
}

func (v *Village) Clone() *Village {
	if v == nil {
		return nil
	}
	c := *v
	c.Story = slices.Clone(v.Story)
	c.Met, c.Faces = map[Who]bool{}, map[Who]int{}
	for k, x := range v.Met {
		c.Met[k] = x
	}
	for k, x := range v.Faces {
		c.Faces[k] = x
	}
	return &c
}

func (v *Village) happening(beat string) *Happening {
	for i := range v.Story {
		if v.Story[i].Beat == beat {
			return &v.Story[i]
		}
	}
	return nil
}

// did is whether a beat happened, and was answered this way if pick is given.
func (v *Village) did(beat, pick string) bool {
	h := v.happening(beat)
	return h != nil && (pick == "" || h.Pick == pick)
}

// since is how many visits ago something was settled, or -1.
func (v *Village) since(beat, pick string) int {
	if h := v.happening(beat); h != nil && h.Pick == pick {
		return v.Visits - max(h.Visit, h.Settled)
	}
	return -1
}

func (v *Village) hash(parts ...string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(strconv.FormatUint(uint64(v.Seed), 10) + strings.Join(parts, "/")))
	return h.Sum32()
}

// Arrive brings the beach up to date when you step ashore. Nothing changes
// within a month. Longer absences bring more news, but no more than three.
func (v *Village) Arrive(months int) bool {
	if months < 1 {
		return false
	}
	open := v.Open()
	v.Visits++
	if open != nil {
		v.alone(open)
	}
	if v.Visits == 1 { // You always come back to a hut and an argument.
		v.Story = []Happening{{Beat: "hut", Visit: 1}, {Beat: "ground", Visit: 1}}
		return true
	}
	for n := min(3, 1+months/6); n > 0; n-- {
		b := v.next()
		if b == nil {
			break
		}
		v.Story = append(v.Story, Happening{Beat: b.id, Visit: v.Visits})
		if n > 1 && b.ask != nil {
			v.alone(&v.Story[len(v.Story)-1])
		}
	}
	return true
}

func (v *Village) alone(h *Happening) {
	h.Pick, h.Settled, h.Alone = beatByID(h.Beat).ask.alone, v.Visits, true
}

// next is something that could happen now. Things that follow from an earlier
// answer come before things that could happen anywhere.
func (v *Village) next() *beat {
	var best *beat
	var rank uint32
	for i := range beats {
		b := &beats[i]
		if v.did(b.id, "") || v.Visits < b.from || b.when != nil && !b.when(v) {
			continue
		}
		r := uint32(b.from)<<8 | v.hash(b.id)&255
		if b.when != nil {
			r = v.hash(b.id) & 255
		}
		if best == nil || r < rank {
			best, rank = b, r
		}
	}
	return best
}

// Open is the question waiting for you, if there is one.
func (v *Village) Open() *Happening {
	for i := range v.Story {
		if h := &v.Story[i]; h.Pick == "" && beatByID(h.Beat).ask != nil {
			return h
		}
	}
	return nil
}

// Choices is what you can answer when you talk to somebody. Only the people it
// concerns will hear it.
func (v *Village) Choices(w Who) []Choice {
	h := v.Open()
	if h == nil {
		return nil
	}
	ask := beatByID(h.Beat).ask
	if !slices.Contains(ask.of, w) {
		return nil
	}
	out := slices.Clone(ask.choices)
	for i := range out {
		out[i].Label, out[i].Note = v.fill(out[i].Label), v.fill(out[i].Note)
	}
	return out
}

// Decide answers the open question.
func (v *Village) Decide(id string) bool {
	h := v.Open()
	if h == nil || beatByID(h.Beat).choice(id) == nil {
		return false
	}
	h.Pick, h.Settled = id, v.Visits
	return true
}

// Sore says why somebody is angry with you, or nothing. It wears off.
func (v *Village) Sore(w Who) string {
	for _, h := range v.Story {
		if h.Pick == "" || h.Alone {
			continue
		}
		c := beatByID(h.Beat).choice(h.Pick)
		if c.sore == w && v.Visits-h.Settled <= c.lasts {
			return c.why
		}
	}
	return ""
}

// Here lists who lives on the beach now.
func (v *Village) Here() []Who {
	out := slices.Clone(Founders[:])
	if v.did("stranger", "") && !v.did("stranger", "go") {
		out = append(out, Ines)
	}
	return out
}

// News is what changed since your last visit, in plain sentences.
func (v *Village) News() []string {
	var out []string
	for _, h := range v.Story {
		b := beatByID(h.Beat)
		switch {
		case h.Alone && h.Settled == v.Visits:
			out = append(out, v.fill(b.ask.aloneNews))
		case h.Visit == v.Visits:
			out = append(out, v.fill(b.news(v)))
		}
	}
	return out
}

// Decided is what your answers came to on this visit, for the log.
func (v *Village) Decided() []string {
	var out []string
	for _, h := range v.Story {
		if h.Settled == v.Visits && h.Pick != "" && !h.Alone {
			out = append(out, v.fill(beatByID(h.Beat).choice(h.Pick).news))
		}
	}
	return out
}

// Talk is what somebody has to say, a page at a time.
func (v *Village) Talk(w Who, f Facts) []string {
	var out []string
	add := func(s string) {
		if s != "" {
			out = append(out, strings.Split(v.fillWith(s, f), "|")...)
		}
	}
	if v.Visits == 0 {
		switch {
		case v.Lit:
			add(party[w])
		default:
			add(opening[w])
			if w == Mags && v.Cracks > 0 {
				add(crackedOpening)
			}
		}
		return out
	}
	answered := false
	var fresh []string
	for _, h := range v.Story {
		b := beatByID(h.Beat)
		switch {
		case h.Alone && h.Settled == v.Visits:
			fresh = append(fresh, b.ask.aloneSays[w])
		case h.Pick != "" && h.Settled == v.Visits:
			s := b.choice(h.Pick).says[w]
			answered = answered || s != ""
			fresh = append(fresh, s)
		case h.Visit == v.Visits:
			fresh = append(fresh, b.says(v)[w])
		}
	}
	if v.Sore(w) != "" && !answered {
		add(sore[w])
	}
	for _, s := range fresh {
		add(s)
	}
	if w == Mags && f.Fallen != "" {
		add("We heard about {fallen}. I poured one and left it on the bar. Nobody’s touched it.")
	} else if w == Mags && f.Newship != "" {
		add("So that’s your {newship} out there. She’s very nice. I’ve told this one she’s nicer.")
	}
	if w == Nan && f.Wanted && v.Visits > 1 {
		add("Fishermen say there’s a price on you again. I said I’d never heard of you. They bought me a drink anyway.")
	}
	if len(out) == 0 {
		pool := chat[w](v)
		add(pool[int(v.hash(string(w))%uint32(len(pool))+uint32(v.Visits))%len(pool)])
	}
	return out
}

func (v *Village) fill(s string) string { return v.fillWith(s, Facts{}) }

func (v *Village) fillWith(s string, f Facts) string {
	return strings.NewReplacer("{ship}", v.Ship, "{girl}", v.Girl(), "{sign}", Misspell(v.Ship), "{you}", f.Captain, "{fallen}", f.Fallen, "{newship}", f.Newship).Replace(s)
}

// Girl is the baby's name. They take it from the ship.
func (v *Village) Girl() string {
	words := strings.Fields(v.Ship)
	return words[len(words)-1]
}

// Name is what everyone calls the tavern.
func (v *Village) Name() string {
	if v.did("sign", "") {
		return "The " + Misspell(v.Ship)
	}
	return "The " + v.Ship
}

// Misspell swaps two letters near the end, where a painter runs out of care.
func Misspell(s string) string {
	r := []rune(s)
	for i := len(r) - 3; i > 0; i-- {
		if r[i] != r[i+1] && r[i] != ' ' && r[i+1] != ' ' && r[i-1] != ' ' {
			r[i], r[i+1] = r[i+1], r[i]
			return string(r)
		}
	}
	return s
}

// Look is everything on the beach that can be seen.
type Look struct {
	Huts                                []Who
	Pegs, Garden, Beans, Keel, Launched bool
	Goat, Grave, Sign, Patched          bool
	Bell                                Bell
	Fallen, Whale, Swing, Still         bool
	Wedding, Baby                       bool
}

type Bell int

const (
	BellHangs Bell = iota
	BellGone
	BellBuried
)

func (v *Village) Look() Look {
	l := Look{
		Pegs: v.did("ground", "") && !v.did("ground", "mags") && !v.did("ground", "tobias"), Garden: v.did("ground", "mags"), Beans: v.did("beans", ""),
		Keel: v.did("ground", "tobias"), Launched: v.did("launch", ""),
		Goat: v.did("goat", "") && !v.did("goat", "eat"), Grave: v.did("goat", "eat"),
		Sign: v.did("sign", ""), Patched: v.did("storm", "") && v.Cracks > 0,
		Fallen: v.did("storm", ""), Whale: v.did("whale", ""), Swing: v.did("swing", ""), Still: v.did("still", ""),
		Wedding: v.did("wedding", "") && v.happening("wedding").Visit == v.Visits, Baby: v.did("baby", ""),
	}
	switch {
	case v.did("bell", "leave"):
		l.Bell = BellBuried
	case v.did("bell", "") && !v.did("bell", "hang"):
		l.Bell = BellGone
	}
	if v.did("hut", "") {
		l.Huts = append(l.Huts, Nan)
	}
	if v.Visits >= 2 {
		l.Huts = append(l.Huts, Pip)
	}
	if v.since("stranger", "stay") > 0 {
		l.Huts = append(l.Huts, Ines)
	}
	if v.Visits >= 4 && !v.did("wedding", "") {
		l.Huts = append(l.Huts, Tobias)
	}
	return l
}
