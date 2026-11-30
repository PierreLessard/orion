package tools

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var symExprRe = regexp.MustCompile(`^[ugoa]*[+\-=][rwxXst]*(?:[+\-=][rwxXst]*)*$`)

// ParseMode reads octal ("755", "0644", "4755"), ls-style ("-rwxr-xr-x",
// "rwsr-xr-x") or symbolic expressions ("u+x,go-w", "a=r") applied to base.
func ParseMode(s string, base uint32) (uint32, string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, "", fmt.Errorf("empty")
	}
	if allDigits(s) {
		v, err := strconv.ParseUint(s, 8, 32)
		if err != nil || v > 0o7777 {
			return 0, "", fmt.Errorf("octal modes use digits 0-7, up to 4 digits")
		}
		return uint32(v), "octal", nil
	}
	ls := s
	if len(ls) == 10 {
		ls = ls[1:]
	}
	if len(ls) == 9 && regexp.MustCompile(`^[r-][w-][xsS-][r-][w-][xsS-][r-][w-][xtT-]$`).MatchString(ls) {
		var m uint32
		bits := []uint32{0o400, 0o200, 0o100, 0o40, 0o20, 0o10, 0o4, 0o2, 0o1}
		for i, c := range ls {
			switch c {
			case 'r', 'w', 'x':
				m |= bits[i]
			case 's':
				m |= bits[i]
				m |= map[int]uint32{2: 0o4000, 5: 0o2000}[i]
			case 'S':
				m |= map[int]uint32{2: 0o4000, 5: 0o2000}[i]
			case 't':
				m |= bits[i] | 0o1000
			case 'T':
				m |= 0o1000
			}
		}
		return m, "symbolic", nil
	}
	m := base
	for _, clause := range strings.Split(s, ",") {
		if !symExprRe.MatchString(clause) {
			return 0, "", fmt.Errorf("can't read %q: use 755, rwxr-xr-x or u+x,go-w", clause)
		}
		i := 0
		who := ""
		for i < len(clause) && strings.ContainsRune("ugoa", rune(clause[i])) {
			who += string(clause[i])
			i++
		}
		if who == "" || strings.Contains(who, "a") {
			who = "ugo"
		}
		for i < len(clause) {
			op := clause[i]
			i++
			j := i
			for j < len(clause) && !strings.ContainsRune("+-=", rune(clause[j])) {
				j++
			}
			perms := clause[i:j]
			i = j
			var mask uint32
			for _, w := range who {
				shift := map[rune]uint{'u': 6, 'g': 3, 'o': 0}[w]
				for _, p := range perms {
					switch p {
					case 'r':
						mask |= 4 << shift
					case 'w':
						mask |= 2 << shift
					case 'x':
						mask |= 1 << shift
					case 'X':
						if m&0o111 != 0 {
							mask |= 1 << shift
						}
					case 's':
						if w == 'u' {
							mask |= 0o4000
						} else if w == 'g' {
							mask |= 0o2000
						}
					case 't':
						mask |= 0o1000
					}
				}
			}
			switch op {
			case '+':
				m |= mask
			case '-':
				m &^= mask
			case '=':
				var clear uint32
				for _, w := range who {
					clear |= map[rune]uint32{'u': 0o4700, 'g': 0o2070, 'o': 0o1007}[w]
				}
				m = m&^clear | mask
			}
		}
	}
	return m, fmt.Sprintf("applied to %04o", base), nil
}

// ModeString renders rwxr-xr-x with setuid/setgid/sticky.
func ModeString(m uint32) string {
	b := []byte("rwxrwxrwx")
	for i := 0; i < 9; i++ {
		if m&(1<<(8-i)) == 0 {
			b[i] = '-'
		}
	}
	special := func(pos int, bit uint32, set, unset byte) {
		if m&bit != 0 {
			if b[pos] == 'x' {
				b[pos] = set
			} else {
				b[pos] = unset
			}
		}
	}
	special(2, 0o4000, 's', 'S')
	special(5, 0o2000, 's', 'S')
	special(8, 0o1000, 't', 'T')
	return string(b)
}

func symbolicAssign(m uint32) string {
	var parts []string
	for i, who := range []string{"u", "g", "o"} {
		shift := uint(6 - 3*i)
		p := ""
		if m&(4<<shift) != 0 {
			p += "r"
		}
		if m&(2<<shift) != 0 {
			p += "w"
		}
		if m&(1<<shift) != 0 {
			p += "x"
		}
		if (who == "u" && m&0o4000 != 0) || (who == "g" && m&0o2000 != 0) {
			p += "s"
		}
		if who == "o" && m&0o1000 != 0 {
			p += "t"
		}
		parts = append(parts, who+"="+p)
	}
	return strings.Join(parts, ",")
}

// Chmod implements the chmod calculator.
func Chmod(in string, baseOpt int) (Result, error) {
	if strings.TrimSpace(in) == "" {
		return Result{Info: "e.g. 755, rwxr-x---, u+x,go-w"}, nil
	}
	base := []uint32{0o644, 0o755, 0o000}[baseOpt]
	m, how, err := ParseMode(in, base)
	if err != nil {
		return Result{}, err
	}
	oct := fmt.Sprintf("%03o", m&0o777)
	if m&0o7000 != 0 {
		oct = fmt.Sprintf("%04o", m)
	}
	var b strings.Builder
	row := func(k, v string) { b.WriteString(dimLabel(k, 9) + v + "\n") }
	row("octal", oct)
	row("symbolic", ModeString(m))
	row("ls", "-"+ModeString(m))
	b.WriteString("\n")
	b.WriteString(dimStyle.Render("           read  write  exec") + "\n")
	for i, who := range []string{"owner", "group", "other"} {
		shift := uint(6 - 3*i)
		cell := func(bit uint32) string {
			if m&(bit<<shift) != 0 {
				return insStyle.Render("  ✓  ")
			}
			return dimStyle.Render("  ·  ")
		}
		b.WriteString(dimLabel(who, 9) + cell(4) + "  " + cell(2) + "  " + cell(1) + "\n")
	}
	var special []string
	if m&0o4000 != 0 {
		special = append(special, "setuid")
	}
	if m&0o2000 != 0 {
		special = append(special, "setgid")
	}
	if m&0o1000 != 0 {
		special = append(special, "sticky")
	}
	if len(special) > 0 {
		row("special", strings.Join(special, ", "))
	}
	b.WriteString("\n")
	row("command", "chmod "+oct+" file")
	row("", "chmod "+symbolicAssign(m)+" file")
	row("umask", fmt.Sprintf("%03o  (gives this mode for new dirs)", 0o777&^(m&0o777)))
	return Result{Out: strings.TrimRight(b.String(), "\n"), Info: how, Copy: oct}, nil
}
