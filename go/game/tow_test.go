package game

import "testing"

// strand puts the pilot in witchspace with a tank too small to reach any star and an
// empty sky: the test is about the beacon, not about how long the hull lasts.
func strand(t *testing.T, cash, fuel float64) *Game {
	t.Helper()
	g := newGameMode(ModeAdvanced)
	g.Launch()
	g.EnterSystem(g.Cmd.System, "arrive", 9000, true)
	if !g.World.Witchspace {
		t.Fatal("not in witchspace")
	}
	g.World.Entities = nil
	g.Cmd.Cash = cash
	g.Cmd.Fuel = fuel
	if g.canJumpOut() {
		t.Skip("a star is in reach on this tank: the pilot is not stranded")
	}
	return g
}

func tick(g *Game, seconds float64) {
	for i := 0; i < int(seconds*60); i++ {
		if g.State != "flight" {
			return
		}
		g.Update(1.0 / 60.0)
	}
}

// A stranded commander with the fee is towed to the nearest star and charged for it.
func TestWitchspaceTow(t *testing.T) {
	g := strand(t, 1000, 0.5)
	from := g.Cmd.System
	tick(g, TowDelay+4)
	if g.State != "flight" {
		t.Fatalf("state %q after the tow, want flight", g.State)
	}
	if g.World.Witchspace {
		t.Fatal("still in witchspace after the tow")
	}
	if g.Cmd.Cash != 1000-TowFee {
		t.Fatalf("cash %.0f after the tow, want %.0f", g.Cmd.Cash, float64(1000-TowFee))
	}
	if g.Cmd.System == from {
		t.Fatal("towed and still at the same system")
	}
	found := false
	for _, m := range g.Messages {
		if len(m.Text) > 8 && m.Text[:8] == "TOWED TO" {
			found = true
		}
	}
	if !found {
		t.Fatalf("no tow message: %+v", g.Messages)
	}
}

// The beacon is armed at once: the pilot is told before the tug arrives.
func TestWitchspaceBeaconAnnounces(t *testing.T) {
	g := strand(t, 1000, 0.5)
	tick(g, 0.5)
	found := false
	for _, m := range g.Messages {
		if m.Text == "NO FUEL TO JUMP - DISTRESS BEACON ARMED" {
			found = true
		}
	}
	if !found {
		t.Fatalf("beacon stayed silent: %+v", g.Messages)
	}
}

// No credits and no tank is the end of the run.
func TestWitchspaceNoFeeMeansDeath(t *testing.T) {
	g := strand(t, TowFee-1, 0.5)
	tick(g, TowDelay+4)
	if g.State != "dead" {
		t.Fatalf("state %q with no money for the tow, want dead", g.State)
	}
	if g.Dead == nil || g.Dead.Reason != "STRANDED IN WITCHSPACE" {
		t.Fatalf("reason %+v", g.Dead)
	}
	if g.Cmd.Cash != TowFee-1 {
		t.Fatalf("cash %.0f changed on a tow that never came", g.Cmd.Cash)
	}
}

// A pilot who can jump is left alone: the beacon does not sell a tow to a ship that
// can fly out by itself.
func TestWitchspaceWithFuelIsNotTowed(t *testing.T) {
	g := newGameMode(ModeAdvanced)
	g.Launch()
	g.EnterSystem(g.Cmd.System, "arrive", 9000, true)
	g.World.Entities = nil
	g.Cmd.Cash = 1000
	g.Cmd.Fuel = 7
	if !g.canJumpOut() {
		t.Skip("a full tank reaches nothing here")
	}
	tick(g, TowDelay+4)
	if !g.World.Witchspace {
		t.Fatal("a pilot with fuel was towed out")
	}
	if g.Cmd.Cash != 1000 {
		t.Fatalf("cash %.0f: the beacon charged a ship that could jump", g.Cmd.Cash)
	}
}
