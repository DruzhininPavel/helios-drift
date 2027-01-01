package game

import (
	"math"

	"heliosdrift/models"
	"heliosdrift/render"
)

// The opening: the fight that made the hole in the aft shield, played on the
// engine itself.
//
// Two kraits come out of the dark. The first one is shot down with the pulse
// laser before he finishes closing. The second one puts a missile into the
// stern: the aft shield goes and there is a hole behind it. A missile back
// settles him. Then the docking computer takes the hull in.
//
// It is a scene, not a flight. The stick is ignored, Escape skips it, and the
// ledger is put back to a fresh commander's before the station opens, so the
// story's fight neither pays a bounty nor counts as a kill.

// Opening is the state of the scripted opening flight.
type Opening struct {
	T     float64
	Beat  int     // the next beat of openingBeats
	wait  float64 // when the last beat fired, for the relative ones
	PirA  *Entity // shot down with lasers
	PirB  *Entity // the one with the missile
	Aim   *Entity // what the nose is pointed at, nil = the station
	Fire  bool    // the nose is firing
	Rails bool    // the autopilot has the ship: the approach and the dock
	// cmd0 is the commander as a fresh one should arrive: the fight's ledger is
	// thrown away when the ship is in
	cmd0 *Commander
}

type openingBeat struct {
	// At is an absolute second of the scene, When waits for a condition and
	// After is a delay after the previous beat. Exactly one is set.
	At    float64
	After float64
	When  func(g *Game, s *Opening) bool
	Do    func(g *Game, s *Opening)
}

// sceneHit is one laser hit from the second pirate on the pilot's ship, from
// behind: it eats the aft shield first, exactly like the real damage does.
func (g *Game) sceneHit(dmg float64) {
	g.Shake = 0.35
	g.Emit("hit")
	g.DamagePlayer(dmg, false, "laser")
}

// sceneMissile sends a missile from the pilot's nose at the target chosen here:
// the stock FireMissile picks the nearest thing in the sights and pays for it
// out of the rack, and the opening does neither.
func (g *Game) sceneMissile(target *Entity) {
	p := &g.Player
	g.World.Entities = append(g.World.Entities, &Entity{
		Kind: "missile", Pos: p.Pos, Mat: p.Mat,
		Speed: 300, MaxSpeed: 1100, Radius: 6, Life: 9, Energy: 10,
		TargetEnt: target, Mesh: models.Get("missile"),
	})
	g.Message("MISSILE AWAY", "good")
	g.Emit("missile")
}

// sceneDock puts the ship on the docking computer's path: the same approach the
// docking computer flies, only without one fitted.
func (g *Game) sceneDock() {
	s := g.Scene
	st := g.World.Station
	if s == nil || st == nil {
		return
	}
	gate, _ := g.DockGate()
	dist := g.Player.Pos.Sub(st.Pos).Len()
	dur := dist / 320
	if dur < 2.5 {
		dur = 2.5
	}
	if dur > 4.5 {
		dur = 4.5
	}
	s.Rails = true
	g.Autopilot = true
	g.AutopilotPath = &Approach{T: 0, Dur: dur, From: g.Player.Pos, FromMat: g.Player.Mat, Through: gate}
}

