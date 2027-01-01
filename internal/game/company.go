package game

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"

	"pirate-wars/internal/common"
	"pirate-wars/internal/people"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/ship"
)

type officer struct {
	Post                       assignment // Empty when the officer has no post. The sloop keeps the old one for their return.
	Profile                    character
	Name, Background, Ambition string
	CloseBonus, Share          int
	XP                         int
	FavorDone                  bool
	Sponsored                  bool
	Vouched                    bool
	Promise                    payPromise
	Supper                     sharedSupper
	AmbitionDone               bool
	Homecoming                 homecomingChoice
	Taught                     int
	Lessons                    uint32                    `json:",omitempty"` // One bit for each port whose old hand taught them.
	CaredBy                    [len(portraitStyles)]bool // Indexed by command ID, including the original captain at zero.
	Home                       int                       // Stable ID. Zero is the starting officer, then towns, then deck promotions.
	Mentor                     string
	Lent                       int `json:",omitempty"` // Lessons towards the extra one a captain who teaches gives.
}

const maxOfficerShare = 7

type shipCompany struct {
	Profile      character
	Portrait     int // One-based save slot chosen during creation. Zero keeps the seeded captain.
	Captain      string
	Command      commandRecord
	Officers     []officer
	Ashore       []ashoreOfficer
	Memorial     []memorialEntry
	Former       formerCaptain
	Away         officer
	Deliveries   int     `json:"-"`
	Hands        int     // Total payroll and berths, including hands on the sloop.
	Experience   float64 // Shared by the hands, from 0 to 100.
	LastFought   string  // The last ship they broke off from.
	SloopHands   int
	prizeHands   int         // Aboard the ships you took. Counted from them, never saved.
	hull         ship.HullID // Your own ship. Set with it, never saved.
	Capstan      bool
	GunsFirst    bool `json:",omitempty"` // The opening order in a duel.
	Wounded      int
	Sick         int
	MissedMeal   bool
	Spyglass     int // Zero until recovered. Any other value means it is aboard.
	CaptainPlots bool
	Training     int
	Teacher      string

	PrizeCaptains []prizeCaptain `json:",omitempty"`

	book    *people.Book // Everyone who remembers you. Saved with the voyage.
	ports   int          // On this career's chart. Officers trained aboard are numbered after them.
	oldDuty assignment   // Set while loading a voyage saved before the five posts.
}

// Keep the original name distribution for reproducible seeded voyages.
var portraitStyles = [...]common.NameStyle{
	common.Feminine, common.Feminine, common.Feminine, common.Masculine, common.Feminine, common.Masculine,
	common.Masculine, common.Masculine, common.Feminine, common.Masculine, common.Masculine, common.Masculine,
	common.Masculine, common.Masculine, common.Feminine, common.Feminine, common.Feminine, common.Masculine,
	common.Masculine, common.Feminine, common.Masculine, common.Masculine, common.Feminine, common.Feminine,
	common.Feminine, common.Masculine, common.Feminine, common.Feminine, common.Masculine, common.Masculine,
	common.Feminine, common.Masculine, common.Masculine, common.Masculine, common.Feminine, common.Masculine,
}

