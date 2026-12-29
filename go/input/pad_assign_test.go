package input

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// Every action can be put on the pad and on a stick: a button, an axis, a key. The
// two with no stock button (jettison, sound) are assignable like the rest, and what
// is assigned survives a save and a load.
func TestEveryActionTakesThePad(t *testing.T) {
	DirOverride = t.TempDir()
	defer func() { DirOverride = "" }()
	Reset()
	defer Reset()

	for _, a := range Actions() {
		SetPad(a, PadX)
		if PadButton(a) != PadX {
			t.Fatalf("%s refused a pad button", Name(a))
		}
		if PadDesc(a) == "-" {
			t.Fatalf("%s shows no pad label after binding a button", Name(a))
		}
		SetAxis(a, AxisLY, 1)
		if ax, dir := AxisDir(a); ax != AxisLY || dir != 1 {
			t.Fatalf("%s refused an axis: %d %d", Name(a), ax, dir)
		}
		SetKey(a, int32(ebiten.KeyW))
		SetSecondKey(a, int32(ebiten.KeyW))
	}

	// Jettison and Sound start with no button: bind one, save, reload, read it back
	SetPad(Jettison, PadY)
	SetPad(Sound, PadBack)
	if !Save() {
		t.Fatal("save failed")
	}
	Reset()
	if PadButton(Jettison) == PadY {
		t.Fatal("reset did not clear the binding")
	}
	if !Load() {
		t.Fatal("load failed")
	}
	if PadButton(Jettison) != PadY {
		t.Fatalf("jettison came back as %q, want Y", PadDesc(Jettison))
	}
	if PadButton(Sound) != PadBack {
		t.Fatalf("sound came back as %q, want BACK", PadDesc(Sound))
	}
}