// openingBeats is the script, in order.
var openingBeats = []openingBeat{
	{At: 0.05, Do: func(g *Game, s *Opening) {
		g.Message("TWO JUMPS EARLIER", "info")
	}},
	{At: 0.9, Do: func(g *Game, s *Opening) {
		g.Message("HOSTILE CONTACT", "bad")
		g.Emit("warning")
	}},
	// the nose swings onto the first one and the laser comes on
	{At: 1.3, Do: func(g *Game, s *Opening) { s.Aim = s.PirA }},
	{At: 1.9, Do: func(g *Game, s *Opening) { s.Fire = true }},
	{When: func(g *Game, s *Opening) bool { return s.PirA == nil || s.PirA.Dead }, Do: func(g *Game, s *Opening) {
		s.Fire = false
		s.Aim = s.PirB
		g.Message("TARGET DOWN", "good")
	}},
	// the second one answers from behind: two hits on the aft shield, then a missile
	{At: 4.0, Do: func(g *Game, s *Opening) {
		g.LastDamageReason = "DESTROYED BY PIRATE"
		g.sceneHit(24)
	}},
	{At: 4.5, Do: func(g *Game, s *Opening) {
		g.LastDamageReason = "DESTROYED BY PIRATE"
		g.sceneHit(24)
	}},
	{At: 5.0, Do: func(g *Game, s *Opening) {
		if s.PirB != nil && !s.PirB.Dead {
			g.EnemyMissile(s.PirB)
		}
	}},
	// the missile lands: the aft shield is gone and so is the plate behind it
	{When: func(g *Game, s *Opening) bool { return g.Player.ShieldA <= 0 }, Do: func(g *Game, s *Opening) {
		g.Message("AFT SHIELD DOWN", "bad")
		g.Shake = 0.6
		s.Aim = s.PirB
	}},
	{After: 0.9, Do: func(g *Game, s *Opening) {
		if s.PirB != nil && !s.PirB.Dead {
			g.sceneMissile(s.PirB)
		}
	}},
	{When: func(g *Game, s *Opening) bool { return s.PirB == nil || s.PirB.Dead }, Do: func(g *Game, s *Opening) {
		s.Aim = nil
		g.Message("TARGET DOWN", "good")
	}},
	{After: 1.0, Do: func(g *Game, s *Opening) { g.sceneDock() }},
}

// turnTo swings a ship's frame towards a direction without snapping: the same
// blend the autopilot uses to line the hull up with the slot.
func turnTo(m render.Mat3, dir render.Vec3, k float64) render.Mat3 {
	if dir.Len() < 1e-6 {
		return m
	}
	tgt := render.LookMatrix(dir.Norm())
	var out render.Mat3
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			out[i][j] = m[i][j]*(1-k) + tgt[i][j]*k
		}
	}
	return out.Orthonormalize()
}

// StartOpening starts a new commander with the scripted opening flight in place
// of the instant docking: the fight, the missile, the dock, then the prologue.
func (g *Game) StartOpening(mode, name string) {
	g.Cmd = NewCommander()
	g.Cmd.Mode = mode
	if name != "" {
		g.Cmd.Name = name
	}
	g.Cmd.System = 0
	g.Cmd.Galaxy = 0
	g.EscapeUsed = false
	g.Overlay = ""
	// a scene starts in flight a good way out from the station: close enough to
	// see her, far enough for a fight
	g.EnterSystem(0, "start", 3600, false)
	// nothing else lives in this system until the scene says so
	g.World.Entities = nil
	g.Messages = nil
	g.EncounterTimer = 1e9
	g.TrafficTimer = 1e9
	g.Cmd.Docks = 1
	g.Player.Invulnerable = 1.6
	g.Player.Speed = 170
	g.State = "flight"
	g.Screen = "flight"
	g.LastDamageReason = ""
	s := &Opening{}
	c0 := g.freshCmd()
	s.cmd0 = &c0
	g.Scene = s
	g.spawnOpeningCast()
}

// freshCmd is the commander as the station should see him after the story's
// fight: a copy with its own maps, so the fight cannot write into it.
func (g *Game) freshCmd() Commander {
	c := g.Cmd
	c.Cargo = map[int]int{}
	c.Equip = map[string]bool{}
	c.Flags = map[string]bool{}
	c.Visited = map[string]bool{}
	c.LoreSeen = nil
	c.Contracts = nil
	c.Log = nil
	c.SideStep = nil
	c.SideCount = nil
	c.DiaryRead = nil
	for k, v := range g.Cmd.Flags {
		c.Flags[k] = v
	}
	for k, v := range g.Cmd.Visited {
		c.Visited[k] = v
	}
	for k, v := range g.Cmd.Cargo {
		c.Cargo[k] = v
	}
	for k, v := range g.Cmd.Equip {
		c.Equip[k] = v
	}
	return c
}

