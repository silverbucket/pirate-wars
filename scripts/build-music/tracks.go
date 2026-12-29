package main

// A track renders itself from scratch, so tracks can render side by side.
type track struct {
	name   string
	render func() (l, r []float64)
}

var tracks = []track{
	{"title", title},
	{"set-sail", setSail},
	{"town-french", frenchTown},
	{"town-english", englishTown},
	{"town-dutch", dutchTown},
	{"town-spanish", spanishTown},
	{"town-pirate", pirateTown},
	{"tavern", tavernJig},
	{"chase", chase},
	{"battle", battle},
	{"victory", victory},
	{"lost-ship", lostShip},
	{"treasure", treasure},
	{"retirement", retirement},
}

// "Drunken Sailor" is traditional. The title states it plainly, the battle
// drives it, and the loss and victory cues are built from pieces of it.
var (
	sailorVerse = tune(8, `A4.2 A4.1 A4.1 A4.2 A4.1 A4.1 | A4.2 D4.2 F4.2 A4.2 |
		G4.2 G4.1 G4.1 G4.2 G4.1 G4.1 | G4.2 C4.2 E4.2 G4.2 |
		A4.2 A4.1 A4.1 A4.2 A4.1 A4.1 | A4.2 B4.2 C5.2 D5.2 |
		C5.2 A4.2 G4.2 E4.2 | D4.4 D4.4`)
	sailorChorus = tune(8, `A4.4 A4.3 A4.1 | A4.2 D4.2 F4.2 A4.2 |
		G4.4 G4.3 G4.1 | G4.2 C4.2 E4.2 G4.2 |
		A4.4 A4.3 A4.1 | A4.2 B4.2 C5.2 D5.2 |
		C5.2 A4.2 G4.2 E4.2 | D4.4 D4.4`)
)

// The setting-out tune is original. Retirement plays it again at half speed.
var (
	outwardA = tune(8, `D4.2 F#4.2 A4.3 B4.1 | A4.4 F#4.2 A4.2 |
		B4.3 C#5.1 D5.2 B4.2 | A4.6 A4.2 |
		D5.3 C#5.1 B4.2 A4.2 | B4.2 A4.2 G4.2 F#4.2 |
		E4.2 F#4.2 G4.2 E4.2 | D4.6 -.2`)
	outwardB = tune(8, `B4.2 D5.2 G5.3 F#5.1 | F#5.4 D5.2 F#5.2 |
		E5.3 D5.1 C5.2 E5.2 | D5.6 D5.2 |
		F#5.3 E5.1 D5.2 B4.2 | B4.2 D5.2 E5.2 D5.2 |
		C#5.2 B4.2 A4.2 C#5.2 | D5.8`)
)

var (
	jigA = tune(6, `D5.1 A4.1 F#4.1 D4.1 F#4.1 A4.1 | B4.1 G4.1 B4.1 A4.2 F#4.1 |
		G4.1 F#4.1 G4.1 E4.1 F#4.1 G4.1 | E4.1 G4.1 C5.1 B4.1 A4.1 G4.1 |
		D5.1 A4.1 F#4.1 D4.1 F#4.1 A4.1 | B4.1 G4.1 B4.1 A4.2 F#4.1 |
		E4.1 F#4.1 G4.1 A4.1 G4.1 E4.1 | F#4.1 D4.1 D4.1 D4.3`)
	jigB = tune(6, `F#5.1 E5.1 D5.1 A4.1 D5.1 F#5.1 | G5.2 E5.1 C5.2 E5.1 |
		F#5.1 E5.1 D5.1 B4.1 D5.1 F#5.1 | E5.1 D5.1 C#5.1 A4.3 |
		F#5.1 E5.1 D5.1 A4.1 D5.1 F#5.1 | G5.2 E5.1 C5.2 E5.1 |
		B4.1 D5.1 G5.1 A4.1 E5.1 C#5.1 | D5.2 A4.1 D5.3`)
)
var (
	verse  = strain{"Dm Dm C C Dm Dm/C C Dm", sailorVerse}
	chorus = strain{verse.chords, sailorChorus}
	turn   = strain{"Dm F C Em Dm G F/C Dm", tune(8, `A4.3 G4.1 A4.2 D5.2 | C5.2 A4.1 G4.1 F4.2 A4.2 |
		G4.2 E4.2 G4.3 A4.1 | B4.3 A4.1 G4.2 E4.2 |
		F4.2 D4.1 E4.1 F4.2 A4.2 | B4.2 A4.2 D5.3 B4.1 |
		C5.3 A4.1 G4.2 E4.2 | D4.5 -.1 E4.1 F4.1`)}
	wind = strain{"G G Dm Dm C G Am Am", tune(8, `B4.3 D5.1 G4.2 B4.2 | D5.4 B4.2 G4.2 |
		A4.3 G4.1 F4.2 E4.2 | D4.4 -.2 A4.2 |
		G4.3 A4.1 C5.2 E5.2 | D5.2 B4.2 G4.3 D4.1 |
		E4.2 A4.2 C5.3 B4.1 | A4.4 E4.2 G4.2`)}
	haul = strain{"Dm Am G C F C G Am", tune(8, `D4.3 E4.1 F4.2 A4.2 | -.2 E4.2 A4.1 B4.1 C5.2 |
		D5.3 B4.1 G4.4 | -.2 E4.2 G4.2 C5.2 |
		A4.3 G4.1 F4.2 C4.2 | E4.3 F4.1 G4.2 E4.2 |
		D4.2 G4.2 B4.2 D5.2 | C5.3 B4.1 A4.2 -.2`)}
)

