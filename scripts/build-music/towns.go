package main

import "strings"

// French ports: a minuet. The right hand leaves the tune to the strings
// for the middle eight, then picks it up a little higher.
func frenchTown() (l, r []float64) {
	square := strain{"F C Dm Am Bb F Gm/C F", tune(6, `
		A4.2 C5.1 Bb4.1 A4.1 G4.1 | E4.3 G4.1 C5.2 |
		F5.2 E5.1 D5.1 C5.1 D5.1 | E5.4 -.2 |
		D5.2 F5.1 E5.1 D5.1 C5.1 | A4.3 G4.1 F4.2 |
		G4.1 A4.1 Bb4.1 G4.1 E4.2 | F4.4 -.1 C4.1`)}
	garden := strain{"Dm Am Bb F Gm Dm G C", tune(6, `
		F4.3 E4.1 F4.1 A4.1 | C5.2 B4.1 C5.1 E5.2 |
		D5.3 C5.1 Bb4.1 A4.1 | C5.2 A4.2 -.2 |
		Bb4.3 A4.1 Bb4.1 D5.1 | F5.2 E5.1 D5.1 A4.2 |
		B4.1 C5.1 D5.2 G4.2 | E4.4 G4.2`)}
	high := opening(square, tune(6, `
		C5.3 A4.1 C5.1 F5.1 | G5.2 E5.2 C5.2 |
		A4.1 D5.1 F5.1 E5.1 D5.2 | C5.4 A4.2`))
	score := []section{
		{square, keys, bow, "shadow", 1},
		{garden, bow, lowBow, "stairs", .95},
		{high, keys, keys, "mirror", 1},
		{garden, lowBow, keys, "shadow", .9},
		{square, bow, keys, "stairs", 1},
	}
	s := arrange(6, .27, score...)
	for i, sec := range score {
		for j, name := range strings.Fields(sec.music.chords) {
			first, _, _ := strings.Cut(name, "/")
			root, _ := chord(first)
			s.note(float64((8*i+j)*6), root, 5, bass, .68*sec.level, 0)
		}
	}
	return s.master(.24)
}

// English ports: a dotted fiddle tune with a whistle answering across the quay.
func englishTown() (l, r []float64) {
	quay := strain{"G C G D Em C Am/D G", tune(8, `
		B4.3 A4.1 G4.2 D4.2 | E4.3 G4.1 A4.2 G4.2 |
		B4.2 D5.3 B4.1 A4.1 G4.1 | A4.5 -.1 D4.2 |
		G4.3 F#4.1 E4.2 B4.2 | C5.3 B4.1 A4.2 G4.2 |
		E4.2 A4.2 F#4.3 A4.1 | G4.6 -.2`)}
	green := strain{"D G Bm Em C G A D", tune(8, `
		F#4.2 A4.2 D5.2 -.1 E5.1 | D5.2 B4.2 G4.4 |
		F#4.2 B4.2 D5.2 -.1 F#5.1 | E5.2 B4.2 G4.4 |
		E4.2 G4.2 C5.3 B4.1 | B4.2 A4.1 G4.1 D4.4 |
		E4.3 F#4.1 G4.2 C#4.2 | D4.4 -.2 A4.2`)}
	home := ending(quay, tune(8, `
		B4.3 C5.1 B4.2 G4.2 | E5.3 D5.1 C5.2 G4.2 |
		A4.2 C5.2 A4.1 G4.1 F#4.2 | G4.4 -.2 D4.2`))
	s := arrange(8, .195,
		section{quay, bow, pick, "offbeat", 1},
		section{green, mando, bow, "roll", .94},
		section{home, bow, pipe, "offbeat", 1},
		section{green, lowBow, pick, "bare", .98},
		section{quay, pipe, bow, "roll", 1})
	return s.master(.19)
}

// Dutch ports: a concertina over alternating bass notes. The mandolin
// echoes the short phrases before the longer line on the canal.
func dutchTown() (l, r []float64) {
	bridge := strain{"C G Am Em F C Dm/G C", tune(8, `
		-.1 E4.1 G4.2 C5.2 E4.2 | -.1 D4.1 G4.2 B4.4 |
		-.1 C4.1 E4.2 A4.2 C5.2 | B4.2 G4.2 E4.3 -.1 |
		F4.2 A4.1 C5.1 F5.2 E5.2 | E5.2 C5.1 B4.1 G4.4 |
		A4.1 G4.1 F4.2 D4.2 B3.2 | C4.5 -.1 G3.2`)}
	canal := strain{"Am Dm G C F G E Am", tune(8, `
		E4.4 C5.3 B4.1 | A4.4 F4.2 A4.2 |
		D5.4 B4.3 A4.1 | G4.4 E4.2 G4.2 |
		C5.4 A4.3 G4.1 | F4.2 D4.2 B3.2 D4.2 |
		E4.2 G#4.1 B4.1 E5.2 D5.2 | C5.4 B4.2 A4.2`)}
	bells := opening(bridge, tune(8, `
		E5.2 -.1 C5.1 G4.2 E4.2 | D5.2 -.1 B4.1 G4.4 |
		C5.2 -.1 A4.1 E4.2 C4.2 | B3.2 E4.2 G4.4`))
	s := arrange(8, .215,
		section{bridge, box, mando, "offbeat", 1},
		section{canal, lowBow, box, "swell", 1},
		section{bells, mando, keys, "offbeat", .95},
		section{canal, bow, lowBow, "roll", .92},
		section{bridge, mando, box, "offbeat", 1})
	return s.master(.2)
}

