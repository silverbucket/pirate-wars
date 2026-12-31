package common

import (
	"image/color"
	"math/rand/v2"
	"strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

const SloopID = "company-sloop"

type Flag struct {
	Ship  ShipType
	Name  string
	Color color.Color
}

const (
	ShipWhite  = 101
	ShipPirate = 102
	ShipRed    = 103
	ShipGreen  = 104
	ShipBlue   = 105
	ShipYellow = 106
)

type ShipType int

var Flags = []Flag{
	{Ship: ShipPirate, Name: "Pirate", Color: color.RGBA{103, 124, 126, 255}},
	{Ship: ShipBlue, Name: "French", Color: color.RGBA{111, 153, 191, 255}},
	{Ship: ShipRed, Name: "English", Color: color.RGBA{219, 99, 88, 255}},
	{Ship: ShipGreen, Name: "Dutch", Color: color.RGBA{117, 188, 79, 255}},
	{Ship: ShipYellow, Name: "Spanish", Color: color.RGBA{231, 186, 35, 255}},
}

// Preserve the order used by seeded traders. Unmarked names can be used
// with any portrait or as a family name.
type NameStyle int

const (
	AnyName NameStyle = iota
	Masculine
	Feminine
)

var pirateNames = []struct {
	name  string
	style NameStyle
}{
	{"Gleeson", AnyName}, {"Orvin", Masculine}, {"Ripley", AnyName}, {"Preston", Masculine},
	{"Eldon", Masculine}, {"Dorset", AnyName}, {"Falk", Masculine}, {"Jorge", Masculine},
	{"Frederick", Masculine}, {"Hunter", AnyName}, {"Jasper", Masculine}, {"Salvodor", Masculine},
	{"Hailey", Feminine}, {"Rackham", AnyName}, {"Crowther", AnyName}, {"Lucifer", Masculine},
	{"Woolworth", AnyName}, {"Dunstan", Masculine}, {"Claire", Feminine}, {"Kaiser", Masculine},
	{"Kerwin", Masculine}, {"Morris", Masculine}, {"Ulrik", Masculine}, {"Asema", Feminine},
	{"Storm", AnyName}, {"Gladwin", Masculine}, {"Morse", AnyName}, {"Zell", AnyName},
	{"Penny", Feminine}, {"Janice", Feminine}, {"Barbara", Feminine}, {"Ironia", Feminine},
	{"Shauntelle", Feminine}, {"Elvira", Feminine}, {"Esmeralda", Feminine}, {"Bob", Masculine},
	{"Trixie", Feminine}, {"Wendy", Feminine}, {"Franz", Masculine}, {"Peggy", Feminine},
	{"Anous", AnyName}, {"Dick", Masculine}, {"Gaylord", Masculine}, {"Angus", Masculine},
	{"Pud", AnyName}, {"Bruce", Masculine}, {"Marty", Masculine}, {"Wolfgang", Masculine},
	{"Hyacinth", Feminine}, {"Zimoslav", Masculine}, {"Rufulus", Masculine}, {"Nolif", Masculine},
	{"Lollie", Feminine}, {"Malvina", Feminine}, {"Stella", Feminine}, {"Xensor", AnyName},
	{"Bentley", Masculine}, {"Cordelia", Feminine}, {"Johnson", AnyName}, {"Muff", AnyName},
	{"Titus", Masculine}, {"Anthony", Masculine},
}

// CrewNameStyle recovers the first-name style used for a saved crew member.
func CrewNameStyle(name string) NameStyle {
	first, _, _ := strings.Cut(name, " ")
	for _, n := range pirateNames {
		if n.name == first {
			return n.style
		}
	}
	return AnyName
}

var captainTitles = []string{"Captain", "Admiral", "Apprentice", "Pirate", "Skipper", "Commander", "Boatswain", "Officer",
	"Traitor", "Ghostly", "Commodore", "Agent", "Seaman", "Rebel", "Privateer", "First Mate", "Buccaneer", "Sir"}

// ShortCaptainName keeps the identifying part of a generated name on
// ship labels, including a byname when the captain has no given name.
func ShortCaptainName(name string) string {
	for _, title := range captainTitles {
		if rest, ok := strings.CutPrefix(name, title+" "); ok {
			name = rest
			break
		}
	}
	name = strings.TrimPrefix(name, "Von ")
	if strings.HasPrefix(name, "The ") {
		name, _, _ = strings.Cut(name, " Of ")
		name, _, _ = strings.Cut(name, " Yon ")
		return name
	}
	if quoted, ok := strings.CutPrefix(name, `"`); ok {
		if byname, _, ok := strings.Cut(quoted, `"`); ok {
			return byname
		}
	}
	first, _, _ := strings.Cut(name, " ")
	return first
}

func GenerateCaptainName(rng *rand.Rand) string {
	return generateName(rng, AnyName, false)
}

// GenerateCrewName leaves rank to the roster, since assignments can change.
func GenerateCrewName(rng *rand.Rand, style NameStyle) string {
	return generateName(rng, style, true)
}

func generateName(rng *rand.Rand, style NameStyle, compact bool) string {
	roll := func() bool {
		return rng.IntN(2) == 0
	}
	grab := func(s []string) string {
		return s[rng.IntN(len(s))]
	}

	pickName := func(style NameStyle) string {
		for {
			n := pirateNames[rng.IntN(len(pirateNames))]
			if style == AnyName || n.style == style || n.style == AnyName {
				return n.name
			}
		}
	}
	var flair = []string{"Dishonest", "Soft Heart", "Balding", "Rum Lover", "Two Toes", "Hair", "Gloomy",
		"Cutthroat", "Dastardly", "Vile", "Ripe", "Pungent", "Piggy", "Pleasant", "Crazy", "Weasel", "Squealer", "Feral",
		"Snake", "Slayer", "Ghostly", "Traitor", "Coxswain", "One-tooth", "Windy", "Butter", "Betrayer", "Foxy"}
	var flairWithThe = []string{"Dishonest", "Soft Heart", "Balding", "Rum Lover", "Hair", "Gloomy",
		"Cutthroat", "Dastardly", "Vile", "Ripe", "Pungent", "Piggy", "Pleasant", "Crazy", "Weasel", "Squealer",
		"Snake", "Slayer", "Traitor", "Coxswain", "One-tooth", "Windy", "Butter", "Cozy", "Tide Turner", "Bear", "Savage"}
	var placePrefix = []string{"Port", "Isle of", "Saint", "South", "North", "East", "West", "Mt"}
	var place = []string{"Coxswain", "Rackham", "Seezley", "Salty", "Briller", "Dunstan", "Cordith", "Firth", "Barbady",
		"Yorben", "Nillith", "Sanctitly", "Laction", "Derzley", "Jitterham", "Milktown", "Appleton", "Greently", "Asstin",
		"Hoplonton", "Welgadin", "Klappertown", "Windville", "Folkenwald", "Dids", "Munkton", "Shallows", "Plaqard", "Oiltown", "Willows", "Quellton"}
	var placeSuffix = []string{"Bay", "Island", "Falls", "Harbour", "Lake", "River", "Way", "Rock", "Springs", "Bend", "Beach", "Point"}

	if compact {
		first := pickName(style)
		if roll() {
			for {
				last := pirateNames[rng.IntN(len(pirateNames))]
				if last.style == AnyName {
					return first + " " + last.name
				}
			}
		}
		return first + " " + grab(place)
	}
	fullName := []string{}
	last := "none"
	if roll() {
		fullName = append(fullName, grab(captainTitles))
		last = "title"
	}
	if roll() {
		fullName = append(fullName, pickName(AnyName))
		last = "firstName"
	}
	if roll() && roll() && roll() && last != "title" {
		fullName = append(fullName, "von")
		fullName = append(fullName, pickName(AnyName))
		last = "von"
	} else if roll() && last != "title" {
		fullName = append(fullName, "the")
		fullName = append(fullName, grab(flairWithThe))
		last = "theflair"
	} else if roll() {
		fullName = append(fullName, "\""+grab(flair)+"\"")
		last = "flair"
	} else {
		fullName = append(fullName, pickName(AnyName))
		last = "lastName"
	}

	if last == "none" || last == "title" || last == "flair" {
		fullName = append(fullName, pickName(AnyName))
	}

	if roll() && roll() {
		fullName = append(fullName, "of")
		if roll() && roll() {
			fullName = append(fullName, grab(placePrefix))
		}
		fullName = append(fullName, grab(place))
		if roll() && roll() {
			fullName = append(fullName, grab(placeSuffix))
		}
	} else if roll() && roll() && roll() && roll() && roll() {
		fullName = append(fullName, "yon")
		fullName = append(fullName, grab(place))
	}
	return cases.Title(language.English).String(strings.Join(fullName, " "))
}

func GetRandomFlag(rng *rand.Rand) Flag {
	return Flags[rng.IntN(len(Flags))]
}