func generateCompany(seed uint64, faces []int, ports int) (shipCompany, []officer) {
	rng := rand.New(rand.NewPCG(seed, 5))
	used := map[string]bool{}
	name := func(index int) string {
		for {
			n := common.GenerateCrewName(rng, portraitStyles[faces[index]])
			first, last, _ := strings.Cut(n, " ")
			if first != last && !used[last] {
				used[last] = true
				return n
			}
		}
	}
	backgrounds := []string{"Former smuggler", "Reef pilot", "Packet runner", "Sailmaker", "Pearl diver", "Harbour guide"}
	ambitions := []string{"Saving for a ship.", "Charting the shoals.", "Restoring a family inn.", "Opening a sail loft.", "Seeking a lost wreck.", "Training new pilots."}
	mate := func(home int) officer {
		i := rng.IntN(len(backgrounds))
		profile := generatedCharacter(seed, home+1)
		profile.Background, profile.Ambition = backgrounds[i], ambitions[i]
		return officer{Profile: profile, Name: name(home + 1), Home: home, Background: backgrounds[i], Ambition: ambitions[i], CloseBonus: 15 + rng.IntN(21), Share: 1 + rng.IntN(4)}
	}
	c := shipCompany{Profile: generatedCharacter(seed, 0), Captain: name(0), Hands: 12, Experience: startExperience, ports: ports, book: &people.Book{}}
	first := mate(0)
	first.Post = navigator
	c.enlist(&first)
	c.Officers = []officer{first}
	recruits := make([]officer, ports)
	for i := range recruits {
		recruits[i] = mate(i + 1)
	}
	return c, recruits
}

func (c *shipCompany) readyHands() int { return c.aboardHands() - c.Wounded - c.Sick }

func (c *shipCompany) hero(i int) *officer { return &c.Officers[i] }

// people lists every living officer the company remembers, wherever they serve.
func (c *shipCompany) people() []*officer {
	var all []*officer
	for i := range c.Officers {
		all = append(all, &c.Officers[i])
	}
	for i := range c.Ashore {
		all = append(all, &c.Ashore[i].Officer)
	}
	for i := range c.PrizeCaptains {
		all = append(all, &c.PrizeCaptains[i].Officer)
	}
	for _, h := range []*officer{&c.Away, &c.Former.Hero} {
		if h.Name != "" {
			all = append(all, h)
		}
	}
	return all
}

// person finds a living officer by command ID, which is Home + 1.
func (c *shipCompany) person(id int) *officer {
	for _, h := range c.people() {
		if h.Home+1 == id {
			return h
		}
	}
	return nil
}

func (c *shipCompany) valid() bool {
	if c.SloopHands < 0 || c.SloopHands > sloopWatch || c.SloopHands > 0 && (c.Away.Name == "" || c.SloopHands >= c.Hands-c.prizeHands-c.Wounded-c.Sick) {
		return false
	}
	if !c.validExperience() || c.Captain == "" || c.aboardHands() <= 0 || c.aboardHands() > c.berths() || c.Deliveries < 0 || c.Spyglass < 0 {
		return false
	}
	if c.Wounded < 0 || c.Wounded >= c.aboardHands() || c.Sick < 0 || c.Sick >= c.aboardHands()-c.Wounded {
		return false
	}
	if c.Training < 0 || c.Training > trainingGoal || (c.Training == trainingGoal) != (c.Teacher != "") {
		return false
	}
	if c.Command.ID < 0 || c.Command.ID > c.lastHero()+1 || c.Command.StartingXP < 0 || c.Command.PriorService < 0 {
		return false
	}
	seen := map[int]bool{}
	if c.Command.ID != 0 {
		if !c.fallen(-1) {
			return false
		}
		seen[c.Command.ID-1] = true
	} else if c.Command != (commandRecord{}) || c.fallen(-1) {
		return false
	}
	hasPartner := false
	names := map[string]bool{c.Captain: true}
	crew := slices.Clone(c.Officers)
	for _, a := range c.Ashore {
		if a.Port == "" || a.Officer.Post != "" && !slices.Contains(posts[:], a.Officer.Post) || a.Officer.Profile.TreatBy != 0 {
			return false
		}
		crew = append(crew, a.Officer)
	}
	for _, a := range c.PrizeCaptains {
		crew = append(crew, a.Officer)
	}
	if c.Away != (officer{}) {
		crew = append(crew, c.Away)
	}
	for i := range crew {
		o := &crew[i]
		if !o.validAmbition() || !o.validPromise(c) || !o.validSupper(c) {
			return false
		}
		if o.partnerOf(c.Command.ID) {
			if hasPartner {
				return false
			}
			hasPartner = true
		}
		if o.Sponsored && (o.Home <= 0 || o.Home > c.ports || o.XP < 1) {
			return false
		}
		if o.Home < 0 || o.Home > c.lastHero() || seen[o.Home] || o.Name == "" || names[o.Name] || o.XP < 0 || o.Lent < 0 || o.Lent >= lessonsExtra || o.Share <= 0 || o.Share > maxOfficerShare || o.CloseBonus <= 0 || o.CloseBonus > 100 {
			return false
		}
		if o.CaredBy[o.Home+1] {
			return false
		}
		if o.Home > c.ports {
			if o.Mentor == "" || o.XP < 1 {
				return false
			}
		} else if o.Mentor != "" {
			return false
		}
		seen[o.Home], names[o.Name] = true, true
	}
	for _, e := range c.Memorial {
		if e.XP < 0 || (e.Home == -1 || e.XP == 0) && e.Post != "Captain" {
			return false
		}
		if e.Home < -1 || e.Home > c.lastHero() || seen[e.Home] || e.Name == "" || names[e.Name] || e.Age < minAge || e.Age > maxAge || e.Background == "" || e.Post == "" {
			return false
		}
		seen[e.Home], names[e.Name] = true, true
	}
	for id := c.ports + 1; id < c.nextPromotion(); id++ {
		if !seen[id] {
			return false
		}
	}
	return seen[0] && c.validPosts()
}

