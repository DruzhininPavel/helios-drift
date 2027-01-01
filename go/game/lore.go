package game

import "heliosdrift/lang"

// The archive: the documents the pilot reads at stations.
//
// The design is docs/lore.md. The world is told by documents, not by a narrator:
// a notice, a memo, a page from somebody else's log book. A document is offered
// once, at a docking, one per docking; the rest wait for the next one. Once
// shown it is remembered in the save and can be read again from the handbook's
// archive, where the prologue screens live too.

// lorePage is one document. The text lives in English and the Russian is in
// lang/ru.go; the page is drawn sentence by sentence and the screen wraps it.
type lorePage struct {
	ID    string
	Title string   // translation key
	Lines []string // translation keys
	// When tells whether the document is offered at this docking on its own.
	// nil means it is never offered by itself and only lives in the archive.
	When func(g *Game) bool
}

// hasFlag is the commander flag test the conditions in lore_data.go read.
func (g *Game) loreFlag(k string) bool { return g.Cmd.Flags != nil && g.Cmd.Flags[k] }

// loreTech and loreGov are the system the pilot is docked at.
func loreTech(g *Game) int {
	if g.World != nil && g.World.Sys != nil {
		return g.World.Sys.Tech
	}
	return 0
}

func loreGov(g *Game) int {
	if g.World != nil && g.World.Sys != nil {
		return g.World.Sys.Government
	}
	return 0
}

func loreByID(id string) *lorePage {
	for i := range lorePages {
		if lorePages[i].ID == id {
			return &lorePages[i]
		}
	}
	return nil
}

// introNodeIDs is the prologue in reading order: it is a conversation in the
// story data, and the archive shows the same three screens as one document.
var introNodeIDs = []string{"intro_who", "intro_where", "intro_what"}

// loreEntry resolves an archive id - a document or the prologue - to its
// heading and its sentences, both as translation keys.
func loreEntry(id string) (title string, lines []string, ok bool) {
	if id == "prologue" {
		for _, nid := range introNodeIDs {
			if n := DialogueNode(nid); n != nil {
				lines = append(lines, n.Lines...)
			}
		}
		if len(lines) == 0 {
			return "", nil, false
		}
		return "PROLOGUE", lines, true
	}
	if p := loreByID(id); p != nil {
		return p.Title, p.Lines, true
	}
	return "", nil, false
}

// LoreTitle is the heading of the open document, translated.
func (g *Game) LoreTitle() string {
	title, _, ok := loreEntry(g.LorePage)
	if !ok {
		return ""
	}
	return lang.T(title)
}

// LoreText is the body of the open document, translated sentence by sentence.
func (g *Game) LoreText() []string {
	_, lines, ok := loreEntry(g.LorePage)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(lines))
	for _, ln := range lines {
		out = append(out, lang.T(ln))
	}
	return out
}

// ShowLore opens a document (or the prologue) on screen. Seeing it counts as
// read: it is not offered at a docking again and it stays in the archive.
func (g *Game) ShowLore(id string) bool {
	if _, _, ok := loreEntry(id); !ok {
		return false
	}
	if g.Screen != "lore" {
		g.LoreBack = g.Screen
	}
	g.LorePage = id
	g.Screen = "lore"
	if id != "prologue" {
		if g.Cmd.LoreSeen == nil {
			g.Cmd.LoreSeen = map[string]bool{}
		}
		g.Cmd.LoreSeen[id] = true
	}
	return true
}

// EndLore closes the document and puts the pilot back where he was reading.
func (g *Game) EndLore() {
	back := g.LoreBack
	g.LorePage = ""
	g.LoreBack = ""
	switch {
	case back != "" && back != "lore":
		g.Screen = back
	case g.State == "docked":
		g.Screen = "launch"
	default:
		g.Screen = "flight"
	}
}

// MaybeShowLore offers the earliest document the pilot has not seen whose
// occasion has come. One per docking: the rest wait for the next one.
func (g *Game) MaybeShowLore() bool {
	if g.State != "docked" || g.Screen != "launch" || g.Scene != nil {
		return false
	}
	for i := range lorePages {
		p := &lorePages[i]
		if g.Cmd.LoreSeen[p.ID] || p.When == nil {
			continue
		}
		if p.When(g) {
			return g.ShowLore(p.ID)
		}
	}
	return false
}

// LoreArchiveEntry is one line of the archive list and the text behind it.
type LoreArchiveEntry struct {
	ID    string
	Title string   // translation key
	Lines []string // translation keys
}

// LoreArchive is what the pilot has already met: the prologue once the opening
// has been read, then every document seen so far, in story order.
func (g *Game) LoreArchive() []LoreArchiveEntry {
	var out []LoreArchiveEntry
	if g.Cmd.Flags["INTRO_SEEN"] {
		if title, lines, ok := loreEntry("prologue"); ok {
			out = append(out, LoreArchiveEntry{ID: "prologue", Title: title, Lines: lines})
		}
	}
	for i := range lorePages {
		p := &lorePages[i]
		if g.Cmd.LoreSeen[p.ID] {
			out = append(out, LoreArchiveEntry{ID: p.ID, Title: p.Title, Lines: p.Lines})
		}
	}
	return out
}
