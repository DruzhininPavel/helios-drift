package bot

import (
	"math"
	"math/rand"
	"sort"

	"heliosdrift/galaxy"
	"heliosdrift/game"
	"heliosdrift/render"
)

// Docking phases: line up on the axis of the slot, face the mouth, creep in.
const (
	phaseTravel = iota
	phaseStandoff
	phaseAlign
	phaseEnter
)

// Trader is the first working policy: it flies, docks, trades, takes work and
// jumps. It is deliberately paced like a person — it decides a few times a
// second, not every frame — and it only uses the controls a player has.
// TalkChoice is which option a policy picks at a counter. The plain trader
// takes the first: it is the greedy one, and the story is written so the greedy
// option is always first.
func (t *Trader) TalkChoice(g *game.Game) int {
	if t.Talk > 0 {
		return t.Talk
	}
	n := game.DialogueNode(g.Talk)
	if n == nil {
		return 0
	}
	// the story now offers answers that close a stage without a fee; a trader
	// paid by the hull takes the one that reaches ships soonest
	vis := g.VisibleOptions(n)
	best, bestDepth := 0, 99
	for i, idx := range vis {
		opt := n.Options[idx]
		// a trader does not take an answer that puts a bounty on him: the fight
		// it leads to is the cheap one, the police afterwards are not
		penalty := 0
		for _, e := range opt.Do {
			if e.Kind == game.FxWanted {
				penalty = 4
			}
		}
		if d := spawnDepth(opt.Next, 6) + penalty; d < bestDepth {
			best, bestDepth = i, d
		}
	}
	return best
}

type Trader struct {
	hold     int // frames until the next decision
	in       game.InputState
	rng      *rand.Rand
	pilot    *Pilot
	nextJump int
	phase    int
	stuckFor int
	// Talk is the option index a policy picks at a counter; zero is the first.
	Talk int
	// ManualDock forces the hand-flown approach even with a computer fitted.
	ManualDock bool
	// Ace makes the pilot a dead shot: the bot still has to fly the attack,
	// but it fires the instant the nose is on the hull. Used to answer "could
	// a player win this fight at all".
	Ace bool
	// questGood is cargo the campaign stage needs, which must not be sold.
	questGood int
	// Human makes the bot play the way a person does: it spends time at
	// stations, reads the board before choosing work, and saves up for a
	// better ship instead of flying the starter to the end.
	Human bool
	// stationPhase is where the commander is in the dock round.
	stationPhase int
	phaseUntil   int // frame the current station phase ends
	// log is the story of the run, in the order it happened.
	log []string
	// lastStage and lastContracts notice progress worth writing down; the
	// rest of the journal is read from the commander's own state, so it can
	// only ever record things that really happened.
	lastStage     int
	lastContracts int
	lastShip      string
	lastLaser     int
	lastEquip     int
	cashMark      int
	// spendCap is how much of the purse is free for equipment in this visit.
	spendCap float64
	// TradeOnly keeps the bot to buying and selling: the hull benchmark uses
	// it so story payouts do not mask what the cargo hold is worth.
	TradeOnly bool
	// cost is the average price paid for each good in the hold, so the bot
	// does not sell at a loss just to be rid of cargo.
	cost map[int]float64
	// dest is the system the bot is travelling to, -1 when it has no plan.
	dest int
}

// NewTrader builds the policy for a seed.
func NewTrader(seed int64) *Trader {
	return &Trader{rng: rand.New(rand.NewSource(seed ^ 0x5EED)), pilot: DefaultPilot(),
		cost: map[int]float64{}, dest: -1, questGood: -1}
}

// Name is used in reports.
func (t *Trader) Name() string { return "trader" }

// Act is called once per frame; the decision is refreshed twelve times a
// second so the stick is held the way a hand holds it.
func (t *Trader) Act(g *game.Game, frame int) (game.InputState, []Event) {
	var ev []Event
	if t.hold > 0 {
		t.hold--
		return t.in, nil
	}
	t.hold = 4 + t.rng.Intn(4)
	// Classic has no yaw at all: the pilot must bank and pull there
	t.pilot.UseYaw = !g.Classic()

	switch g.State {
	case "docked":
		if t.Human {
			ev = append(ev, t.stationRound(g, frame)...)
		} else {
			ev = append(ev, t.docked(g)...)
		}
		t.in = game.InputState{}
	case "flight":
		var in game.InputState
		ev, in = t.flying(g, frame)
		t.in = in
	default:
		t.in = game.InputState{}
	}
	return t.in, ev
}

