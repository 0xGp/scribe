package clearsign

import (
	"fmt"
	"math/big"
	"regexp"
	"strings"
)

// Denom describes how to show a coin denomination to a person.
type Denom struct {
	Symbol   string // e.g. "GNOT"
	Decimals int    // base units per display unit = 10^Decimals
}

// KnownDenoms holds the denominations shown in display units.
// ugnot is the native coin: 1 GNOT = 1,000,000 ugnot.
var KnownDenoms = map[string]Denom{
	"ugnot": {Symbol: "GNOT", Decimals: 6},
}

var coinRe = regexp.MustCompile(`^(\d+)([a-zA-Z/][a-zA-Z0-9/:._-]*)$`)

// FormatCoins turns an amino coins string such as "1500000ugnot,3foo" into
// "1.5 GNOT, 3 foo". An empty string becomes "nothing".
// Strings that do not parse are returned unchanged, so nothing is hidden.
func FormatCoins(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "nothing"
	}
	var out []string
	for _, part := range strings.Split(s, ",") {
		m := coinRe.FindStringSubmatch(strings.TrimSpace(part))
		if m == nil {
			return s
		}
		if d, ok := KnownDenoms[m[2]]; ok {
			out = append(out, FormatUnits(m[1], d.Decimals)+" "+d.Symbol)
		} else {
			out = append(out, m[1]+" "+m[2])
		}
	}
	return strings.Join(out, ", ")
}

// CoinsEmpty reports whether a coins string moves no value.
func CoinsEmpty(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return true
	}
	for _, part := range strings.Split(s, ",") {
		m := coinRe.FindStringSubmatch(strings.TrimSpace(part))
		if m == nil || strings.Trim(m[1], "0") != "" {
			return false
		}
	}
	return true
}

// FormatUnits shows an integer amount of base units with the given number of
// decimals, e.g. ("15000000", 4) → "1,500". Grouping uses commas; trailing
// zero decimals are dropped. Non-numbers are returned unchanged.
func FormatUnits(raw string, decimals int) string {
	n, ok := new(big.Int).SetString(strings.TrimSpace(raw), 10)
	if !ok {
		return raw
	}
	neg := n.Sign() < 0
	n.Abs(n)
	s := n.String()
	if decimals > 0 {
		if len(s) <= decimals {
			s = strings.Repeat("0", decimals-len(s)+1) + s
		}
		whole, frac := s[:len(s)-decimals], strings.TrimRight(s[len(s)-decimals:], "0")
		s = group(whole)
		if frac != "" {
			s += "." + frac
		}
	} else {
		s = group(s)
	}
	if neg {
		s = "-" + s
	}
	return s
}

func group(s string) string {
	if len(s) <= 3 {
		return s
	}
	var b strings.Builder
	pre := len(s) % 3
	if pre > 0 {
		b.WriteString(s[:pre])
	}
	for i := pre; i < len(s); i += 3 {
		if b.Len() > 0 {
			b.WriteByte(',')
		}
		b.WriteString(s[i : i+3])
	}
	return b.String()
}

// isHuge reports whether an integer argument is so large it is effectively
// unlimited (at least 2^62), the classic "infinite approval" pattern.
func isHuge(raw string) bool {
	n, ok := new(big.Int).SetString(raw, 10)
	if !ok {
		return false
	}
	return n.Cmp(new(big.Int).Lsh(big.NewInt(1), 62)) >= 0
}

func plural(n int, word string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", word)
	}
	return fmt.Sprintf("%d %ss", n, word)
}
