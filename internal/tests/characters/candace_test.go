package characters

import (
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/candace"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// The perfect=1 hold skips the 55 frame charge windup, so the earliest cancel
// and the cooldown start move up by the same amount.
func TestCandacePerfectHoldSavesWindup(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Candace, testhelper.TestWeaponKey)
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()

	execWhenReady(t, c, action.ActionSkill, keys.Candace, map[string]int{"perfect": 1})
	start := c.F
	cdAt40 := 0
	for !c.Player.CanQueueNextAction() {
		advanceCoreFrame(c)
		if c.F-start == 40 {
			cdAt40 = c.Player.ByIndex(idx).Cooldown(action.ActionSkill)
		}
		if c.F-start > 200 {
			t.Fatalf("action never finished")
		}
	}
	elapsed := c.F - start

	// full hold: earliest cancel at 110, cooldown starts at 89; perfect hold is 55 frames earlier
	if elapsed > 60 {
		t.Errorf("expected perfect hold to be cancellable about 55 frames after use, got %v", elapsed)
	}
	if cdAt40 <= 0 {
		t.Errorf("expected perfect hold cooldown to have started by frame 40 (34 = 89 - 55), cooldown was %v", cdAt40)
	}
}