// docked does the station round: sell, buy, refuel, take work, launch.
func (t *Trader) docked(g *game.Game) []Event {
	var ev []Event
	c := &g.Cmd

	// sell first, then spend: the hold is emptied at every port. The order is
	// sorted because map iteration order is random and would make the recorded
	// script differ between two runs of the same seed.
	goods := make([]int, 0, len(c.Cargo))
	for g := range c.Cargo {
		goods = append(goods, g)
	}
	sort.Ints(goods)
	for _, good := range goods {
		qty := c.Cargo[good]
		if qty <= 0 {
			continue
		}
		if good == t.questGood && c.Campaign.Active {
			continue // the stage needs this cargo delivered, not sold
		}
		// sell only if the station pays more than was paid for it
		if good < len(g.Market) && float64(g.Market[good].Sell) > t.cost[good]*1.02 {
			ev = append(ev, Event{Kind: "sell", A: good, B: qty})
			delete(t.cost, good)
		}
	}
	if c.Fuel < 3.5 && c.Cash >= 20 {
		ev = append(ev, Event{Kind: "refuel"})
	}
	// the 1984 contracts only exist in Classic mode
	if kind := g.MissionOffer(); kind != "" && !t.TradeOnly {
		switch kind {
		case "constrictor":
			ev = append(ev, Event{Kind: "mission", A: 0})
		case "documents":
			if c.Equip["galdrive"] {
				ev = append(ev, Event{Kind: "mission", A: 1})
			}
		}
	}
	if g.CampaignOffer() && !t.TradeOnly {
		ev = append(ev, Event{Kind: "campaign"})
		if q := g.CampaignQuest(); q.Kind == "deliver" {
			t.questGood = q.Good
		}
	}
	if len(g.Offers) > 0 && len(c.Contracts) < 3 && t.rng.Intn(2) == 0 && !t.TradeOnly {
		ev = append(ev, Event{Kind: "contract", A: t.rng.Intn(len(g.Offers))})
	}
	// buy what is cheap against its galactic base price, keeping a reserve
	if room := c.CargoCap - game.CargoUsed(*c); room > 0 && len(g.Market) > 0 {
		// the cheapest good against its galactic base price, even when it is
		// not a bargain here: the profit is made at the other end of the jump
		best, bestRatio, price := -1, math.MaxFloat64, 0
		for i, m := range g.Market {
			if i >= len(galaxy.Commodities) || m.Qty <= 0 || float64(m.Price) > c.Cash-20 || m.Price <= 0 {
				continue
			}
			ratio := float64(m.Price) / math.Max(1, galaxy.Commodities[i].Base)
			if ratio < bestRatio {
				best, bestRatio, price = i, ratio, m.Price
			}
		}
		if best >= 0 && price > 0 {
			n := room
			if n > 10 {
				n = 10
			}
			if afford := int(c.Cash-20) / price; n > afford {
				n = afford
			}
			if n > 0 {
				ev = append(ev, Event{Kind: "buy", A: best, B: n})
				t.cost[best] = (t.cost[best]*float64(c.Cargo[best]) + float64(price*n)) / float64(c.Cargo[best]+n)
			}
		}
	}
	// spend spare cash on a sturdier ship, keeping a trading float. The
	// benchmark compares hulls, so it must not buy a different one.
	if !t.TradeOnly {
		ev = append(ev, t.upgrade(g)...)
	}

	// the story comes first: fly the stage target, trade on the way
	t.dest = -1
	if g.Cmd.Campaign.Active {
		t.dest = g.Cmd.Campaign.Target
	} else if g.Cmd.Mission.Kind != "" {
		t.dest = g.Cmd.Mission.System
	} else if id, ok := t.reachable(g); ok {
		t.questGood = -1 // no stage in progress: nothing is reserved
		t.dest = id
	}
	t.phase = phaseTravel
	t.stuckFor = 0
	ev = append(ev, Event{Kind: "launch"})
	return ev
}

