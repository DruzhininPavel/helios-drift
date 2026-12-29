package main

import (
	"testing"

	"heliosdrift/game"
	"heliosdrift/input"
)

// On the chart the jump button is the hyperspace to the cursor; anywhere else it is
// the in-system drive. That mapping is what makes the chart reachable with a pad.
func TestChartUsesTheJumpButton(t *testing.T) {
	pick := func(bs []menuBind) map[input.Action]string {
		m := map[input.Action]string{}
		for _, b := range bs {
			m[b.act] = b.tok
		}
		return m
	}
	g := game.New()
	g.NewGame("PAD")

	g.State = "flight"
	g.Overlay = ""
	m := pick(menuActionTokens(g))
	if m[input.JumpInSystem] != "j" {
		t.Fatalf("in flight the jump button sends %q, want j", m[input.JumpInSystem])
	}
	if m[input.GalacticJump] != "g" || m[input.Chart] != "c" || m[input.Status] != "v" {
		t.Fatalf("flight tokens wrong: %v", m)
	}

	g.Overlay = "chart"
	m = pick(menuActionTokens(g))
	if m[input.JumpInSystem] != "h" {
		t.Fatalf("on the flight chart the jump button sends %q, want h", m[input.JumpInSystem])
	}
	if m[input.GalacticJump] != "g" {
		t.Fatalf("on the chart the galactic button sends %q, want g", m[input.GalacticJump])
	}

	g.Overlay = ""
	g.State = "docked"
	g.Screen = "chart"
	m = pick(menuActionTokens(g))
	if m[input.JumpInSystem] != "h" {
		t.Fatalf("on the station chart the jump button sends %q, want h", m[input.JumpInSystem])
	}

	g.Screen = "launch"
	m = pick(menuActionTokens(g))
	if m[input.JumpInSystem] != "j" {
		t.Fatalf("at the station the jump button sends %q, want j", m[input.JumpInSystem])
	}
}
