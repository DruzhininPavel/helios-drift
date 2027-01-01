package game

import "testing"

// The opening plays out on its own: first pirate shot down, the aft shield
// taken by the missile, the second pirate killed by a missile, the dock. The
// pilot arrives with a fresh commander's ledger: the story's fight pays nothing.
func TestOpeningPlaysOut(t *testing.T) {
	g := New()
	g.StartOpening(ModeAdvanced, "OPEN")
	if g.Scene == nil || g.State != "flight" {
		t.Fatalf("opening did not start in flight: scene %v state %q", g.Scene != nil, g.State)
	}
	if len(g.World.Entities) != 2 {
		t.Fatalf("opening cast is %d ships, want 2", len(g.World.Entities))
	}
	const dt = 1.0 / 60
	frames, aDead, shieldGone, bDead := 0, 0, 0, 0
	for i := 0; i < 60*40 && g.State != "docked"; i++ {
		g.Update(dt)
		frames++
		if g.State == "dead" {
			t.Fatalf("the pilot died in the opening at frame %d: %s", frames, g.LastDamageReason)
		}
		if g.Scene == nil {
			t.Fatal("the scene was dropped while still in flight")
		}
		if aDead == 0 && g.Scene.PirA.Dead {
			aDead = frames
		}
		if shieldGone == 0 && g.Player.ShieldA <= 0 {
			shieldGone = frames
		}
		if bDead == 0 && g.Scene.PirB.Dead {
			bDead = frames
		}
	}
	if g.State != "docked" {
		t.Fatalf("the opening did not dock in 40 s (frame %d, state %q)", frames, g.State)
	}
	if aDead == 0 || shieldGone == 0 || bDead == 0 {
		t.Fatalf("beats missed: first pirate %d, shield gone %d, second pirate %d", aDead, shieldGone, bDead)
	}
	if !(aDead < shieldGone && shieldGone < bDead) {
		t.Fatalf("beats out of order: first %d, shield %d, second %d", aDead, shieldGone, bDead)
	}
	if frames > 60*25 {
		t.Fatalf("the opening took %.1f s", float64(frames)/60)
	}
	if g.Player.Energy <= 0 {
		t.Fatalf("the pilot is on 0 hull after the fight")
	}

	// the docked frame: the ledger is put back and the prologue opens
	g.Update(dt)
	if g.Scene != nil {
		t.Fatal("the scene is still live after the dock")
	}
	if g.State != "docked" || g.Screen != "talk" || g.Talk != "intro_who" {
		t.Fatalf("after the opening: state %q screen %q talk %q", g.State, g.Screen, g.Talk)
	}
	cmd := &g.Cmd
	if cmd.Cash != 100 || cmd.Kills != 0 || cmd.Legal != 0 || cmd.Missiles != 3 {
		t.Fatalf("the fight paid out: cash %.0f kills %d legal %d missiles %d",
			cmd.Cash, cmd.Kills, cmd.Legal, cmd.Missiles)
	}
	if len(cmd.Log) != 0 {
		t.Fatalf("the fight wrote %d lines into the log", len(cmd.Log))
	}
	if cmd.Docks != 1 {
		t.Fatalf("dockings %d after the opening, want 1", cmd.Docks)
	}
	if cmd.LoreSeen != nil || cmd.Flags["LORE_OPENED"] {
		t.Fatal("the opening opened archive documents")
	}
	if len(g.Market) == 0 {
		t.Fatal("the station has no market after the opening")
	}
}

// Escape cuts the opening short: straight to the station and the prologue.
func TestOpeningSkipsCleanly(t *testing.T) {
	g := New()
	g.StartOpening(ModeAdvanced, "SKIP")
	g.Update(1.0 / 60)
	g.SkipOpening()
	if g.Scene != nil {
		t.Fatal("SkipOpening left the scene live")
	}
	if g.State != "docked" || g.Screen != "talk" || g.Talk != "intro_who" {
		t.Fatalf("after the skip: state %q screen %q talk %q", g.State, g.Screen, g.Talk)
	}
	if g.Cmd.Cash != 100 || g.Cmd.Kills != 0 || g.Cmd.Docks != 1 {
		t.Fatalf("after the skip: cash %.0f kills %d docks %d", g.Cmd.Cash, g.Cmd.Kills, g.Cmd.Docks)
	}
	if len(g.Market) == 0 {
		t.Fatal("no market at the station after the skip")
	}
	// the prologue still runs and ends on the station with the first document
	chooseText(t, g, "CONTINUE")
	chooseText(t, g, "CONTINUE")
	chooseText(t, g, "ENTER THE STATION")
	if g.Screen != "lore" {
		t.Fatalf("after the prologue the screen is %q, want a document", g.Screen)
	}
}