// flying handles the approach, the docking run and the odd hyperspace jump.
func (t *Trader) flying(g *game.Game, frame int) ([]Event, game.InputState) {
	var ev []Event

	// witchspace: there is no station to dock at and nothing to do but jump out.
	// The policy used to read the campaign target as "already here" and sit in
	// the swarm with the guns going until the hull came apart
	if w := g.World; w != nil && w.Witchspace {
		if hop, ok := t.witchHop(g); ok && g.Hyperspace(hop) {
			ev = append(ev, Event{Kind: "hyper", A: hop})
		}
		return ev, game.InputState{}
	}

	// a hostile on the scope comes first: nothing else matters while it is
	// shooting, and the docking computer has to be switched off to fight
	if foe := t.nearestFoe(g); foe != nil {
		if g.Autopilot {
			ev = append(ev, Event{Kind: "autopilot"})
		}
		in, fire := t.dogfight(g, foe)
		if fire {
			in.Fire = true
		}
		return ev, t.safety(g, in)
	}

	// with a docking computer the pilot lets the machine do the work, but first
	// the trip: jump to the chosen system, then dock
	if g.Cmd.Equip["dockcomp"] && !t.ManualDock {
		if t.dest >= 0 && g.Cmd.System != t.dest {
			if hop, ok := t.nextHop(g, t.dest); ok {
				if g.Hyperspace(hop) {
					ev = append(ev, Event{Kind: "hyper", A: hop})
				}
			} else {
				t.dest = -1 // out of fuel for the trip: dock and refuel
			}
			return ev, game.InputState{}
		}
		if !g.Autopilot {
			// a station further than the computer's range is flown by hand,
			// the way a pilot without one would
			if st := g.World.Station; st != nil {
				if st.Pos.Sub(g.Player.Pos).Len() > game.DockRange {
					return ev, t.safety(g, t.dockRun(g, st))
				}
			}
			ev = append(ev, Event{Kind: "autopilot"})
		}
		return ev, game.InputState{}
	}

	st := g.World.Station
	if st == nil {
		return ev, game.InputState{}
	}
	in := t.safety(g, t.dockRun(g, st))

	// if the approach drags on, jump somewhere else for a change
	if t.phase == phaseTravel {
		t.stuckFor++
		if t.stuckFor > 60*40 {
			t.stuckFor = 0
			if id, ok := t.reachable(g); ok {
				ev = append(ev, Event{Kind: "hyper", A: id})
			}
		}
	} else {
		t.stuckFor = 0
	}
	return ev, in
}

// dockRun flies the ship onto the axis of the slot and in through the mouth.
//
// The station turns, so the mouth sweeps along the hull at roughly fifteen
// units a second. Standing still and lining up is hopeless: the slot is gone
// by the time the nose arrives. The only approach that works is pursuit —
// always aim at a point on the live axis just outside the mouth, and let the
// ship curve onto the axis as it closes. Speed is limited by how far off the
// axis the ship still is, so it arrives slowly enough to fit the slot.
func (t *Trader) dockRun(g *game.Game, st *game.Entity) game.InputState {
	p := &g.Player
	normal := st.Mat.Col(2)
	local := st.Mat.ApplyT(p.Pos.Sub(st.Pos))
	lateral := math.Hypot(local[0], local[1])
	max := g.Ship().Speed

	// where on the axis to aim: just outside the mouth, never further out than
	// the ship already is, and well clear of the hull while it is off the axis
	along := local[2]
	if along > game.StationSize+80 {
		along = game.StationSize + 80
	}
	if lateral > 100 {
		along = game.StationSize + 700
	}
	if along < game.StationSize-30 {
		along = game.StationSize - 30
	}
	aimPoint := st.Pos.Add(normal.Mul(along))

	// slower the further off the axis the ship still is
	cap := max * clamp(lateral/220, 0.10, game.DockSpeedFrac)
	if lateral < 45 {
		cap = max * 0.12
	}

	switch {
	case lateral < 45 && local[2] < game.StationSize+250:
		t.phase = phaseEnter
	case lateral < 100:
		t.phase = phaseAlign
	default:
		t.phase = phaseTravel
	}

	to := aimPoint.Sub(p.Pos)
	if to.Len() < 1 {
		return game.InputState{}
	}
	want := to.Norm()
	in := t.pilot.Aim(g, want)
	in.Accel = holdSpeed(g, want, cap)
	return in
}

