package clearsign

import (
	"fmt"
	"strings"
)

// Text renders a preview for a terminal or a hardware-wallet style screen.
func (p Preview) Text() string {
	var b strings.Builder
	icon := map[Level]string{Info: "i", Warn: "!", Danger: "!!"}
	for i, a := range p.Actions {
		if len(p.Actions) > 1 {
			fmt.Fprintf(&b, "%d. ", i+1)
		}
		b.WriteString(a.Title)
		if a.Verified {
			b.WriteString("  [described]")
		}
		b.WriteString("\n")
		width := 0
		for _, f := range a.Fields {
			if len(f.Label) > width {
				width = len(f.Label)
			}
		}
		for _, f := range a.Fields {
			fmt.Fprintf(&b, "   %-*s  %s\n", width, f.Label, f.Value)
		}
		for _, w := range a.Warnings {
			fmt.Fprintf(&b, "   [%s] %s\n", icon[w.Level], w.Text)
		}
		b.WriteString("\n")
	}
	if p.ChainID != "" {
		fmt.Fprintf(&b, "Network   %s\n", p.ChainID)
	}
	if p.Fee != "" {
		fmt.Fprintf(&b, "Max fee   %s", p.Fee)
		if p.GasLimit != "" {
			fmt.Fprintf(&b, " (gas limit %s)", p.GasLimit)
		}
		b.WriteString("\n")
	}
	if p.Memo != "" {
		fmt.Fprintf(&b, "Memo      %s\n", p.Memo)
	}
	for _, w := range p.Warnings {
		fmt.Fprintf(&b, "[%s] %s\n", icon[w.Level], w.Text)
	}
	return strings.TrimRight(b.String(), "\n") + "\n"
}
