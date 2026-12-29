package game

import (
	"strings"
	"testing"
)

// Police arrive for an inspection, not for a fight: baseShip marks them hostile
// and the hail was over before it began.
func TestPoliceHailArrivesPeaceful(t *testing.T) {
	g := newGameMode(ModeAdvanced)
	g.Launch()
	g.World.Entities = nil
	g.spawnPolice(1)
	if g.PoliceState != "hail" {
		t.Fatalf("state %q, want hail", g.PoliceState)
	}
	cops := 0
	for _, e := range g.World.Entities {
		if e.Behaviour == "police" {
			cops++
			if e.Hostile {
				t.Fatal("police arrived hostile: the pilot is shot at while complying")
			}
		}
	}
	if cops == 0 {
		t.Fatal("no police spawned")
	}
	// firing first is what turns the stop into a fight
	for _, e := range g.World.Entities {
		if e.Behaviour == "police" {
			g.HitEntity(e, 1, "laser")
		}
	}
	if g.PoliceState != "fight" {
		t.Fatalf("state %q after firing, want fight", g.PoliceState)
	}
	for _, e := range g.World.Entities {
		if e.Behaviour == "police" && !e.Hostile {
			t.Fatal("a policeman who was shot at is still not hostile")
		}
	}
}

// The pass destroys ships and spawns wreckage at the same time; both touch the same
// list, and the list used to be rebuilt from a stale slice.
func TestWreckageSurvivesThePass(t *testing.T) {
	g := newGameMode(ModeAdvanced)
	g.Launch()
	g.World.Entities = nil
	fwd := g.Player.Mat.Col(2).Mul(-1)
	var victim *Entity
	for i := 0; i < 6; i++ {
		p := g.baseShip("sidewinder", g.Player.Pos.Add(fwd.Mul(300+float64(i)*50)), "pirate")
		p.Energy = 1
		g.World.Entities = append(g.World.Entities, p)
		victim = p
	}
	g.HitEntity(victim, 100, "laser")
	g.updateEntities(1.0 / 60.0)

	left := 0
	for _, e := range g.World.Entities {
		if e == victim {
			t.Fatal("the wreck came back into the list")
		}
		if e.Dead {
			t.Fatal("a dead entity was left in the list after the pass")
		}
		if e.Kind == "explosion" || e.Kind == "canister" || e.Kind == "plate" || e.Kind == "capsule" {
			left++
		}
	}
	if left == 0 {
		t.Fatal("the pass threw away everything the wreck spawned")
	}
}

// A jettisoned canister goes out behind the ship, not in front of the nose where the
// scoop picked it straight back up.
func TestJettisonGoesBehind(t *testing.T) {
	g := newGameMode(ModeAdvanced)
	g.Launch()
	g.World.Entities = nil
	g.Cmd.Cargo[0] = 2
	if !g.Jettison() {
		t.Fatal("nothing was jettisoned")
	}
	var can *Entity
	for _, e := range g.World.Entities {
		if e.Kind == "canister" {
			can = e
		}
	}
	if can == nil {
		t.Fatal("no canister in the sky")
	}
	fwd := g.Player.Mat.Col(2).Mul(-1)
	rel := can.Pos.Sub(g.Player.Pos)
	if rel.Dot(fwd) > 0 {
		t.Fatalf("the canister is %.0f ahead of the nose", rel.Dot(fwd))
	}
}

// The arrest message is posted after the world is rebuilt, because the rebuild clears
// the message list; and a clean smuggler still pays the flat fine.
func TestArrestIsSeenAndCosted(t *testing.T) {
	g := newGameMode(ModeAdvanced)
	g.Launch()
	g.Cmd.Legal = 0
	g.Cmd.Cash = 2000
	g.Cmd.Cargo[3] = 2 // slaves
	if !g.Arrest() {
		t.Fatal("arrest refused")
	}
	if g.Cmd.Cash != 1500 {
		t.Fatalf("cash %.0f after a clean-sheet arrest, want 1500 (flat fine)", g.Cmd.Cash)
	}
	if g.Cmd.Cargo[3] != 0 {
		t.Fatal("the contraband is still aboard")
	}
	seen := false
	for _, m := range g.Messages {
		if strings.Contains(m.Text, "ARRESTED") || strings.Contains(m.Text, "АРЕСТ") {
			seen = true
		}
	}
	if !seen {
		t.Fatalf("no arrest message survived the rebuild: %+v", g.Messages)
	}
}

// A kill stage with three ships in the sky wants three kills.
func TestKillStageCountsItsShips(t *testing.T) {
	g := newGameMode(ModeAdvanced)
	g.Launch()
	g.Cmd.Campaign.Stage = 1
	g.Cmd.Campaign.Active = true
	q := QuestAt(1)
	if q.Count < 2 {
		t.Skip("stage 1 is not a multi-kill stage")
	}
	stage := g.Cmd.Campaign.Stage
	for i := 0; i < q.Count-1; i++ {
		g.campaignKill(q.Tag)
		if g.Cmd.Campaign.Stage != stage {
			t.Fatalf("stage advanced after %d of %d kills", i+1, q.Count)
		}
	}
	g.campaignKill(q.Tag)
	if g.Cmd.Campaign.Stage != stage+1 {
		t.Fatalf("stage %d after the last kill, want %d", g.Cmd.Campaign.Stage, stage+1)
	}
}

// A side job's fight is spawned at a dock; launching rebuilds the world and used to
// take the ships with it, leaving the step impossible to finish.
func TestSideJobFightSurvivesLaunch(t *testing.T) {
	g := newGameMode(ModeAdvanced)
	g.Launch()
	g.Cmd.Flags["SIDE_START_clinic"] = true
	g.Cmd.SideStep = map[string]int{"clinic": 1}
	g.Cmd.SideCount = map[string]int{"clinic": 0}
	g.Launch()
	n := 0
	for _, e := range g.World.Entities {
		if e.CampaignTag == "SIDE_CLINIC" && !e.Dead {
			n++
		}
	}
	if n != 2 {
		t.Fatalf("%d side job ships after launch, want 2", n)
	}
}

// The mission kill message names what the fee was, not zero.
func TestMissionKillNamesTheFee(t *testing.T) {
	g := newGameMode(ModeAdvanced)
	g.Launch()
	g.Cmd.Mission = Mission{Kind: MissionConstrictor, Pay: 5000}
	g.missionKill(&Entity{Kind: "ship", Behaviour: "pirate", Mission: true})
	found := false
	for _, m := range g.Messages {
		if strings.Contains(m.Text, "5000") {
			found = true
		}
	}
	if !found {
		t.Fatalf("the message did not say the fee: %+v", g.Messages)
	}
}
