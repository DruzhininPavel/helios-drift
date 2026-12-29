package lang

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// TestUiScreensAreTranslated guards the mistake that shipped in v1.14-2: the
// new screens were written in English and the Russian map never got them, so a
// Russian player saw "HOW TO PLAY" and an English handbook.
func TestUiScreensAreTranslated(t *testing.T) {
	Set("ru")
	defer Set("en")
	want := []string{
		"HOW TO PLAY", "HANDBOOK", "FLIGHT CONTROLS", "YAW LEFT / RIGHT",
		"MAIN MENU", "RESUME", "DOCKING", "FIGHTING", "TRAVEL",
		"SPEED MUST BE UNDER 85% OR YOU HIT",
		"BUY WHERE IT IS CHEAP, SELL WHERE IT IS DEAR.",
		"C OPENS THE GALACTIC CHART.",
	}
	for _, s := range want {
		if T(s) == s || strings.Contains(T(s), "  ") {
			t.Errorf("%q is not translated: %q", s, T(s))
		}
	}
}

// TestHintsKeepTheirTail: a hint that ends with ESC BACK in English must still
// say НАЗАД in Russian. Trimming a line to fit the bar once dropped the word.
func TestHintsKeepTheirTail(t *testing.T) {
	Set("ru")
	defer Set("en")
	for k, v := range ru {
		if strings.Contains(k, "ESC BACK") && !strings.Contains(v, "НАЗАД") {
			t.Errorf("%q -> %q lost BACK", k, v)
		}
	}
	for _, k := range []string{"GALAXY", "GALACTIC CHART"} {
		if T(k) == k {
			t.Errorf("%q is not translated, and screens compose it with a number", k)
		}
	}
}

// TestEveryKeyUsedInCodeHasAnEntry: the hand-written lists above only cover the
// screens somebody remembered. This walks the sources for lang.T("...") and asks
// the map about every one of them, which is how "HOLD" on the market header and
// "CONTRACT" in the journal were found sitting in English.
func TestEveryKeyUsedInCodeHasAnEntry(t *testing.T) {
	dirs := []string{"../game", "../ui", "../bot"}
	re := regexp.MustCompile(`lang\.T\("((?:[^"\\]|\\.)*)"\)`)
	seen := map[string]bool{}
	var missing []string
	for _, d := range dirs {
		files, err := filepath.Glob(filepath.Join(d, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			src, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			for _, m := range re.FindAllStringSubmatch(string(src), -1) {
				key := m[1]
				if seen[key] {
					continue
				}
				seen[key] = true
				if _, ok := ru[key]; !ok {
					missing = append(missing, key+" ("+filepath.Base(f)+")")
				}
			}
		}
	}
	if len(seen) < 50 {
		t.Fatalf("the scan found only %d keys; the pattern is wrong", len(seen))
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("%d keys used in code have no Russian entry:\n%s", len(missing), strings.Join(missing, "\n"))
	}
}