func title() (l, r []float64) {
	pickup := ending(haul, tune(8, "F4.4 A4.2 C5.2 | G4.2 E4.2 C4.4 | B3.3 D4.1 G4.4 | E4.3 C4.1 A3.2 E4.2"))
	echo := opening(verse, tune(8, "A4.2 -.2 A4.3 G4.1 | F4.4 D4.4 | G4.2 -.2 G4.3 F4.1 | E4.4 C4.4"))
	shout := opening(chorus, tune(8, "A4.3 G4.1 F4.2 A4.2 | D5.3 C5.1 A4.2 F4.2 | G4.3 E4.1 C4.2 E4.2 | G4.2 A4.2 C5.4"))
	high := opening(turn, tune(8, "D5.3 A4.1 F4.2 A4.2 | A4.1 G4.1 F4.2 C5.4 | E5.3 D5.1 C5.2 G4.2 | E4.2 F4.2 G4.4"))
	s := arrange(8, .15,
		section{verse, pick, pick, "bare", 1},
		section{chorus, box, box, "offbeat", .95},
		section{turn, pick, box, "step", 1},
		section{wind, bow, pick, "roll", 1},
		section{haul, lowBow, box, "offbeat", 1},
		section{verse, box, bow, "stomp", 1},
		section{chorus, bow, bow, "lift", 1.08},
		section{wind, lowBow, lowBow, "bare", 1.12},
		section{turn, box, pick, "roll", 1},
		section{haul, bow, box, "step", 1},
		section{high, bow, bow, "stomp", 1.1},
		section{shout, box, box, "stomp", 1.08},
		section{echo, bow, lowBow, "offbeat", 1},
		section{pickup, pick, pick, "roll", .95})
	s.play(64, sailorChorus, 0, 1, guitar, .55, -.3)
	reply := tune(8, "D4.6 F4.2 | F4.4 D4.4 | E4.6 C4.2 | C4.4 G3.4 | D4.4 F4.4 | F4.4 E4.4 | E4.4 C4.4 | A3.2 D4.2 F4.2 E4.2")
	s.play(6*64, reply, 0, .89, concertina, .17, .35)
	s.play(11*64, reply, 0, .94, fiddle, .28, -.38)
	return s.master(.22)
}