func (c *shipCompany) favors() int {
	n := 0
	if c.Command.FavorDone {
		n++
	}
	for _, e := range c.Memorial {
		if e.FavorDone {
			n++
		}
	}
	for _, h := range c.people() {
		if h.FavorDone {
			n++
		}
	}
	return n
}

func (c *shipCompany) navigation() int { return min(10, c.Deliveries) }
func (c *shipCompany) leadership() int { return min(5, c.favors()) }

// laden is your own ship's speed with what she carries, before her crew.
func (gs *GameState) laden() float64 {
	speed := gs.flagship.BaseSpeed(gs.sailingCfg.HullSpeed, gs.economyCfg.SailUpgradeHullBonus)
	if gs.flagship.Fittings.Special == ship.CargoRacks && gs.hold.Cargo.Used() > gs.plainHold() {
		speed *= ship.RackedSpeed
	}
	return speed
}

func (gs *GameState) baseSailing() sailing.Config {
	cfg := gs.sailingCfg
	cfg.HullSpeed = gs.laden()
	if gs.company.Hands > 0 {
		cfg.HullSpeed *= gs.company.sailFactor(gs.company.readyHands())
		if gs.stores.Morale < lowMorale {
			cfg.HullSpeed *= 0.75
		}
	}
	bonus := gs.company.navigation()
	if h := gs.company.holder(navigator); h != nil {
		bonus += h.CloseBonus
	}
	if p := gs.slowestInCompany(cfg.HullSpeed); p != nil { // A line sails at the pace of its slowest ship.
		cfg.HullSpeed = gs.prizeSpeed(p)
	}
	cfg.PointOfSailClose *= 1 + float64(bonus)/100
	return cfg
}

// Quote the first unit, as on the merchant’s board.
// Quotes change as traders arrive. They come from this port's
// board. Never mutate the live markets or purse.
func (gs *GameState) tradeAdvice(job courierJob) string {
	origin := gs.adjacentDockTown()
	dest := gs.towns.GetByID(job.destination)
	word, known := gs.news[origin.GetID()][dest.GetID()]
	r := buyerReport{id: dest.GetID(), known: known, word: word, market: word.Market(gs.economyCfg)}
	if !gs.quoted(r) {
		return "No recent prices."
	}
	tip, ok := gs.bestLot(origin.Market(), r, 1)
	if !ok || tip.bid <= tip.cost {
		return ""
	}
	return fmt.Sprintf("The first crate of %s could earn %dg. Cargo cuts the letter’s pay.", strings.ToLower(tip.good.Label()), tip.bid-tip.cost)
}