// holdSpeed keeps the ship at roughly the given speed, and refuses to push the
// throttle while the nose is still off the carrot.
func holdSpeed(g *game.Game, want render.Vec3, cap float64) float64 {
	fwd := g.Player.Mat.Col(2).Mul(-1)
	aim := fwd.Dot(want)
	switch {
	case g.Player.Speed > cap*1.15:
		return -1
	case aim < 0.90:
		return -1
	case g.Player.Speed < cap*0.85:
		return 1
	}
	return 0
}

// reachable picks a system inside jump range. It prefers a place with the
// opposite kind of economy, which is where the goods in the hold are worth
// most: agricultural worlds pay for machinery and industrial worlds pay for
// food, the same rule a trader learns on the first run.
func (t *Trader) reachable(g *game.Game) (int, bool) {
	gal := galaxy.Get(g.Cmd.Galaxy)
	from := gal.Systems[g.Cmd.System]
	best, bestScore := -1, -1.0
	for _, s := range gal.Systems {
		d := galaxy.Distance(from, s)
		if d <= 0.5 || d > g.Cmd.Fuel || s.ID == g.Cmd.System {
			continue
		}
		score := math.Abs(float64(s.Economy)-float64(from.Economy)) + t.rng.Float64()*2
		if score > bestScore {
			best, bestScore = s.ID, score
		}
	}
	if best < 0 {
		return 0, false
	}
	return best, true
}

// PhaseName reports the docking phase, so runs can be read from a log.
func (t *Trader) PhaseName() string {
	switch t.phase {
	case phaseStandoff:
		return "standoff"
	case phaseAlign:
		return "align"
	case phaseEnter:
		return "enter"
	}
	return "travel"
}

// nearestFoe finds the closest hostile within engagement range.
func (t *Trader) nearestFoe(g *game.Game) *game.Entity {
	var best *game.Entity
	bestD := 1600.0
	// near the station the bot has business to finish: only fight what is
	// actually in the way, otherwise it never docks
	if st := g.World.Station; st != nil && g.Player.Pos.Sub(st.Pos).Len() < 2500 {
		bestD = 900
	}
	for _, e := range g.World.Entities {
		if e.Energy <= 0 || e.Kind == "station" || e.Kind == "planet" {
			continue
		}
		if e.CampaignTag != "" {
			return e // the stage target outranks everything else
		}
		if !e.Hostile && e.Behaviour != "pirate" && e.Behaviour != "thargoid" && e.Behaviour != "police" {
			continue
		}
		if e.Behaviour == "police" && g.Cmd.Legal >= 100 {
			continue // clean record: the law is not the enemy
		}
		if st := g.World.Station; st != nil && e.Pos.Sub(st.Pos).Len() < game.StationSize*3 {
			continue // do not chase anything into the station's lap
		}
		if d := e.Pos.Sub(g.Player.Pos).Len(); d < bestD {
			best, bestD = e, d
		}
	}
	return best
}