var (
	horizon = strain{"D D G A D/Bm G A/Em D", outwardA}
	crest   = strain{"G D C G Bm G/Em A D", outwardB}
	lee     = strain{"Bm G D A Em Bm G A", tune(8, `F#4.6 D4.2 | B3.4 D4.3 E4.1 |
		F#4.2 A4.2 D5.4 | C#5.4 -.4 |
		B4.4 G4.3 E4.1 | F#4.6 D4.2 | G4.2 B4.2 D5.2 B4.2 | A4.6 E4.2`)}
	islands = strain{"G D Em Bm C G Em A", tune(8, `G4.3 A4.1 B4.4 | -.2 F#4.2 A4.3 D5.1 |
		E5.4 B4.4 | D5.6 -.2 | C5.4 G4.2 E4.2 | D4.2 G4.2 B4.4 |
		-.2 B4.2 G4.3 E4.1 | E4.4 C#4.2 E4.2`)}
	tack = strain{"D F#m G A Bm G Em A", tune(8, `D4.3 E4.1 F#4.2 A4.2 | C#5.4 A4.2 F#4.2 |
		G4.2 D4.2 B4.3 G4.1 | A4.4 -.2 E4.2 |
		F#4.2 B4.2 D5.3 C#5.1 | B4.4 G4.4 |
		E4.3 G4.1 B4.2 D5.2 | C#5.4 A4.3 E4.1`)}
	drift = strain{"G Bm A D G D Em A", tune(8, `D5.6 -.2 | B4.4 F#4.4 | E4.3 F#4.1 A4.4 | F#4.8 |
		-.2 D4.2 G4.2 B4.2 | A4.6 F#4.2 | G4.4 E4.4 | C#4.6 -.2`)}
)

func setSail() (l, r []float64) {
	pickup := ending(tack, tune(8, "D5.4 B4.2 F#4.2 | G4.6 D4.2 | B3.4 E4.3 F#4.1 | E4.4 C#4.2 A3.2"))
	lull := opening(drift, tune(8, "B4.4 G4.4 | D4.6 -.2 | C#4.2 E4.2 A4.4 | D4.6 -.2"))
	crestFall := opening(crest, tune(8, "D5.2 B4.2 G4.4 | A4.6 F#4.2 | E4.2 G4.2 C5.3 B4.1 | B4.4 G4.2 D5.2"))
	returning := opening(horizon, tune(8, "D4.3 F#4.1 A4.2 D5.2 | F#5.4 D5.3 A4.1 | G4.2 A4.2 B4.4 | C#5.6 E5.2"))
	leeRise := opening(lee, tune(8, "B3.3 D4.1 F#4.4 | G4.6 B4.2 | D5.3 E5.1 F#5.4 | E5.2 C#5.2 A4.4"))
	inlet := opening(islands, tune(8, "D4.4 G4.3 A4.1 | A4.2 D5.2 F#4.4 | G4.4 B4.3 D5.1 | F#5.4 D5.4"))
	s := arrange(8, .14,
		section{horizon, bow, bow, "step", 1},
		section{crest, bow, box, "lift", .96},
		section{lee, pick, lowBow, "roll", 1},
		section{islands, box, pick, "bare", 1},
		section{tack, bow, pick, "offbeat", 1},
		section{drift, lowBow, lowBow, "roll", 1},
		section{horizon, pipe, box, "swell", .98},
		section{islands, bow, bow, "step", .98},
		section{crest, lowBow, pick, "offbeat", 1},
		section{tack, box, box, "lift", .94},
		section{lee, lowBow, pipe, "bare", 1.05},
		section{drift, pick, pick, "swell", 1},
		section{inlet, pick, box, "roll", 1},
		section{leeRise, bow, bow, "step", 1},
		section{returning, box, box, "offbeat", 1},
		section{crestFall, bow, bow, "lift", 1},
		section{lull, box, lowBow, "bare", 1},
		section{pickup, pick, bow, "roll", 1})
	s.play(0, outwardA, 0, .86, concertina, .14, .35)
	s.play(14*64, tune(8, "F#3.6 A3.2 | D4.8 | G3.4 B3.4 | C#4.6 E4.2 | F#4.4 D4.4 | G3.4 B3.4 | A3.4 B3.4 | A3.4 F#3.2 E3.2"), 0, .95, cello, .2, -.36)
	return s.master(.2)
}

func retirement() (l, r []float64) {
	s := arrange(8, .28,
		section{horizon, pick, pick, "roll", 1},
		section{crest, lowBow, lowBow, "roll", .93},
		section{drift, box, pick, "bare", .94},
		section{lee, lowBow, pick, "swell", .95},
		section{tack, bow, box, "roll", .88},
		section{horizon, lowBow, bow, "offbeat", .94},
		section{drift, pick, lowBow, "roll", .97})
	s.play(64, tune(8, "G4.8 | A4.6 -.2 | G4.4 E4.4 | B4.8 | D4.8 | G4.4 B4.4 | E4.8 | F#4.6 -.2"), 0, .96, concertina, .13, .4)
	s.play(5*64, outwardA, 0, 1, guitar, .44, .3)
	s.play(7*64-4, tune(4, "A3.1 C#4.1 E4.1 A4.1"), 0, 1, guitar, .42, .22)
	return s.master(.32)
}

