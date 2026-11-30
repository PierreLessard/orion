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

// SINs generates count regular and count temporary test SINs, shown side by side.
// format: 0 "123 456 782", 1 "123-456-782", 2 "123456782". ctrl+y copies the two lists one
// after the other.
func SINs(countStr string, format int, seed uint64) (Result, error) {
	count := 5
	if s := strings.TrimSpace(countStr); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 {
			return Result{}, fmt.Errorf("count must be a positive number")
		}
		count = min(n, 10000)
	}
	r := rand.New(rand.NewPCG(seed, seed^0x51e5))
	list := func(temporary bool) []string {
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
		return out
	}
	regular, temporary := list(false), list(true)

	const col = 16 // widest SIN is 11 characters
	var out strings.Builder
	out.WriteString(sectionStyle.Render(fmt.Sprintf("%-*s", col, "Regular")) + sectionStyle.Render("Temporary") + "\n")
	for i := range regular {
		fmt.Fprintf(&out, "%-*s%s\n", col, regular[i], temporary[i])
	}
	copyText := "Regular\n" + strings.Join(regular, "\n") + "\n\nTemporary\n" + strings.Join(temporary, "\n")
	return Result{
		Out:  strings.TrimSuffix(out.String(), "\n"),
		Info: "regular starts 1–7 · temporary starts 9 · test data only · ctrl+r for new",
		Copy: copyText,
	}, nil
}
