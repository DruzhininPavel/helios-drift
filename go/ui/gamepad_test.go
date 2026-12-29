package ui

import (
	"testing"

	"heliosdrift/galaxy"
	"heliosdrift/game"
	"heliosdrift/lang"
)

// A pad has one accept button and no B or S: Enter on a market row opens the amount
// box, and the arrows pick the side of the trade.
func TestMarketWorksWithOneButton(t *testing.T) {
	lang.Set("en")
	defer lang.Set("ru")
	g := game.New()
	g.NewGame("PAD")
	g.State = "docked"
	g.Screen = "market"
	g.Cmd.Cash = 10000
	g.Market[0].Qty = 20
	g.Cmd.Cargo[0] = 0
	S.Market = 0
	S.MarketMode = ""

	Key("Enter")
	if S.MarketMode != "buy" || S.MarketQty != 1 {
		t.Fatalf("Enter on a row: mode %q qty %d, want buy 1", S.MarketMode, S.MarketQty)
	}
	Key("ArrowUp")
	Key("ArrowUp")
	if S.MarketQty != 3 {
		t.Fatalf("qty %d after two ups, want 3", S.MarketQty)
	}
	// nothing in the hold yet: the prompt refuses to flip to selling
	Key("ArrowRight")
	if S.MarketMode != "buy" {
		t.Fatalf("flipped to %q with an empty hold", S.MarketMode)
	}
	Key("Enter")
	if g.Cmd.Cargo[0] != 3 {
		t.Fatalf("bought %d tonnes, want 3", g.Cmd.Cargo[0])
	}
	// now there is something to sell: the same button, the other arrow
	Key("Enter")
	if S.MarketMode != "buy" {
		t.Fatalf("second Enter gave mode %q, want buy", S.MarketMode)
	}
	Key("ArrowRight")
	if S.MarketMode != "sell" {
		t.Fatalf("ArrowRight gave mode %q, want sell", S.MarketMode)
	}
	Key("Enter")
	if g.Cmd.Cargo[0] != 2 {
		t.Fatalf("cargo %d after selling one, want 2", g.Cmd.Cargo[0])
	}
}

// The pause screen is a list: left/right pick a row, Enter takes it. Without this a
// pad could only switch the pause off.
func TestPauseMenuWorksWithPad(t *testing.T) {
	lang.Set("en")
	defer lang.Set("ru")
	g := game.New()
	g.NewGame("PAD")
	g.State = "flight"
	g.Screen = "flight"
	g.Overlay = ""

	Key("Escape")
	if g.Overlay != "pause" {
		t.Fatalf("overlay %q after Escape, want pause", g.Overlay)
	}
	if S.PauseOpt != 0 {
		t.Fatalf("pause cursor %d, want it on RESUME", S.PauseOpt)
	}
	Key("ArrowRight")
	if S.PauseOpt != 1 {
		t.Fatalf("pause cursor %d after right, want 1", S.PauseOpt)
	}
	Key("Enter")
	if g.Screen != "help" {
		t.Fatalf("HANDBOOK row opened %q", g.Screen)
	}
	Key("Escape")
	if g.Screen != "flight" || g.Overlay != "pause" {
		t.Fatalf("back from the handbook: screen %q overlay %q", g.Screen, g.Overlay)
	}
	Key("ArrowRight")
	Key("Enter")
	if g.State != "title" {
		t.Fatalf("MAIN MENU row left state %q, want title", g.State)
	}
}

// The death screen is walked with the arrows and taken with Enter: the pad has no
// digits, and without this the only thing it could do was go to the title.
func TestDeathScreenWalksWithArrows(t *testing.T) {
	lang.Set("en")
	defer lang.Set("ru")
	g := game.New()
	g.NewGame("PAD")
	g.State = "dead"
	g.Screen = "launch"
	S.DeadSel = 0

	Key("ArrowDown")
	Key("ArrowDown")
	if S.DeadSel != 2 {
		t.Fatalf("death cursor %d after two downs, want 2", S.DeadSel)
	}
	Key("ArrowUp")
	if S.DeadSel != 1 {
		t.Fatalf("death cursor %d after up, want 1", S.DeadSel)
	}
	Key("ArrowDown")
	Key("Enter")
	if g.State != "title" {
		t.Fatalf("MAIN MENU row left state %q, want title", g.State)
	}
}

// B on a pad is Escape: on the station menu it backs out to the title, with the
// autosave already taken on docking.
func TestStationEscapeGoesToTitle(t *testing.T) {
	lang.Set("en")
	defer lang.Set("ru")
	g := game.New()
	g.NewGame("PAD")
	g.State = "docked"
	g.Screen = "launch"
	Key("Escape")
	if g.State != "title" {
		t.Fatalf("state %q after Escape at the station, want title", g.State)
	}
	if !S.HasSession {
		t.Fatal("the session was not kept for CONTINUE FLIGHT")
	}
}

// The chart jumps on the same tokens the pad sends: h for the cursor's system and g
// for the galactic drive. This is the path the pad action dispatch relies on.
func TestChartHyperspaceOnTokens(t *testing.T) {
	lang.Set("en")
	defer lang.Set("ru")
	g := game.New()
	g.NewGame("PAD")
	g.State = "docked"
	g.Screen = "chart"
	g.Cmd.Fuel = 7
	gal := galaxy.Get(g.Cmd.Galaxy)
	from := gal.Systems[g.Cmd.System]
	target := -1
	for _, s := range gal.Systems {
		if d := galaxy.Distance(from, s); d > 1 && d <= 4 {
			target = s.ID
			break
		}
	}
	if target < 0 {
		t.Skip("no reachable system from here")
	}
	S.ChartCursor = target
	Key("h")
	if g.State != "hyper" {
		t.Fatalf("state %q after h on the chart, want hyper", g.State)
	}
}