// Spanish ports: guitar and mandolin trade a three-three-two figure.
// The middle strain opens out into the relative major.
func spanishTown() (l, r []float64) {
	arcade := strain{"Am G F E Dm Am E Am", tune(8, `
		A4.3 E5.3 C5.2 | B4.1 C5.1 B4.1 G4.3 D4.2 |
		F4.3 C5.3 A4.2 | G#4.1 A4.1 G#4.1 E4.3 -.2 |
		A4.3 F5.2 E5.1 D5.2 | C5.3 A4.2 G4.1 E4.2 |
		F4.1 E4.1 D4.1 B3.3 G#3.2 | A3.5 -.1 E4.2`)}
	sun := strain{"C G Am Em F C Dm E", tune(8, `
		E4.1 G4.1 C5.4 G4.2 | D5.1 C5.1 B4.4 G4.2 |
		E4.1 A4.1 C5.4 E5.2 | B4.6 -.2 |
		C5.1 D5.1 E5.1 F5.3 A4.2 | G4.1 A4.1 B4.1 C5.3 E4.2 |
		F4.3 A4.1 D5.2 C5.2 | B4.3 G#4.3 E4.2`)}
	turn := ending(arcade, tune(8, `
		F4.1 E4.1 F4.1 A4.3 D5.2 | E5.1 D5.1 C5.1 A4.3 E4.2 |
		B4.3 G#4.1 E4.1 F4.1 E4.2 | A4.5 -.3`))
	s := arrange(8, .205,
		section{arcade, pick, mando, "bare", 1},
		section{sun, bow, pick, "roll", .94},
		section{turn, mando, pick, "bare", 1},
		section{sun, pick, lowBow, "swell", 1},
		section{arcade, pick, bow, "bare", .98})
	for _, start := range []int{0, 2, 4} {
		for i, name := range strings.Fields(arcade.chords) {
			at := float64(start*64 + i*8)
			s.strum(at+3, name, 2, .18, .45)
			if i != 7 {
				s.strum(at+6, name, 1, .13, .45)
			}
		}
	}
	return s.master(.18)
}

// Pirate ports: a slow six with a low, lopsided call. Save the footfalls
// for the return so the first few bars leave room for the water.
func pirateTown() (l, r []float64) {
	wharf := strain{"Dm C G Dm F C G/A Dm", tune(6, `
		D4.1 -.1 A4.1 F4.3 | E4.2 G4.1 C4.3 |
		B3.1 -.1 D4.1 G4.2 B4.1 | A4.4 -.2 |
		C5.1 -.1 A4.1 F4.3 | G4.2 E4.1 C4.2 E4.1 |
		D4.2 B3.1 C#4.2 E4.1 | D4.4 -.1 A3.1`)}
	lantern := strain{"F Am Gm Dm Bb F Gm A", tune(6, `
		A4.3 C5.2 D5.1 | E5.2 C5.1 A4.3 |
		Bb4.3 G4.2 A4.1 | F4.2 E4.1 D4.3 |
		D5.3 C5.2 Bb4.1 | A4.1 G4.1 F4.1 C4.3 |
		D4.2 G4.1 Bb4.2 G4.1 | E4.4 C#4.2`)}
	reply := opening(wharf, tune(6, `
		A4.2 F4.1 D4.2 F4.1 | G4.1 E4.1 C4.1 G3.3 |
		B3.2 D4.1 G4.2 A4.1 | F4.3 D4.3`))
	s := arrange(6, .215,
		section{wharf, lowBow, box, "skip", 1},
		section{lantern, mando, bow, "skip", .95},
		section{reply, box, lowBow, "feet", .96},
		section{lantern, bow, pick, "skip", 1},
		section{wharf, box, bow, "feet", .95},
		section{reply, pick, lowBow, "skip", 1})
	return s.master(.23)
}
