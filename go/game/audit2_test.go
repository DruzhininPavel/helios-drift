package game

import (
	"strings"
	"testing"
)

// Two hits in the same tick both reach PlayerDeath: one death, one line in the log.
func TestDeathIsCountedOnce(t *testing.T) {
	g := newGameMode(ModeAdvanced)
	g.Launch()
	g.Cmd.Equip["escape"] = false
	g.Player.Energy = 1
	before := g.Cmd.Deaths
	g.DamagePlayer(50, true, "laser")
	g.PlayerDeath()
	g.PlayerDeath()
	if g.Cmd.Deaths != before+1 {
		t.Fatalf("deaths %d after two calls, want %d", g.Cmd.Deaths, before+1)
	}
}

// The E.C.M. draws four units of power; it must not empty the capacitor and leave a
// ship flying on nothing.
func TestECMNeedsEnergy(t *testing.T) {
	g := newGameMode(ModeAdvanced)
	g.Launch()
	g.Cmd.Equip["ecm"] = true
	g.Player.Energy = 3
	g.FireECM()
	if g.Player.Energy != 3 {
		t.Fatalf("energy %.1f after a refused E.C.M., want 3", g.Player.Energy)
	}
	g.Player.Energy = 10
	g.FireECM()
	if g.Player.Energy != 6 {
		t.Fatalf("energy %.1f after firing the E.C.M., want 6", g.Player.Energy)
	}
}

// A contract ship pays its own fee in coin and in ink: the toast and the log name the
// same number that landed in the purse.
func TestContractBountyIsNamed(t *testing.T) {
	g := newGameMode(ModeAdvanced)
	g.Launch()
	g.World.Entities = nil
	e := g.baseShip("shrike", g.Player.Pos.Add(g.Player.Mat.Col(2).Mul(-400)), "pirate")
	e.Mission = true
	e.Bounty = 5000
	g.World.Entities = append(g.World.Entities, e)
	cash := g.Cmd.Cash
	g.HitEntity(e, 1e6, "laser")
	if g.Cmd.Cash != cash+5000 {
		t.Fatalf("cash %.0f, want %.0f", g.Cmd.Cash, cash+5000)
	}
	found := false
	for _, m := range g.Messages {
		if strings.Contains(m.Text, "5000") {
			found = true
		}
	}
	if !found {
		t.Fatalf("no toast said 5000: %+v", g.Messages)
	}
}

// A canister that says 240 lives 240 seconds.
func TestCanisterLivesItsOwnLife(t *testing.T) {
	g := newGameMode(ModeAdvanced)
	g.Launch()
	g.World.Entities = nil
	c := &Entity{Kind: "canister", Life: 240, Age: 200, Pos: g.Player.Pos.Add(g.Player.Mat.Col(2).Mul(-900))}
	g.World.Entities = append(g.World.Entities, c)
	g.updateEntities(1.0 / 60.0)
	alive := false
	for _, e := range g.World.Entities {
		if e == c && !e.Dead {
			alive = true
		}
	}
	if !alive {
		t.Fatal("the canister vanished at 200 seconds though its life is 240")
	}
}

// A campaign closed with ESC at the last counter asks again at the station: the ending
// is the ending, not a story that stops one screen short.
func TestMissedEndingIsOfferedAtTheStation(t *testing.T) {
	g := newGameMode(ModeAdvanced)
	g.Launch()
	g.Cmd.Campaign.Stage = CampaignTotal()
	g.Cmd.Campaign.Active = false
	g.Cmd.Ending = ""
	g.dockedAt()
	if g.Screen != "talk" || g.Talk != "c8_after" {
		t.Fatalf("screen %q talk %q after docking, want the ending question", g.Screen, g.Talk)
	}
	// with an ending chosen there is nothing to ask
	g.EndTalk()
	g.Cmd.Ending = "combine"
	g.dockedAt()
	if g.Screen == "talk" {
		t.Fatalf("the ending was asked again after it was chosen: %q", g.Talk)
	}
}

// A question answered at a stage's counter is not asked a second time on coming back.
func TestAnsweredCounterIsNotAskedAgain(t *testing.T) {
	g := newGameMode(ModeAdvanced)
	g.Launch()
	g.Cmd.Campaign.Stage = 1
	g.Cmd.Campaign.Active = true
	g.Cmd.Campaign.Target = g.Cmd.System
	g.Cmd.Campaign.Galaxy = g.Cmd.Galaxy
	g.EnterSystem(g.Cmd.System, "arrive", 9000, false)
	if g.Screen != "talk" {
		t.Fatalf("the ambush counter did not open: screen %q", g.Screen)
	}
	// the pilot answers: whatever the answer is, the question is settled
	g.TalkChoose(0)
	g.EndTalk()
	g.EnterSystem(g.Cmd.System, "arrive", 9000, false)
	if g.Screen == "talk" && g.Talk == "c2_cmdA" {
		t.Fatal("the ambush counter asked its question again after the answer")
	}
}

// The status line says what the job is.
func TestContractSummarySaysWhatItIs(t *testing.T) {
	g := newGameMode(ModeAdvanced)
	g.Launch()
	sys := g.Cmd.System
	g.Cmd.Contracts = []Contract{{Kind: ContractMail, System: sys, Galaxy: g.Cmd.Galaxy}}
	if s := g.ContractSummary(); !strings.HasPrefix(s, "MAIL TO ") {
		t.Fatalf("mail run shown as %q", s)
	}
	g.Cmd.Contracts = []Contract{{Kind: ContractPassenger, System: sys, Galaxy: g.Cmd.Galaxy}}
	if s := g.ContractSummary(); !strings.HasPrefix(s, "PASSENGERS TO ") {
		t.Fatalf("passengers shown as %q", s)
	}
}

// The prompt quotes what the till charges: with a licence the unit is the discounted
// one, and the cash drops by exactly that.
func TestUnitPriceMatchesTheTill(t *testing.T) {
	g := newGameMode(ModeAdvanced)
	g.Launch()
	g.Cmd.Equip["lisence"] = true
	g.Cmd.Flags = map[string]bool{"BOUGHT_LICENSE": true}
	g.Cmd.LicenseSys = g.Cmd.System
	g.Cmd.LicenseGalaxy = g.Cmd.Galaxy
	if len(g.Market) == 0 {
		t.Skip("no market")
	}
	g.Market[0].Qty = 5
	cash := g.Cmd.Cash
	unit := g.UnitBuy(0)
	if unit <= 0 {
		t.Fatalf("unit %d", unit)
	}
	g.Buy(0, 1)
	if g.Cmd.Cash != cash-float64(unit) {
		t.Fatalf("charged %.0f, quoted %d", cash-g.Cmd.Cash, unit)
	}
	if g.UnitSell(0) <= 0 {
		t.Fatal("sell unit is zero")
	}
}

// Burning a wreck does not touch the record: the contract asked for it.
func TestWreckIsNotATraderKill(t *testing.T) {
	g := newGameMode(ModeAdvanced)
	g.Launch()
	g.World.Entities = nil
	e := g.baseShip("python", g.Player.Pos.Add(g.Player.Mat.Col(2).Mul(-400)), "pirate")
	e.Behaviour = "wreck"
	e.Hostile = true
	e.Energy = 1
	g.World.Entities = append(g.World.Entities, e)
	before := g.Cmd.Legal
	g.HitEntity(e, 1e6, "laser")
	if g.Cmd.Legal != before {
		t.Fatalf("legal %d after burning a wreck, was %d", g.Cmd.Legal, before)
	}
}
