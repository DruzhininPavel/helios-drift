package game

import "heliosdrift/galaxy"

// TowFee is what the beacon charges to bring a stranded pilot out of witchspace: a
// flat fee, paid before the tug moves. A commander who cannot cover it stays where he
// is, and the swarm is all the company he has left.
const TowFee = 500

// TowDelay is how long the beacon takes to answer: enough time to realise the tank
// will not reach any star, not enough to be a countdown to nothing.
const TowDelay = 6.0

// nearestSystem is the closest star to the system the pilot is stranded at.
func (g *Game) nearestSystem() (int, bool) {
	gal := galaxy.Get(g.Cmd.Galaxy)
	from := gal.Systems[((g.Cmd.System%256)+256)%256]
	best, bestD := -1, 1e9
	for _, s := range gal.Systems {
		d := galaxy.Distance(from, s)
		if d <= 0.5 {
			continue
		}
		if d < bestD {
			best, bestD = s.ID, d
		}
	}
	return best, best >= 0
}

// canJumpOut reports whether the tank reaches any star from where the pilot is.
func (g *Game) canJumpOut() bool {
	gal := galaxy.Get(g.Cmd.Galaxy)
	from := gal.Systems[((g.Cmd.System%256)+256)%256]
	for _, s := range gal.Systems {
		d := galaxy.Distance(from, s)
		if d > 0.5 && d <= g.Cmd.Fuel {
			return true
		}
	}
	return false
}

// updateTow runs the distress beacon in witchspace: a pilot with fuel for a jump is
// left alone (the jump is his way out), one without it is told the beacon is on, and
// a few seconds later the tug arrives or the swarm does.
func (g *Game) updateTow(dt float64) {
	if g.World == nil || !g.World.Witchspace {
		return
	}
	if g.canJumpOut() {
		// the jump is available again (the tank was topped up some other way)
		g.towAnnounced = false
		g.TowTimer = 0
		return
	}
	if !g.towAnnounced {
		g.towAnnounced = true
		g.Message("NO FUEL TO JUMP - DISTRESS BEACON ARMED", "bad")
	}
	g.TowTimer += dt
	if g.TowTimer < TowDelay {
		return
	}
	dest, ok := g.nearestSystem()
	if !ok {
		return
	}
	if g.Cmd.Cash < TowFee {
		// nobody tows for free: no credits and no tank is the end of the run
		g.LastDamageReason = "STRANDED IN WITCHSPACE"
		g.PlayerDeath()
		return
	}
	sys := galaxy.Get(g.Cmd.Galaxy).Systems[dest]
	g.Cmd.Cash -= TowFee
	g.Note(LogDone, "RESCUE TOW", 0, -TowFee)
	g.TowTimer = 0
	g.towAnnounced = false
	g.EnterSystem(dest, "arrive", 9000, false)
	g.Message("TOWED TO "+sys.Name+"  -"+itoa(TowFee)+" CR", "info")
}