func tavernJig() (l, r []float64) {
	a := strain{"D G/D Em C/G D G/D A D", jigA}
	b := strain{"D C Bm A D C G/A D", jigB}
	// The middle pair turns to E minor, then the last dance opens out in G.
	c := strain{"Em Bm Em D G Am Bm Em", tune(6, `E4.2 G4.1 B4.1 G4.1 E4.1 | F#4.2 D4.1 B3.2 D4.1 |
		E4.1 F#4.1 G4.1 B4.2 E5.1 | D5.1 A4.1 F#4.1 A4.3 |
		B4.2 G4.1 D5.2 B4.1 | C5.1 B4.1 A4.1 E4.2 G4.1 |
		F#4.1 D4.1 F#4.1 B4.2 A4.1 | G4.1 F#4.1 E4.1 E4.3`)}
	d := strain{"Em D G Am Em C Bm Em", tune(6, `E5.3 B4.2 G4.1 | A4.1 D5.1 E5.1 F#5.2 A4.1 |
		G4.1 B4.1 D5.1 G5.2 D5.1 | E5.2 C5.1 A4.2 B4.1 |
		B4.1 E5.1 F#5.1 G5.1 F#5.1 E5.1 | E5.2 D5.1 C5.2 G4.1 |
		B4.1 A4.1 F#4.1 D4.1 F#4.1 B4.1 | E4.2 B4.1 E5.3`)}
	e := strain{"G D Em C G D C/D G", tune(6, `G4.1 B4.1 D5.1 B4.2 A4.1 | F#4.1 A4.1 D5.1 A4.2 F#4.1 |
		G4.2 E4.1 B4.2 G4.1 | E4.1 G4.1 E4.1 C4.3 |
		D4.1 G4.1 A4.1 B4.1 A4.1 G4.1 | A4.2 B4.1 D5.3 |
		E5.1 C5.1 G4.1 A4.2 F#4.1 | G4.2 D4.1 G4.3`)}
	f := strain{"G C Am D G Em C/D G", tune(6, `D5.2 G5.1 B4.2 D5.1 | E5.2 C5.1 G4.1 C5.1 E5.1 |
		A4.2 C5.1 E5.2 C5.1 | D5.1 C5.1 A4.1 F#4.2 A4.1 |
		B4.1 D5.1 B4.1 G4.1 B4.1 D5.1 | E5.1 B4.1 G4.1 E4.2 G4.1 |
		G4.1 C5.1 E5.1 D5.1 A4.1 F#4.1 | G4.1 B4.1 D5.1 G4.3`)}
	pickup := ending(b, tune(6, "A4.2 D5.1 F#5.2 A4.1 | G4.1 C5.1 E5.1 C5.2 G4.1 | D5.2 B4.1 A4.2 C#5.1 | F#4.2 D4.1 A4.2 C#5.1"))
	bowOut := ending(f, tune(6, "D5.2 B4.1 G4.2 D4.1 | E4.1 G4.1 B4.1 E5.3 | C5.1 G4.1 E4.1 F#4.2 A4.1 | B4.2 A4.1 G4.3"))
	highRoll := opening(b, tune(6, "D5.2 F#5.1 A4.2 D5.1 | E5.1 D5.1 C5.1 G4.3 | B4.2 D5.1 F#5.2 D5.1 | C#5.2 E5.1 A4.3"))
	roll := opening(a, tune(6, "F#4.1 A4.1 D5.1 A4.2 F#4.1 | G4.2 B4.1 D5.1 A4.1 F#4.1 | E4.2 G4.1 B4.2 G4.1 | C5.2 E5.1 D5.3"))
	leap := opening(f, tune(6, "G4.2 D5.1 G5.2 D5.1 | C5.1 E5.1 C5.1 G4.3 | E4.2 A4.1 C5.2 A4.1 | A4.2 F#4.1 D4.3"))
	round := opening(e, tune(6, "B4.2 A4.1 G4.2 D4.1 | A4.2 F#4.1 D4.3 | E4.1 G4.1 B4.1 E5.2 D5.1 | C5.1 B4.1 G4.1 E4.3"))
	minorHigh := opening(d, tune(6, "B4.2 G4.1 E4.2 B4.1 | D5.2 E5.1 F#5.1 D5.1 A4.1 | B4.3 D5.2 B4.1 | C5.1 B4.1 A4.1 A4.3"))
	minorLow := opening(c, tune(6, "G4.1 F#4.1 E4.1 E4.2 B3.1 | D4.1 F#4.1 A4.1 B4.2 A4.1 | G4.2 B4.1 E5.2 B4.1 | A4.3 F#4.3"))
	s := arrange(6, .17,
		section{a, box, box, "skip", 1}, section{a, bow, box, "feet", 1},
		section{b, bow, bow, "feet", 1}, section{b, box, bow, "clap", 1},
		section{c, mando, box, "skip", 1}, section{c, bow, bow, "feet", 1},
		section{d, box, box, "feet", 1}, section{d, bow, lowBow, "clap", 1},
		section{e, lowBow, mando, "skip", 1}, section{e, pipe, bow, "feet", 1},
		section{f, bow, bow, "clap", 1}, section{f, box, lowBow, "feet", 1},
		section{minorLow, box, lowBow, "feet", 1}, section{minorHigh, mando, bow, "skip", 1},
		section{round, bow, bow, "clap", 1}, section{leap, mando, pipe, "clap", 1},
		section{roll, bow, mando, "feet", 1}, section{highRoll, lowBow, box, "clap", 1},
		section{bowOut, bow, box, "feet", 1}, section{pickup, box, mando, "skip", 1})
	s.play(7*48, d.line, 0, .74, mandolin, .41, .38)
	s.play(14*48, round.line, -12, .8, concertina, .16, .3)
	s.play(17*48, highRoll.line, 0, .78, fiddle, .22, -.3)
	return s.master(.12)
}