// dogfight points at the target and holds a firing distance: close fast, then
// match speed so the nose stays on the hull long enough to shoot.
func (t *Trader) dogfight(g *game.Game, foe *game.Entity) (game.InputState, bool) {
	to := foe.Pos.Sub(g.Player.Pos)
	dist := to.Len()

	// shields going down: run for it, a live trader docks and trades again
	if g.Player.ShieldF < 25 && g.Player.ShieldA < 25 {
		away := to.Mul(-1).Norm()
		in := t.pilot.Aim(g, away)
		in.Accel = 1
		return in, false
	}

	want := to.Norm()
	in := t.pilot.Aim(g, want)
	fwd := g.Player.Mat.Col(2).Mul(-1)
	align := fwd.Dot(want)

	max := g.Ship().Speed
	switch {
	case dist > 2500:
		in.Accel = 1
	case dist > 1200:
		if g.Player.Speed > max*0.6 {
			in.Accel = -1
		} else {
			in.Accel = 1
		}
	case dist > 500:
		if g.Player.Speed > math.Min(190, max*0.4) {
			in.Accel = -1
		}
	case dist < 220:
		in.Accel = -1
	default:
		if g.Player.Speed > math.Min(95, max*0.22) {
			in.Accel = -1
		} else {
			in.Accel = 0
		}
	}
	if align < 0.9 {
		in.Accel = -1
	}
	// never chase a target through the station: keep a low speed near the hull
	if st := g.World.Station; st != nil {
		if d := g.Player.Pos.Sub(st.Pos).Len(); d < 1200 && g.Player.Speed > max*0.25 {
			in.Accel = -1
		}
	}

	if t.Ace {
		angle := math.Acos(clamp(align, -1, 1))
		onTarget := angle*dist < foe.Radius*1.6 || align > 0.995
		return in, onTarget && dist < 4000
	}
	return in, align > 0.99 && dist < 3200
}

// safety is the rule that keeps the bot alive: close to the station and not
// lined up with the slot means point away and brake, whatever else it wanted
// to do. Without it the bot happily chases a pirate into the hull.
func (t *Trader) safety(g *game.Game, in game.InputState) game.InputState {
	st := g.World.Station
	if st == nil {
		return in
	}
	to := st.Pos.Sub(g.Player.Pos)
	d := to.Len()
	if d > game.StationSize*1.9 {
		return in
	}
	local := st.Mat.ApplyT(g.Player.Pos.Sub(st.Pos))
	if math.Hypot(local[0], local[1]) < 45 {
		return in // lined up with the mouth: let it through
	}
	want := g.Player.Pos.Sub(st.Pos)
	if want.Len() < 1 {
		return in
	}
	out := t.pilot.Aim(g, want.Norm())
	out.Accel = -1
	out.Fire = false
	return out
}

// upgrade buys what keeps a commander alive, in the order that pays off: a
// better gun first, then shields, then the rest.
func (t *Trader) upgrade(g *game.Game) []Event {
	var ev []Event
	// a record is a tax on everything else: buy it off where the station can
	if g.Cmd.Legal > 0 && g.PardonAvailable() &&
		g.Cmd.Cash > float64(g.PardonPrice())+1500 {
		return append(ev, Event{Kind: "pardon"})
	}
	c := &g.Cmd
	reserve := 300.0
	buy := func(id string, price float64) {
		if c.Equip[id] || c.Cash < price+reserve || equipIndex(id) < 0 {
			return
		}
		// essential kit is bought even while saving; toys wait for the ship
		if price > t.spendCap && price > 2000 {
			return
		}
		ev = append(ev, Event{Kind: "equip", A: equipIndex(id)})
	}
	// what the story is waiting for comes first: the board says what the next
	// job wants, and a commander who cannot take the job is not a commander
	if q := g.CampaignQuest(); q.Title != "" {
		for _, id := range q.NeedEquip {
			e := galaxy.EquipByID(id)
			if e == nil || c.Equip[id] || equipIndex(id) < 0 {
				continue
			}
			if c.Cash >= float64(e.Price)+reserve {
				ev = append(ev, Event{Kind: "equip", A: equipIndex(id)})
			}
		}
		if q.NeedLaser > c.Laser && g.Ship().MaxLaser >= q.NeedLaser {
			for _, id := range []string{"laserbeam", "lasermilitary", "laserplasma"} {
				e := galaxy.EquipByID(id)
				if e == nil || e.Level != q.NeedLaser {
					continue
				}
				if c.Cash >= float64(e.Price)+reserve {
					ev = append(ev, Event{Kind: "equip", A: equipIndex(id)})
				}
			}
		}
	}
	// guns: the hull has to be able to carry them
	if c.Laser < 1 {
		buy("laserbeam", 1000)
	} else if c.Laser < 2 && g.Ship().MaxLaser >= 2 {
		buy("lasermilitary", 6000)
	} else if c.Laser < 3 && g.Ship().MaxLaser >= 3 {
		buy("laserplasma", 18000)
	}
	if c.Missiles < 3 && c.Cash > 30+reserve {
		ev = append(ev, Event{Kind: "equip", A: equipIndex("missile")})
	}
	// protection
	buy("shieldboost1", 4000)
	buy("extraenergy", 1500)
	buy("shieldboost2", 12000)
	buy("escape", 1000)
	buy("ecm", 600)
	// working kit
	buy("fuelscoop", 525)
	buy("mininglaser", 800)
	buy("miningrig", 2600)
	buy("largebay", 400)
	buy("cargobay2", 9000)
	return ev
}

