package game

import (
	"strings"
	"testing"

	"heliosdrift/lang"
)

// Every document the archive can show must exist in both languages, be capitals
// and be drawable: the same promise dialogue_text_test.go makes for dialogue.
func TestLoreTextIsComplete(t *testing.T) {
	lang.Set("ru")
	defer lang.Set("ru")
	if len(lorePages) < 10 {
		t.Fatalf("only %d documents in the archive", len(lorePages))
	}
	for _, p := range lorePages {
		if lang.T(p.Title) == p.Title {
			t.Errorf("%s: title %q has no Russian", p.ID, p.Title)
		}
		if len(p.Lines) == 0 {
			t.Errorf("%s: no text", p.ID)
		}
		if p.When == nil {
			t.Errorf("%s: never offered at a docking", p.ID)
		}
		for _, s := range p.Lines {
			if lang.T(s) == s {
				t.Errorf("%s: %q has no Russian", p.ID, s)
			}
			if strings.ToUpper(s) != s {
				t.Errorf("%s: %q is not capitals", p.ID, s)
			}
		}
	}
}

// A document is offered once, at a docking, and the next one waits for the next
// docking.
func TestLoreIsOfferedOnce(t *testing.T) {
	g := New()
	g.NewGame("LORE")
	if g.State != "docked" {
		t.Fatalf("new game is %q, not docked", g.State)
	}
	if g.Cmd.Docks != 1 {
		t.Fatalf("a new commander has docked %d times", g.Cmd.Docks)
	}
	// the prologue has not opened yet: nothing is offered while the pilot is
	// still being told who he is
	g.Screen = "launch"
	if g.Cmd.Flags["INTRO_SEEN"] {
		t.Fatal("a new commander already read the prologue")
	}
	g.Cmd.Flags["INTRO_SEEN"] = true
	if !g.MaybeShowLore() {
		t.Fatal("no document was offered at the first docking")
	}
	first := g.LorePage
	if g.Screen != "lore" {
		t.Fatalf("screen %q after opening a document", g.Screen)
	}
	if !g.Cmd.LoreSeen[first] {
		t.Fatalf("%s was shown but not recorded", first)
	}
	g.EndLore()
	if g.Screen != "launch" {
		t.Fatalf("closing a document lands on %q, want launch", g.Screen)
	}
	// shown once: the same document is not offered again
	g.MaybeShowLore()
	if g.LorePage == first {
		t.Fatalf("%s was offered twice", first)
	}
	// and nothing is offered while the screen is taken by something else
	g.EndLore()
	g.Screen = "talk"
	if g.MaybeShowLore() {
		t.Fatal("a document opened over a conversation")
	}
}

// The first document after the prologue is offered as soon as the prologue ends.
func TestLoreFollowsThePrologue(t *testing.T) {
	g := New()
	g.NewGame("LORE")
	// the prologue marks itself seen on its last screen
	g.Cmd.Flags["INTRO_OPEN"] = true
	g.StartIntro()
	if g.Screen != "talk" {
		t.Fatalf("StartIntro left screen %q", g.Screen)
	}
	chooseText(t, g, "CONTINUE")
	chooseText(t, g, "CONTINUE")
	chooseText(t, g, "ENTER THE STATION")
	if !g.Cmd.Flags["INTRO_SEEN"] {
		t.Fatal("the prologue did not finish")
	}
	if g.Screen != "lore" {
		t.Fatalf("after the prologue the screen is %q, want the first document", g.Screen)
	}
	g.EndLore()
	if g.Screen != "launch" {
		t.Fatalf("after the document the screen is %q", g.Screen)
	}
}

// The archive holds the prologue once read and every document seen, and any of
// them opens again.
func TestArchiveOpensAnythingSeen(t *testing.T) {
	g := New()
	g.NewGame("ARCH")
	g.StartIntro()
	chooseText(t, g, "CONTINUE")
	chooseText(t, g, "CONTINUE")
	chooseText(t, g, "ENTER THE STATION")
	g.EndLore()
	g.Screen = "docked"
	g.Cmd.LoreSeen["license"] = true
	g.Cmd.LoreSeen["pilot_debt"] = true
	arc := g.LoreArchive()
	if len(arc) != 3 {
		t.Fatalf("archive has %d entries, want prologue + 2 documents", len(arc))
	}
	if arc[0].ID != "prologue" || arc[1].ID != "license" {
		t.Fatalf("archive order: %s, %s", arc[0].ID, arc[1].ID)
	}
	// the prologue is three screens in one document
	if len(arc[0].Lines) < 9 {
		t.Fatalf("the prologue in the archive has %d lines", len(arc[0].Lines))
	}
	g.Screen = "help"
	if !g.ShowLore("prologue") {
		t.Fatal("the prologue does not open from the archive")
	}
	if g.Screen != "lore" || g.LoreTitle() == "" || len(g.LoreText()) == 0 {
		t.Fatalf("prologue did not open: screen %q title %q", g.Screen, g.LoreTitle())
	}
	// it comes back to where it was opened from, and reading it again does not
	// mark the prologue as a document
	g.EndLore()
	if g.Screen != "help" {
		t.Fatalf("closing from the handbook lands on %q", g.Screen)
	}
	if g.Cmd.LoreSeen["prologue"] {
		t.Fatal("the prologue was recorded as a document")
	}
	if !g.ShowLore("license") || g.LorePage != "license" {
		t.Fatal("a seen document does not open from the archive")
	}
	g.EndLore()
	if g.ShowLore("no_such_document") {
		t.Fatal("an unknown id opened")
	}
}

// What the pilot has been told is part of the save, and part of the hash: two
// runs that differ only in the archive are not the same run.
func TestLoreSurvivesTheSave(t *testing.T) {
	SaveDirOverride = t.TempDir()
	defer func() { SaveDirOverride = "" }()
	g := New()
	g.NewGame("SAVE")
	g.ShowLore("license")
	g.EndLore()
	g.ShowLore("pilot_debt")
	g.EndLore()
	h := g.StateHash()
	if !g.Save() {
		t.Fatal("save failed")
	}
	g2 := New()
	if !g2.Load() {
		t.Fatal("load failed")
	}
	if !g2.Cmd.LoreSeen["license"] || !g2.Cmd.LoreSeen["pilot_debt"] {
		t.Fatalf("archive lost in the save: %v", g2.Cmd.LoreSeen)
	}
	if g2.Cmd.Docks != g.Cmd.Docks {
		t.Fatalf("dockings %d in the save, %d before", g2.Cmd.Docks, g.Cmd.Docks)
	}
	if g.StateHash() != h {
		t.Fatal("the same save hashes differently after a round trip")
	}
	// one more document read changes the hash
	g2.ShowLore("nostations")
	g2.EndLore()
	if g2.StateHash() == h {
		t.Fatal("reading a document does not change the state hash")
	}
}