// Two breaths of pursuit. The second one pulls away just before the downbeat.
func chase() (l, r []float64) {
	s := newSong(48*16, .145)
	for k, phrase := range []struct{ line, deep, rim string }{
		{"D2.10 -.6 | -.8 A2.6 -.2 | D2.12 Eb2.4 | D2.6 -.6 C#2.4", "7..4............", "................"},
		{"D2.6 -.2 D2.6 F2.2 | E2.8 -.4 A2.4 | D2.6 -.2 F2.4 D2.4 | Eb2.10 D2.2 C#2.4", "7..4......4.....", "......2........."},
		{"D2.4 A2.2 D2.6 F2.4 | C2.4 G2.2 C2.6 E2.4 | Bb2.6 F2.2 D2.6 F2.2 | A2.6 E2.2 A2.4 C#3.4", "8..5....6..4....", "......3.......2."},
		{"D2.3 D2.3 A2.2 D2.4 F2.4 | F2.3 F2.3 C3.2 F2.4 E2.4 | Eb2.3 Eb2.3 Bb2.2 Eb2.4 G2.4 | A2.4 E2.2 A2.2 C#3.6 E3.2", "8..5..4.7..5..4.", "..2...4...2...4."},
		{"D2.6 A2.2 D3.6 A2.2 | C2.6 G2.2 C3.4 E3.4 | Bb2.4 F2.4 D3.4 Bb2.4 | A2.6 E2.2 A2.8", "8.45..547.45.45.", "3.3.4.3.3.3.4.34"},
		{"D2.12 -.4 | F2.8 E2.6 -.2 | Eb2.12 Bb2.4 | A2.8 -.4 E2.4", "8..4....5.......", "......3.......2."},
		{"D2.4 -.4 A2.4 -.4 | E2.6 F2.2 E2.8 | D2.8 -.2 C2.6 | Bb2.6 A2.2 G2.6 E2.2", "7.....4....5....", "...2............"},
		{"F2.4 C3.4 F2.6 E2.2 | Eb2.4 Bb2.4 Eb2.6 G2.2 | D2.4 A2.4 D3.6 C3.2 | A2.4 E2.4 A2.6 C#3.2", "7..4..5...5..4..", "....2...3.....3."},
		{"D2.3 A2.3 D3.2 D2.3 A2.3 F2.2 | C2.3 G2.3 C3.2 C2.3 G2.3 E2.2 | Bb2.3 F2.3 D3.2 Bb2.3 F2.3 D2.2 | A2.4 E2.4 A2.4 C#3.4", "8..5..4.7.4..5..", "..2...4...2...4."},
		{"D2.4 D3.4 F2.4 A2.4 | Eb2.4 Bb2.4 G2.4 Eb2.4 | D2.4 A2.4 F2.4 D2.4 | A2.6 E2.2 A2.4 C#3.4", "9.45..547.45.455", "3.3.4.3.3.3.4.34"},
		{"D2.8 F2.4 A2.4 | C3.6 G2.2 E2.6 G2.2 | Bb2.8 D3.6 F2.2 | A2.6 E2.2 C#3.8", "8..5..4.7..5....", "..3...4.......3."},
		{"D2.10 -.2 A2.4 | Eb2.8 G2.4 Bb2.4 | A2.12 -.4 | E2.6 -.4 C#2.6", "7..4........5...", "......2........."},
	} {
		at := float64(k * 64)
		s.play(at, tune(16, phrase.line), 0, .83, cello, .35, .12)
		for j := range 4 {
			t := at + float64(j*16)
			s.drums(t, 1, phrase.deep, phrase.rim)
			if j == 3 && k%3 != 2 {
				s.drums(t+12, 1, "..34", "...2")
			}
			if k == 4 || k == 9 {
				roots := [4]float64{38, 36, 34, 33}
				if k == 9 {
					roots = [4]float64{38, 39, 38, 33}
				}
				for n, accent := range []float64{.6, .32, .47, .4, .53, .31, .44, .38} {
					if j == 3 && n == 6 {
						continue
					}
					s.note(t+2*float64(n), roots[j], 1.3, bass, accent, -.22)
				}
			}
		}
	}
	s.play(3*64, tune(16, "A3.16 | C4.10 A3.6 | Bb3.12 G3.4 | E3.8 C#3.8"), 0, .96, cello, .21, -.4)
	s.play(9*64, tune(16, "D4.12 F4.4 | Eb4.8 G4.8 | F4.12 D4.4 | E4.8 C#4.8"), 0, .96, fiddle, .25, -.4)
	return s.master(.25)
}

