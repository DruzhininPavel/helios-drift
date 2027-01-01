package ui

import (
	"strings"
	"testing"

	"heliosdrift/game"
	"heliosdrift/lang"
	"heliosdrift/render"
)

// handPlaceholders lists the {NAME} placeholders in a handbook line.
func handPlaceholders(s string) []string {
	var out []string
	for {
		i := strings.IndexByte(s, '{')
		if i < 0 {
			return out
		}
		j := strings.IndexByte(s[i:], '}')
		if j < 0 {
			return out
		}
		out = append(out, s[i:i+j+1])
		s = s[i+j+1:]
	}
}

// Every line of the handbook must exist in both languages, be capitals and be
// drawable, and every placeholder must be one the book knows how to fill -
// otherwise the pilot sees {DOCKING} on screen or an English half-line.
func TestHandbookIsTranslated(t *testing.T) {
	lang.Set("ru")
	defer lang.Set("ru")
	for _, p := range helpPages {
		if lang.T(p.Title) == p.Title {
			t.Errorf("page %q has no Russian title", p.Title)
		}
		texts := append([]string{}, p.Lines...)
		for _, c := range p.Cols {
			texts = append(texts, c[1])
		}
		for _, ln := range texts {
			if ln == "" {
				continue
			}
			tr := lang.T(ln)
			if tr == ln {
				t.Errorf("%s: %q has no Russian", p.Title, ln)
				continue
			}
			if strings.ToUpper(ln) != ln || strings.ToUpper(tr) != tr {
				t.Errorf("%s: %q / %q are not capitals", p.Title, ln, tr)
			}
			if w := render.TextWidth(tr, 1); w > 44*6 {
				t.Errorf("%s: %q is %d px wide, the page wraps at 44 glyphs", p.Title, tr, w)
			}
			for _, ph := range append(handPlaceholders(ln), handPlaceholders(tr)...) {
				if _, ok := helpKeys[ph]; !ok {
					t.Errorf("%s: placeholder %s in %q is unknown", p.Title, ph, ln)
				}
			}
			// after the substitution nothing may be left in braces
			if got := helpText(ln); strings.ContainsAny(got, "{}") {
				t.Errorf("%s: %q still has braces: %q", p.Title, ln, got)
			}
		}
	}
}

// The handbook paints key names and named screens yellow: those are the words
// the eye has to catch. Check the words the pages rely on.
func TestHandbookHighlightsTheKeys(t *testing.T) {
	lang.Set("ru")
	defer lang.Set("ru")
	for _, w := range []string{"TAB", "ENTER", "ESC", "F5", "F7", "ЖУРНАЛ"} {
		if !helpHighlight(w) {
			t.Errorf("%q is not highlighted", w)
		}
	}
	for _, w := range []string{"СТАНЦИЯ", "85%", "ЛАЗЕРАМИ.", "—"} {
		if helpHighlight(w) {
			t.Errorf("%q is highlighted as a key", w)
		}
	}
	// the pilot's own key: whatever Fire is bound to must light up too
	if k := strings.Trim(helpText("{FIRE}"), ".,:;!?()"); !helpHighlight(k) {
		t.Errorf("the key in front of {FIRE}, %q, is not highlighted", k)
	}
}

// Board rows say their glue in Russian: TranslateLine used to stop at the cargo
// name and leave the tail of the row in English ("IN LAVE 698 CR 8 DAYS").
func TestContractRowsSpeakRussian(t *testing.T) {
	lang.Set("ru")
	defer lang.Set("ru")
	g := game.New()
	g.NewGame("ROW")
	cases := []game.Contract{
		{Kind: game.ContractCourier, Good: 0, Qty: 4, Pay: 1200, Due: 65},
		{Kind: game.ContractSmuggle, Good: 2, Qty: 3, Pay: 2400, Due: 65},
		{Kind: game.ContractPassenger, Qty: 5, Pay: 1500, Due: 65},
		{Kind: game.ContractMail, Qty: 3, Pay: 900, Due: 65},
		{Kind: game.ContractBounty, Qty: 3, Pay: 1800, Due: 65},
	}
	for _, c := range cases {
		row := contractRowLabel(g.ContractLabel(c))
		for _, bad := range []string{" TO ", " IN ", " DAYS", "COURIER", "SMUGGLE", "BOUNTY ", "MAIL ", "PASSENGERS"} {
			if strings.Contains(row, bad) {
				t.Errorf("%s row still says %q: %q", c.Kind, bad, row)
			}
		}
	}
}

// Every board contract says what it pays in the briefing, not only in the row:
// the private order had a pay line and the rest did not.
func TestEveryContractBriefingHasPay(t *testing.T) {
	lang.Set("ru")
	defer lang.Set("ru")
	g := game.New()
	g.NewGame("PAY")
	cases := []game.Contract{
		{Kind: game.ContractCourier, Good: 0, Qty: 4, Pay: 1200, Due: 60},
		{Kind: game.ContractSmuggle, Good: 2, Qty: 3, Pay: 2400, Due: 60},
		{Kind: game.ContractPassenger, Qty: 5, Pay: 1500, Due: 60},
		{Kind: game.ContractMail, Qty: 3, Pay: 900, Due: 60},
		{Kind: game.ContractBounty, Qty: 3, Pay: 1800, Due: 60},
	}
	for _, c := range cases {
		lines := contractWhat(c)
		joined := strings.Join(lines, " | ")
		if !strings.Contains(joined, lang.T("PAYS")) {
			t.Errorf("%s: the briefing has no pay line: %q", c.Kind, joined)
		}
		if !strings.Contains(joined, itoa(c.Pay)) {
			t.Errorf("%s: the pay line does not name %d: %q", c.Kind, c.Pay, joined)
		}
	}
}
