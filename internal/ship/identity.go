package ship

import (
	"strconv"
	"strings"
)

// Counter is the last number issued, including ships no longer afloat.
type Counter uint64

func (c *Counter) Next() string {
	(*c)++
	return "ship-" + strconv.FormatUint(uint64(*c), 10)
}

func (c Counter) Issued(id string) bool {
	digits, ok := strings.CutPrefix(id, "ship-")
	if !ok || digits == "" || digits[0] == '0' {
		return false
	}
	n, err := strconv.ParseUint(digits, 10, 64)
	return err == nil && n > 0 && n <= uint64(c)
}