// spawnOpeningCast puts the two kraits in the dark ahead: one off the port bow,
// one off the starboard bow. They hold their station and let the script do the
// shooting.
func (g *Game) spawnOpeningCast() {
	p := &g.Player
	at := func(depth, side, lift float64) *Entity {
		pos := p.Pos.
			Add(p.Mat.Col(2).Mul(-depth)).
			Add(p.Mat.Col(0).Mul(side)).
			Add(p.Mat.Col(1).Mul(lift))
		e := g.baseShip("krait", pos, "hold")
		e.Mat = render.LookMatrix(p.Pos.Sub(pos))
		e.Speed = 0
		e.Cooldown = 1e9
		e.CanMissile = false
		e.Hostile = true
		g.World.Entities = append(g.World.Entities, e)
		return e
	}
	g.Scene.PirA = at(1500, -420, 110)
	g.Scene.PirB = at(2300, 620, -160)
}

// driveOpening is the pilot's hands for the length of the scene: the ship flies
// itself, the nose turns and the trigger follows the script.
func (g *Game) driveOpening(dt float64) {
	s := g.Scene
	p := &g.Player
	// the stick is not connected during the scene
	g.In = InputState{}
	s.T += dt

	for s.Beat < len(openingBeats) {
		b := &openingBeats[s.Beat]
		due := false
		switch {
		case b.When != nil:
			due = b.When(g, s)
		case b.After > 0:
			due = s.T >= s.wait+b.After
		default:
			due = s.T >= b.At
		}
		if !due {
			break
		}
		s.Beat++
		s.wait = s.T
		b.Do(g, s)
	}

	if s.Rails {
		g.runAutopilot(dt)
		return
	}
	switch {
	case s.Aim != nil && !s.Aim.Dead:
		p.Mat = turnTo(p.Mat, s.Aim.Pos.Sub(p.Pos), math.Min(1, dt*4))
	case s.Aim == nil && g.World.Station != nil:
		p.Mat = turnTo(p.Mat, g.World.Station.Pos.Sub(p.Pos), math.Min(1, dt*1.2))
	}
	if s.Fire && p.Cooldown <= 0 {
		p.Cooldown = LaserCooldown[g.Cmd.Laser]
		g.FireLaser()
		g.Emit("laser")
	}
	// the hull holds her heading and her speed: the pilot's hands are elsewhere
	p.Speed += (170 - p.Speed) * math.Min(1, dt*2)
	fwd := p.Mat.Col(2).Mul(-1)
	p.Pos = p.Pos.Add(fwd.Mul(p.Speed * dt))
}

// finishOpening is the end of the glide: the station screen is up, the fight's
// ledger is forgotten, and the prologue opens.
func (g *Game) finishOpening() {
	s := g.Scene
	if s == nil {
		return
	}
	g.Scene = nil
	if s.cmd0 != nil {
		g.Cmd = *s.cmd0
	}
	g.Autopilot = false
	g.AutopilotPath = nil
	g.LastDamageReason = ""
	g.Player.Speed = 0
	g.Screen = "launch"
	g.StartIntro()
}

// SkipOpening cuts the scene short: the ship is put straight into the dock and
// the prologue opens, exactly as if the scene had played out.
func (g *Game) SkipOpening() {
	s := g.Scene
	if s == nil {
		return
	}
	g.Scene = nil
	g.Autopilot = false
	g.AutopilotPath = nil
	g.LastDamageReason = ""
	g.World.Entities = nil
	g.Messages = nil
	if s.cmd0 != nil {
		g.Cmd = *s.cmd0
	}
	g.State = "docked"
	g.Screen = "launch"
	g.Player.Speed = 0
	g.dockedAt()
	g.StartIntro()
}