// equipIndex maps an equipment id to its position in the market list.
func equipIndex(id string) int {
	for i := range galaxy.EquipmentList {
		if galaxy.EquipmentList[i].ID == id {
			return i
		}
	}
	return -1
}

// witchHop is the jump out of witchspace: any system the tank can reach, the nearest
// one first.
func (t *Trader) witchHop(g *game.Game) (int, bool) {
	gal := galaxy.Get(g.Cmd.Galaxy)
	from := gal.Systems[g.Cmd.System]
	best, bestD := -1, math.MaxFloat64
	for _, s := range gal.Systems {
		d := galaxy.Distance(from, s)
		if d <= 0.5 || d > g.Cmd.Fuel {
			continue
		}
		if d < bestD {
			best, bestD = s.ID, d
		}
	}
	if best < 0 {
		return 0, false
	}
	return best, true
}

// nextHop picks the jump that gets the ship closest to the destination, so a
// target several jumps away is reached hop by hop.
func (t *Trader) nextHop(g *game.Game, dest int) (int, bool) {
	gal := galaxy.Get(g.Cmd.Galaxy)
	from := gal.Systems[g.Cmd.System]
	want := gal.Systems[((dest%256)+256)%256]
	best, bestScore := -1, math.MaxFloat64
	for _, s := range gal.Systems {
		d := galaxy.Distance(from, s)
		if d <= 0.1 || d > g.Cmd.Fuel || s.ID == g.Cmd.System {
			continue
		}
		score := galaxy.Distance(s, want) + d*0.05
		if score < bestScore {
			best, bestScore = s.ID, score
		}
	}
	if best < 0 {
		return 0, false
	}
	return best, true
}

// stationRound is the dock round at a human pace: market first, then the shop,
// then the boards, then out. Each phase costs a few seconds of looking at the
// screen, which is most of what a real visit to a station is.
func (t *Trader) stationRound(g *game.Game, frame int) []Event {
	var ev []Event
	t.noticeProgress(g, frame)

	if frame < t.phaseUntil {
		return nil // still reading the screen
	}
	switch t.stationPhase {
	case 0:
		ev = append(ev, t.sellAll(g)...)
		ev = append(ev, t.buyCargo(g)...)
		if g.Cmd.Fuel < g.FuelCap()-0.5 && g.Cmd.Cash >= 20 {
			ev = append(ev, Event{Kind: "refuel"})
		}
		t.stationPhase = 1
		t.phaseUntil = frame + 4*60 + t.rng.Intn(5*60) // four to nine seconds at the market
	case 1:
		// a commander saving for a better hull stops buying gadgets: only
		// what is essential, or whatever is left above the ship fund
		t.spendCap = t.gearBudget(g)
		ev = append(ev, t.upgrade(g)...)
		if id, ok := t.wantedShip(g); ok {
			if e, bought := t.buyShip(g, id, frame); bought {
				ev = append(ev, e)
			}
		}
		t.stationPhase = 2
		t.phaseUntil = frame + 5*60 + t.rng.Intn(6*60) // and longer at the outfitters
	case 2:
		ev = append(ev, t.takeWork(g, frame)...)
		t.stationPhase = 3
		t.phaseUntil = frame + 3*60 + t.rng.Intn(4*60) // reading the board
	default:
		t.dest = -1
		switch {
		case g.Cmd.Campaign.Active && g.Cmd.Campaign.Target != g.Cmd.System:
			t.dest = g.Cmd.Campaign.Target
		case g.Cmd.Mission.Kind != "" && g.Cmd.Mission.System != g.Cmd.System:
			t.dest = g.Cmd.Mission.System
		default:
			if id, ok := t.contractTarget(g); ok {
				t.dest = id
			} else if id, ok := t.reachable(g); ok {
				t.questGood = -1
				t.dest = id
			}
		}
		// nothing to fly to means nothing to take off for: a commander who is
		// already where the work is stays put instead of bouncing off the pad
		if t.dest < 0 || t.dest == g.Cmd.System {
			t.stationPhase = 0
			t.phaseUntil = frame + 3*60 + t.rng.Intn(5*60)
			t.dest = -1
			return ev
		}
		t.phaseUntil = frame + 60 + t.rng.Intn(2)*60
		t.stationPhase = 0
		ev = append(ev, Event{Kind: "launch"})
	}
	return ev
}

