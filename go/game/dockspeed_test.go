package game

import (
	"testing"

	"heliosdrift/render"
)

// The mouth takes the ship only under a third of top speed. Eighty five per
// cent was nearly full throttle and nobody had to slow down to dock.
func TestDockGateIsAThirdOfTopSpeed(t *testing.T) {
	g := New()
	g.NewGame("GATE")
	g.EnterSystem(3, "launch", 0, false)
	st := g.World.Station
	nrm := st.Mat.Col(2)
	top := g.Ship().Speed
	try := func(speed float64) bool {
		g.State = "flight"
		g.Player.Pos = st.Pos.Add(nrm.Mul(StationSize - MouthDepth*0.5))
		g.Player.Mat = render.LookMatrix(nrm.Mul(-1))
		g.Player.Speed = speed
		return g.TryDock()
	}
	if !try(top * (DockSpeedFrac - 0.01)) {
		t.Fatalf("refused at %.0f%% of top speed", (DockSpeedFrac-0.01)*100)
	}
	if DockSpeedFrac > 0.35 {
		t.Fatalf("the gate is %.0f%% of top speed, that is not a slow docking", DockSpeedFrac*100)
	}
	if try(top * (DockSpeedFrac + 0.02)) {
		t.Fatalf("docked at %.0f%% of top speed", (DockSpeedFrac+0.02)*100)
	}
}

// The docking computer flies under the same limit: at the old 85% gate it came
// through the mouth at most of full throttle, which would be a crash against a
// third-of-top-speed rule.
func TestDockingComputerKeepsUnderTheSpeedLimit(t *testing.T) {
	g := New()
	g.NewGame("AUTO")
	g.Cmd.Equip["dockcomp"] = true
	g.Launch()
	st := g.World.Station
	nrm := st.Mat.Col(2)
	g.World.Entities = nil
	g.Player.Invulnerable = 0
	g.Player.Pos = st.Pos.Add(nrm.Mul(StationSize + 1400))
	g.Player.Mat = render.LookMatrix(nrm.Mul(-1))
	g.Player.Speed = 0
	g.ToggleAutopilot()
	if !g.Autopilot {
		t.Fatal("the computer did not take over")
	}
	limit := g.Ship().Speed * DockSpeedFrac
	worst := 0.0
	for i := 0; i < 60*20 && g.State == "flight"; i++ {
		g.Update(1.0 / 60)
		if g.State != "flight" {
			break
		}
		local := st.Mat.ApplyT(g.Player.Pos.Sub(st.Pos))
		// from the slot approach inwards the speed has to be under the limit
		if local[2] > StationSize-40 && local[2] < StationSize+60 && g.Player.Speed > worst {
			worst = g.Player.Speed
		}
	}
	if g.State != "docking" && g.State != "docked" {
		t.Fatalf("the computer did not dock: state %q speed %.0f", g.State, g.Player.Speed)
	}
	if worst > limit {
		t.Fatalf("the computer crossed the mouth at %.0f, the limit is %.0f", worst, limit)
	}
	t.Logf("worst speed at the mouth: %.0f of %.0f", worst, limit)
}

// Handing the ship back from the computer right at the hull must not be a death
// sentence: the crash needs speed, a slow touch of the hull is a bump.
func TestSlowTouchOfTheHullIsNotAFatalCrash(t *testing.T) {
	g := New()
	g.NewGame("TOUCH")
	g.EnterSystem(3, "launch", 0, false)
	st := g.World.Station
	g.State = "flight"
	g.Player.Invulnerable = 0
	// beside the equator, off the slot axis and just touching the shell
	g.Player.Pos = st.Pos.Add(st.Mat.Col(0).Mul(StationSize + 1.5))
	g.Player.Mat = render.LookMatrix(st.Mat.Col(0).Mul(-1))
	g.Player.Speed = g.Ship().Speed * 0.1
	g.Update(1.0 / 60)
	if g.State == "dead" {
		t.Fatalf("a slow touch of the hull killed the pilot: %q", g.LastDamageReason)
	}
	if d := g.Player.Pos.Sub(st.Pos).Len(); d < StationSize*1.02 {
		t.Fatalf("the ship is still inside the hull: %.0f", d)
	}
	if g.Player.Speed != 0 {
		t.Fatalf("speed %.0f after the bump, want 0", g.Player.Speed)
	}
}