func battle() (l, r []float64) {
	storm := strain{"Bb F C Dm Bb F A Dm", tune(8, `D5.6 F5.2 | C5.6 A4.2 | E5.6 G5.2 | F5.3 E5.1 D5.4 |
		D5.6 F5.2 | A5.6 G5.2 | E5.4 C#5.4 | D5.8`)}
	cut := strain{"Dm Dm Bb A Gm Dm Bb A", tune(8, `D4.3 A4.1 D5.2 -.2 | -.2 F5.2 A4.2 F4.2 |
		D4.3 F4.1 Bb4.2 D5.2 | C#5.2 -.1 A4.1 E4.4 |
		G4.2 Bb4.1 A4.1 G4.2 D4.2 | F4.2 A4.1 G4.1 F4.2 D4.2 |
		D4.2 F4.2 Bb4.2 D5.2 | C#5.3 A4.1 E5.4`)}
	run := strain{"Gm Dm Eb Bb Gm Dm A A", tune(8, `Bb4.2 G4.1 A4.1 Bb4.2 D5.2 | A4.2 F4.1 G4.1 A4.2 D5.2 |
		G4.2 Eb4.1 F4.1 G4.2 Bb4.2 | F4.4 D4.2 F4.2 |
		G4.3 A4.1 Bb4.3 G4.1 | A4.3 D5.1 F5.2 D5.2 |
		E5.2 C#5.2 A4.2 E4.2 | C#4.4 E4.2 A4.2`)}
	smoke := strain{"Dm C Bb A Dm F Gm A", tune(8, `A4.6 -.2 | G4.4 -.4 | F4.6 D4.2 | E4.8 |
		-.2 D4.2 A4.4 | C5.4 A4.4 | Bb4.3 A4.1 G4.4 | E4.4 C#4.2 E4.2`)}
	drive := ending(run, tune(8, "D5.2 Bb4.2 G4.2 D4.2 | D4.4 F4.3 A4.1 | C#5.4 E5.2 C#5.2 | A4.2 E4.2 C#4.3 E4.1"))
	peakWave := opening(storm, tune(8, "F5.3 D5.1 Bb4.2 F4.2 | A4.4 C5.3 D5.1 | E5.2 D5.2 C5.2 E5.2 | F5.3 E5.1 D5.4"))
	hush := opening(smoke, tune(8, "F4.4 D4.4 | E4.6 C4.2 | D4.2 F4.2 Bb4.4 | A4.3 G4.1 E4.2 C#4.2"))
	slash := opening(cut, tune(8, "A4.2 D5.2 F5.2 D5.2 | A4.4 -.2 D4.2 | F4.1 G4.1 Bb4.2 D5.2 F5.2 | E5.6 C#5.2"))
	rush := opening(run, tune(8, "G4.1 A4.1 Bb4.2 D5.3 Bb4.1 | F5.2 E5.2 D5.4 | Eb5.3 Bb4.1 G4.2 Eb4.2 | D4.2 F4.2 Bb4.4"))
	s := arrange(8, .125,
		section{cut, bow, box, "gallop", 1.1}, section{verse, bow, bow, "charge", 1},
		section{chorus, box, bow, "march", 1}, section{run, lowBow, bow, "gallop", 1},
		section{storm, bow, bow, "charge", 1.14}, section{smoke, lowBow, lowBow, "march", .93},
		section{cut, lowBow, bow, "march", 1}, section{turn, box, box, "gallop", 1},
		section{run, bow, box, "charge", 1}, section{storm, box, bow, "gallop", 1.08},
		section{smoke, pick, lowBow, "bare", .67}, section{verse, lowBow, pick, "offbeat", .85},
		section{haul, bow, box, "march", 1}, section{rush, bow, bow, "gallop", 1.06},
		section{slash, box, bow, "charge", 1}, section{chorus, bow, bow, "charge", 1.15},
		section{hush, box, bow, "march", .96}, section{turn, bow, lowBow, "gallop", 1.04},
		section{peakWave, bow, bow, "charge", 1.18}, section{drive, box, lowBow, "march", 1})
	s.play(4*64, storm.line, -12, .88, concertina, .28, .34)
	s.play(15*64, sailorChorus, -12, .9, cello, .36, .35)
	s.play(18*64, tune(8, "F4.4 Bb4.4 | A4.3 G4.1 F4.4 | G4.4 C5.4 | A4.4 F4.4 | Bb4.3 C5.1 D5.4 | C5.4 A4.4 | C#5.4 E5.4 | A4.4 F4.2 A4.2"), 0, .89, concertina, .3, .34)
	return s.master(.18)
}