// sellAll empties the hold of anything worth selling.
func (t *Trader) sellAll(g *game.Game) []Event {
	var ev []Event
	c := &g.Cmd
	goods := make([]int, 0, len(c.Cargo))
	for good := range c.Cargo {
		goods = append(goods, good)
	}
	sort.Ints(goods)
	for _, good := range goods {
		qty := c.Cargo[good]
		if qty <= 0 || (good == t.questGood && c.Campaign.Active) {
			continue
		}
		if good < len(g.Market) && float64(g.Market[good].Sell) > t.cost[good]*1.02 {
			ev = append(ev, Event{Kind: "sell", A: good, B: qty})
			delete(t.cost, good)
		}
	}
	return ev
}

// buyCargo fills the hold with whatever is cheapest against its base price.
func (t *Trader) buyCargo(g *game.Game) []Event {
	var ev []Event
	c := &g.Cmd
	room := c.CargoCap - game.CargoUsed(*c)
	if room <= 0 || len(g.Market) == 0 {
		return nil
	}
	best, bestRatio, price := -1, math.MaxFloat64, 0
	for i, m := range g.Market {
		if i >= len(galaxy.Commodities) || m.Qty <= 0 || float64(m.Price) > c.Cash-20 || m.Price <= 0 {
			continue
		}
		ratio := float64(m.Price) / math.Max(1, galaxy.Commodities[i].Base)
		if ratio < bestRatio {
			best, bestRatio, price = i, ratio, m.Price
		}
	}
	if best < 0 || price <= 0 {
		return nil
	}
	n := room
	if n > 10 {
		n = 10
	}
	if afford := int(c.Cash-20) / price; n > afford {
		n = afford
	}
	if n > 0 {
		ev = append(ev, Event{Kind: "buy", A: best, B: n})
		t.cost[best] = (t.cost[best]*float64(c.Cargo[best]) + float64(price*n)) / float64(c.Cargo[best]+n)
	}
	return ev
}

// takeWork accepts a campaign stage, a 1984 contract or a board job.
func (t *Trader) takeWork(g *game.Game, frame int) []Event {
	var ev []Event
	c := &g.Cmd
	if kind := g.MissionOffer(); kind != "" {
		switch kind {
		case "constrictor":
			ev = append(ev, Event{Kind: "mission", A: 0})
			t.note(g, frame, "took the Shrike contract")
		case "documents":
			if c.Equip["galdrive"] {
				ev = append(ev, Event{Kind: "mission", A: 1})
				t.note(g, frame, "took the documents run")
			}
		}
	}
	if g.CampaignOffer() && !t.TradeOnly {
		ev = append(ev, Event{Kind: "campaign"})
		if q := g.CampaignQuest(); q.Kind == "deliver" {
			t.questGood = q.Good
		}
		t.note(g, frame, "accepted campaign stage "+itoa(g.Cmd.Campaign.Stage+1))
	}
	// fill the contract slots: a working commander flies with three jobs on
	// the board, not one
	for len(c.Contracts) < 3 && len(g.Offers) > 0 {
		pick := 0
		for i := 1; i < len(g.Offers); i++ {
			if g.Offers[i].Pay > g.Offers[pick].Pay {
				pick = i
			}
		}
		ev = append(ev, Event{Kind: "contract", A: pick})
		t.note(g, frame, "took a board job: "+g.ContractLabel(g.Offers[pick]))
		g.Offers = append(g.Offers[:pick], g.Offers[pick+1:]...)
	}
	return ev
}

