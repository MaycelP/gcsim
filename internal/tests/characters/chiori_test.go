package characters

import (
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/bennett"
	_ "github.com/genshinsim/gcsim/internal/characters/chiori"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// A1: swapping Chiori out during the window triggers neither Tapestry nor
// Tailoring, nor the C6 cooldown reduction tied to them.
func TestChioriNoTailoringWhenSwappedOut(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Chiori, testhelper.TestWeaponKey)
	prof.Base.Cons = 6
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	if _, err := c.AddChar(testhelper.DefaultProfile(keys.Bennett, testhelper.TestWeaponKey)); err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()

	p := make(map[string]int)
	execWhenReady(t, c, action.ActionSkill, keys.Chiori, p)
	start := c.F
	execWhenReady(t, c, action.ActionSwap, keys.Bennett, p)
	if c.F-start >= 26+78 {
		t.Fatalf("swap at %v did not happen inside the A1 window", c.F-start)
	}
	for c.F-start < 200 {
		advanceCoreFrame(c)
	}

	if c.Player.Active() == idx {
		t.Fatalf("expected Chiori to be off-field")
	}
	if c.Player.WeaponInfuseIsActive(idx, "chiori-tailoring") {
		t.Errorf("expected no Tailoring Geo infusion after swapping out during the A1 window")
	}
	// 16s cooldown; C6 would cut 12s of it if A1 had triggered
	if cd := c.Player.ByIndex(idx).Cooldown(action.ActionSkill); cd < 16*60-200 {
		t.Errorf("expected no C6 cooldown reduction, skill cooldown is %v", cd)
	}
}
