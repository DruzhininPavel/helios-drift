package game

import "testing"

// A krait used to die in about one second of pulse laser trigger time, which
// made the first fights a formality. The guard is on the common pirate hulls
// and the starting gun: a light fighter has to take at least a second and a
// bit of fire, before overheat and misses are counted.
func TestPulseLaserFightIsNotInstant(t *testing.T) {
	for _, typ := range []string{"sidewinder", "krait", "mamba", "moray", "gecko", "cobra1"} {
		d := Ships[typ]
		hp := d.Energy + d.Shield
		shots := 0
		for hp > 0 {
			hp -= LaserDamage[0]
			shots++
		}
		secs := float64(shots-1) * LaserCooldown[0]
		t.Logf("%-11s %3.0f hp -> %2d pulse hits, %.2f s", typ, d.Energy+d.Shield, shots, secs)
		if secs < 1.1 {
			t.Errorf("%s: %d hits, %.2f s of pulse laser fire - still a one-second kill", typ, shots, secs)
		}
	}
}

// A forty-hull hauler with a gun was the easiest pirate in the game: a pirate
// spawns in a fighter.
func TestPiratesFlyFighters(t *testing.T) {
	g := New()
	g.NewGame("PIRATES")
	g.Launch()
	for i := 0; i < 40; i++ {
		g.SpawnPirates(1)
	}
	for _, e := range g.World.Entities {
		if e.Behaviour == "pirate" && e.Type == "adder" {
			t.Fatal("a pirate spawned in an adder")
		}
	}
}
