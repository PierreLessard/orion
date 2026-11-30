package tools

import (
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
)

// Regular SINs start with 1–7 (by province of registration). 9 marks a
// temporary SIN (non-permanent residents). 0 and 8 aren't issued to people.
var sinRegularFirst = []int{1, 2, 3, 4, 5, 6, 7}

// NewSIN returns a Luhn-valid 9-digit Canadian SIN.
func NewSIN(r *rand.Rand, temporary bool) string {
	first := 9
	if !temporary {
		first = pick(r, sinRegularFirst)
	}
	var b strings.Builder
	b.WriteString(strconv.Itoa(first))
	for i := 0; i < 7; i++ {
		b.WriteString(strconv.Itoa(r.IntN(10)))
	}
	body := b.String()
	return body + strconv.Itoa(LuhnCheckDigit(body))
}

// ValidSIN checks length and the Luhn checksum (spaces and dashes ignored).
func ValidSIN(s string) bool {
	d := digitsOnly(s)
	return len(d) == 9 && len(strings.Join(strings.Fields(strings.ReplaceAll(s, "-", "")), "")) == 9 && Luhn(d)
}

// SINs generates count test SINs. format: 0 "123 456 782", 1 "123-456-782", 2 "123456782".
func SINs(countStr string, temporary bool, format int, seed uint64) (Result, error) {
	count := 5
	if s := strings.TrimSpace(countStr); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 {
			return Result{}, fmt.Errorf("count must be a positive number")
		}
		count = min(n, 10000)
	}
	r := rand.New(rand.NewPCG(seed, seed^0x51e5))
	out := make([]string, count)
	for i := range out {
		s := NewSIN(r, temporary)
		switch format {
		case 0:
			s = s[:3] + " " + s[3:6] + " " + s[6:]
		case 1:
			s = s[:3] + "-" + s[3:6] + "-" + s[6:]
		}
		out[i] = s
	}
	info := "regular (starts 1–7) · test data only · ctrl+r for new"
	if temporary {
		info = "temporary (starts with 9) · test data only · ctrl+r for new"
	}
	return Result{Out: strings.Join(out, "\n"), Info: info}, nil
}
