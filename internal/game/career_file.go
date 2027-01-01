package game

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"

	"pirate-wars/internal/economy"
)

// A career file is a marker, a checksum of all that follows, a one-line header
// and the compressed voyage. The header stays readable when the rest isn't, so
// the game can name a captain it can't load.

const (
	buildVersion = "0.3 (chart 3)"
	// Bump when a saved field changes meaning. A new field whose empty value
	// means "as before" needs no bump.
	// Format 12 keeps one record for each person. An older build would load it
	// and quietly lose every officer’s regard.
	saveFormat = 12

	careerMarker = "PIRATE WARS CAREER\n"
	maxSaveBytes = 64 << 20
)

type saveHeader struct {
	Format  int    `json:"format"`
	Chart   int    `json:"chart"`
	Build   string `json:"build"`
	Kind    string `json:"kind"`
	Captain string `json:"captain"`
	Date    string `json:"date"`
	Ship    string `json:"ship"`
	Gold    int    `json:"gold"`
	Saved   int64  `json:"saved"` // Seconds since 1970, to show.
	// Order sorts careers. It follows the clock, but never goes back with it.
	Order int64 `json:"order"`
}

func encodeCareer(h saveHeader, voyage []byte) ([]byte, error) {
	header, err := json.Marshal(h)
	if err != nil {
		return nil, err
	}
	var rest bytes.Buffer
	rest.Write(header)
	rest.WriteByte('\n')
	z, _ := gzip.NewWriterLevel(&rest, gzip.BestSpeed)
	if _, err := z.Write(voyage); err != nil {
		return nil, err
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	sum := sha256.Sum256(rest.Bytes())
	return append([]byte(careerMarker+hex.EncodeToString(sum[:])+"\n"), rest.Bytes()...), nil
}

// readHeader also describes damaged files as far as it can. ok means that the
// file is whole, not that this build can load it.
func readHeader(data []byte) (h saveHeader, ok bool) {
	if rest, found := bytes.CutPrefix(data, []byte(careerMarker)); found {
		sum, rest, _ := bytes.Cut(rest, []byte("\n"))
		header, _, _ := bytes.Cut(rest, []byte("\n"))
		want := sha256.Sum256(rest)
		parsed := json.Unmarshal(header, &h) == nil
		return h, parsed && string(sum) == hex.EncodeToString(want[:])
	}
	// Before format 3 a save was a binary checksum and plain JSON.
	if len(data) < sha256.Size || sha256.Sum256(data[sha256.Size:]) != [sha256.Size]byte(data[:sha256.Size]) {
		return h, false
	}
	var old struct {
		Version, Tick, Gold int
		Company             struct{ Captain string }
		Economy             struct{ TicksPerDay int }
	}
	if json.Unmarshal(data[sha256.Size:], &old) != nil {
		return h, false
	}
	if t := old.Economy.TicksPerDay; t != 0 && t != economy.TicksPerMonth {
		old.Version = -1 // A custom clock. No later build can read its deadlines.
	}
	return saveHeader{Format: 2, Chart: old.Version, Captain: old.Company.Captain, Gold: old.Gold,
		Date: careerDate(old.Tick).Full()}, true
}

func decodeCareer(data []byte) (voyageSave, error) {
	var s voyageSave
	h, ok := readHeader(data)
	if !ok {
		return s, errInvalidVoyage
	}
	if !canRead(h) {
		return s, errIncompatible
	}
	body := data
	if h.Format < 3 {
		body = data[sha256.Size:]
	} else {
		for range 3 { // The marker, checksum and header lines.
			_, body, _ = bytes.Cut(body, []byte("\n"))
		}
		z, err := gzip.NewReader(bytes.NewReader(body))
		if err != nil {
			return s, errInvalidVoyage
		}
		if body, err = io.ReadAll(io.LimitReader(z, maxSaveBytes)); err != nil {
			return s, errInvalidVoyage
		}
	}
	if json.Unmarshal(body, &s) != nil || h.Format < 4 && !s.readOldShips(body) {
		return s, errInvalidVoyage
	}
	// Format 5 keeps only the latest log entries. They cannot reconstruct service.
	if h.Format >= 5 && s.Progress == nil {
		return s, errInvalidVoyage
	}
	if h.Format < 8 {
		s.migrateStanding()
	}
	if h.Format < 9 {
		s.migrateLetters()
	}
	if h.Format < 12 && !s.readOldPeople(body) {
		return s, errInvalidVoyage
	}
	return s, nil
}