func victory() (l, r []float64) {
	fan := strain{"D D G D/A D Bm G A", tune(8, `A4.4 A4.3 A4.1 | A4.2 D4.2 F#4.2 A4.2 |
		B4.2 C#5.2 D5.2 E5.2 | F#5.2 E5.1 D5.1 C#5.2 E5.2 |
		D5.4 A4.3 F#4.1 | B4.2 D5.2 F#5.4 | D5.2 B4.2 G4.2 D4.2 | E4.4 A4.4`)}
	home := strain{"D G A D Bm Em A D", tune(8, `F#4.3 G4.1 A4.2 D5.2 | B4.4 G4.2 D4.2 |
		E4.3 F#4.1 A4.2 C#5.2 | D5.4 A4.4 |
		B4.4 D5.3 B4.1 | G4.2 E4.2 B3.2 E4.2 | C#4.2 E4.2 A4.2 E4.2 | F#4.6 -.2`)}
	flags := strain{"G D Em A F#m Bm Em A", tune(8, `G4.4 B4.3 A4.1 | A4.2 D4.2 F#4.4 |
		E4.4 G4.3 F#4.1 | E4.2 A3.2 C#4.4 |
		F#4.2 A4.2 C#5.4 | D5.2 C#5.2 B4.4 | G4.3 F#4.1 E4.2 B3.2 | C#4.4 E4.2 G4.2`)}
	salute := opening(home, tune(8, "D5.3 A4.1 F#4.4 | G4.3 A4.1 B4.2 D5.2 | C#5.4 A4.3 E4.1 | F#4.4 D4.4"))
	s := arrange(8, .155,
		section{fan, box, box, "lift", 1}, section{home, bow, pick, "step", 1},
		section{flags, pick, lowBow, "roll", 1}, section{home, box, box, "offbeat", .97},
		section{fan, lowBow, pick, "roll", 1}, section{salute, pick, bow, "step", 1},
		section{flags, box, pick, "offbeat", 1})
	s.play(0, fan.line, 0, .92, fiddle, .35, -.33)
	s.drums(56*8-4, 1, "4567", "3456")
	return s.master(.22)
}