// shipGoal is the hull the commander is saving for: a faster one first, and a
// real fighter once the story turns serious. It is the plan, not the purchase,
// so saving starts long before the money is there.
func (t *Trader) shipGoal(g *game.Game) (string, bool) {
	c := &g.Cmd
	switch c.Ship {
	case "cobra3":
		return "asp", true
	case "asp":
		if c.Campaign.Stage >= 4 {
			return "ferdelance", true
		}
	}
	return "", false
}

// wantedShip reports the goal only when the commander can actually pay.
func (t *Trader) wantedShip(g *game.Game) (string, bool) {
	id, ok := t.shipGoal(g)
	if !ok {
		return "", false
	}
	if float64(ShipPrice(id)-tradeIn(g)) <= g.Cmd.Cash-5000 {
		return id, true
	}
	return "", false
}

// buyShip trades up and writes it down.
func (t *Trader) buyShip(g *game.Game, id string, frame int) (Event, bool) {
	idx := shipIndex(id)
	if idx < 0 {
		return Event{}, false
	}
	cost := ShipPrice(id) - tradeIn(g)
	t.note(g, frame, "traded the hull for a "+ShipName(id)+" ("+itoa(cost)+" CR to pay)")
	return Event{Kind: "ship", A: idx}, true
}

// noticeProgress writes down what actually changed: stages, hull, guns, kit
// and the money milestones a player would notice.
func (t *Trader) noticeProgress(g *game.Game, frame int) {
	c := &g.Cmd
	if c.Campaign.Stage != t.lastStage {
		if c.Campaign.Stage > 0 {
			t.note(g, frame, "campaign stage "+itoa(c.Campaign.Stage)+" done")
		}
		t.lastStage = c.Campaign.Stage
	}
	if t.lastShip != "" && c.Ship != t.lastShip {
		t.note(g, frame, "now flying a "+g.Ship().Name)
	}
	t.lastShip = c.Ship
	if c.Laser > t.lastLaser {
		t.note(g, frame, "fitted a "+game.LaserName[c.Laser])
		t.lastLaser = c.Laser
	}
	if n := len(c.Equip); n > t.lastEquip && t.lastEquip > 0 {
		t.note(g, frame, "bought new equipment ("+itoa(n)+" items fitted)")
	}
	t.lastEquip = len(c.Equip)
	if n := len(c.Contracts); n < t.lastContracts {
		t.note(g, frame, "a contract paid out, cash "+itoa(int(c.Cash)))
	}
	t.lastContracts = len(c.Contracts)
	for _, mark := range []int{10000, 50000, 100000, 200000} {
		if c.Cash >= float64(mark) && t.cashMark < mark {
			t.note(g, frame, "cash passed "+itoa(mark))
			t.cashMark = mark
		}
	}
}

func (t *Trader) note(g *game.Game, frame int, what string) {
	t.log = append(t.log, itoa(frame/60)+"s: "+what)
}

// Journal is the story of the run.
func (t *Trader) Journal() []string { return t.log }

// gearBudget is what is left over after the next hull is paid for. A commander
// who wants a warship for the finale saves first and shops later.
func (t *Trader) gearBudget(g *game.Game) float64 {
	if id, ok := t.wantedShip(g); ok {
		cost := float64(ShipPrice(id) - tradeIn(g))
		left := g.Cmd.Cash - cost - 5000
		if left < 0 {
			return 0
		}
		return left
	}
	return g.Cmd.Cash
}

// spawnDepth is how many nodes away the nearest fight is. A branch that never
// reaches one is 99.
func spawnDepth(id string, depth int) int {
	if id == "" || depth < 0 {
		return 99
	}
	n := game.DialogueNode(id)
	if n == nil {
		return 99
	}
	for _, e := range n.OnEnter {
		if e.Kind == game.FxSpawn {
			return 0
		}
	}
	best := 99
	for _, o := range n.Options {
		for _, e := range o.Do {
			if e.Kind == game.FxSpawn && best > 1 {
				best = 1
			}
		}
		if d := spawnDepth(o.Next, depth-1); d+1 < best {
			best = d + 1
		}
	}
	return best
}
