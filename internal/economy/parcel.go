package economy

// A parcel travels under the seal of one ship and voyage. It takes one
// space in the hold, even when it contains precious metal. A captain can
// keep one seal under guard per hull.
type Parcel struct {
	Ship   string
	Voyage int
	Buyer  string
	Kind   string
	Stolen bool `json:",omitempty"`
}

const (
	Silver   = "silver bars"
	GoldBars = "gold bars"
	Wine     = "sealed wine"
)

func (p Parcel) Space() int {
	if p == (Parcel{}) {
		return 0
	}
	return 1
}

func (p Parcel) Valid() bool {
	return p.Ship != "" && p.Voyage >= 0 && p.Buyer != "" &&
		(p.Kind == Silver || p.Kind == GoldBars || p.Kind == Wine)
}

// MoveTo transfers custody, including the seal and provenance.
func (p *Parcel) MoveTo(dst *Parcel, room int) bool {
	if room < 1 || dst.Space() != 0 || p.Space() == 0 {
		return false
	}
	*dst, *p = *p, Parcel{}
	return true
}
