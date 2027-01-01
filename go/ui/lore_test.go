package ui

import (
	"strings"
	"testing"

	"heliosdrift/game"
	"heliosdrift/lang"
	"heliosdrift/render"
)

// The station desk has a handbook row and its last page is the archive: what
// the pilot has read can be opened again from there.
func TestArchiveIsReachableAndOpensDocuments(t *testing.T) {
	lang.Set("ru")
	defer lang.Set("ru")
	g := game.New()
	g.NewGame("ARC")
	g.Cmd.Flags["INTRO_SEEN"] = true
	g.Cmd.LoreSeen = map[string]bool{"license": true, "pilot_debt": true}
	g.Screen = "launch"

	idx := -1
	for i, it := range menuItems() {
		if it == "HANDBOOK" {
			idx = i
		}
	}
	if idx < 0 {
		t.Fatal("the station menu has no HANDBOOK row")
	}
	S.Menu = idx
	Key("Enter")
	if g.Screen != "help" {
		t.Fatalf("HANDBOOK opened %q", g.Screen)
	}

	// the archive is the page after the topics
	S.Help = helpArchivePage()
	fb := render.NewFB(320, 224)
	Draw(fb, 1.0/60)
	if S.Archive < 0 || S.Archive >= 3 {
		t.Fatalf("archive cursor %d", S.Archive)
	}
	Key("ArrowDown")
	if S.Archive != 1 {
		t.Fatalf("archive cursor %d after down, want 1", S.Archive)
	}
	Key("Enter")
	if g.Screen != "lore" {
		t.Fatalf("Enter on an archive row opened %q", g.Screen)
	}
	if g.LoreTitle() == "" {
		t.Fatal("an open document has no heading")
	}
	Draw(fb, 1.0/60)
	Key("Escape")
	if g.Screen != "help" || S.Help != helpArchivePage() {
		t.Fatalf("closing the document went to %q page %d", g.Screen, S.Help)
	}
	// and the handbook closes back to the station
	Key("Escape")
	if g.Screen != "launch" {
		t.Fatalf("closing the handbook went to %q", g.Screen)
	}
}

// Hints on the archive and on a document fit the footer in both languages.
func TestArchiveHintsFit(t *testing.T) {
	for _, l := range []string{"ru", "en"} {
		lang.Set(l)
		render.Translate = lang.TranslateLine
		fb := render.NewFB(320, 224)
		g := game.New()
		g.NewGame("HINT")
		g.State = "docked"
		g.Cmd.Flags["INTRO_SEEN"] = true
		g.Cmd.LoreSeen = map[string]bool{"license": true}
		check := func(what string) {
			if w := render.TextWidth(lang.TranslateLine(Hint), 1); w > 314 {
				t.Errorf("%s (%s): hint %q is %d px", what, l, Hint, w)
			}
		}
		g.Screen = "help"
		S.Help = helpArchivePage()
		Draw(fb, 1.0/60)
		check("archive")
		Key("Enter")
		if g.Screen != "lore" {
			t.Fatalf("archive row did not open a document (%s)", l)
		}
		Draw(fb, 1.0/60)
		check("document")
		Key("Escape")
		// an empty archive says so and still fits
		g.Cmd.Flags = map[string]bool{}
		g.Cmd.LoreSeen = map[string]bool{}
		S.Help = helpArchivePage()
		Draw(fb, 1.0/60)
		check("empty archive")
		if !strings.Contains(strings.ToUpper(Hint), "BACK") && !strings.Contains(Hint, "НАЗАД") {
			t.Errorf("empty archive hint %q", Hint)
		}
	}
	render.Translate = nil
	lang.Set("ru")
}