func lostShip() (l, r []float64) {
	lament := strain{"Dm F C C Dm G C Dm", tune(8, `A4.6 -.2 | C5.2 A4.2 F4.3 E4.1 |
		G4.6 -.2 | E4.2 C4.2 G3.4 |
		D4.3 F4.1 A4.4 | B4.2 D5.2 G4.4 | E4.3 G4.1 C4.2 E4.2 | D4.8`)}
	ebb := strain{"Dm Dm C C Dm Dm/C C Dm/Am", tune(8, `A4.5 -.2 A4.1 | A4.2 D4.2 F4.4 |
		G4.5 -.2 G4.1 | G4.2 C4.2 E4.4 |
		A4.6 -.2 | A4.2 B4.2 C5.2 D5.2 | C5.2 A4.2 G4.2 E4.2 | D4.4 E4.3 -.1`)}
	s := arrange(8, .31,
		section{chorus, lowBow, lowBow, "alone", 1.15}, section{lament, lowBow, lowBow, "drone", 1},
		section{verse, lowBow, lowBow, "alone", .94}, section{wind, lowBow, lowBow, "drone", .91},
		section{ebb, lowBow, lowBow, "alone", 1.03})
	return s.master(.4)
}

func treasure() (l, r []float64) {
	lock := strain{"Dm Eb A Dm Gm Dm A Dm", tune(6, `A4.2 D5.2 F5.2 | Eb5.4 D5.2 | C#5.2 E5.2 G5.2 | F5.6 |
		Bb4.2 D5.2 G5.2 | F5.4 D5.2 | E5.2 C#5.2 A4.2 | D5.6`)}
	rust := strain{"Gm Dm Bb F Eb Gm A A", tune(6, `D5.3 Bb4.1 G4.2 | A4.1 D5.1 F5.1 E5.1 D5.2 |
		F4.3 Bb4.1 D5.2 | C5.1 A4.1 F4.1 E4.1 F4.2 |
		G4.2 Bb4.2 Eb5.2 | D5.3 Bb4.1 G4.2 | A4.2 C#5.2 E5.2 | -.2 E5.1 D5.1 C#5.2`)}
	hinge := strain{"Dm A Dm Gm Eb Bb Gm A", tune(6, `F4.1 A4.1 D5.2 -.2 | E5.1 C#5.1 A4.2 -.2 |
		D5.2 A4.1 F4.1 D4.2 | Bb3.2 D4.2 G4.2 |
		Eb4.1 G4.1 Bb4.2 -.2 | D5.1 Bb4.1 F4.2 -.2 |
		G4.2 D5.1 C5.1 Bb4.2 | A4.3 C#5.1 E5.2`)}
	glint := strain{"Bb F Cm Gm Dm Eb A A", tune(6, `Bb4.4 D5.1 F5.1 | A5.2 F5.2 C5.2 |
		G5.3 Eb5.1 C5.2 | Bb4.4 D5.2 | A4.2 F4.1 E4.1 D4.2 |
		Eb4.3 G4.1 Bb4.2 | C#5.1 D5.1 E5.2 A4.2 | E4.2 A4.2 C#5.2`)}
	s := arrange(6, .235,
		section{lock, keys, keys, "stairs", 1}, section{rust, leftHand, keys, "shadow", 1},
		section{hinge, keys, keys, "mirror", 1}, section{glint, keys, leftHand, "stairs", 1},
		section{rust, keys, keys, "mirror", 1}, section{lock, leftHand, leftHand, "shadow", 1},
		section{glint, leftHand, keys, "mirror", 1}, section{hinge, keys, leftHand, "stairs", 1})
	return s.master(.4)
}
