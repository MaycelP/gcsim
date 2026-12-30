package characters

import (
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/lyney"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// Lyney C4: only a Pyro Charged Attack decreases Pyro RES. An uncharged Aimed Shot is Physical.
func TestLyneyC4NeedsPyroChargedAttack(t *testing.T) {
	for _, tc := range []struct {
		name string
		hold int
		want bool
	}{
		{name: "physical aimed shot", hold: attacks.AimParamPhys, want: false},
		{name: "charge level 1 aimed shot (pyro)", hold: attacks.AimParamLv1, want: true},
	} {
		c, trg := makeCore(1)
		prof := testhelper.DefaultProfile(keys.Lyney, testhelper.TestWeaponKey)
		prof.Base.Cons = 4
		idx, err := c.AddChar(prof)
		if err != nil {
			t.Fatalf("error adding char: %v", err)
		}
		c.Player.SetActive(idx)
		if err := c.Init(); err != nil {
			t.Fatalf("error initializing core: %v", err)
		}
		c.Combat.DefaultTarget = trg[0].Key()
		advanceCoreFrame(c)

		if err := c.Player.Exec(action.ActionAim, keys.Lyney, map[string]int{"hold": tc.hold}); err != nil {
			t.Fatalf("%v: error using aimed shot: %v", tc.name, err)
		}
		// hitmark 15 or 72 frames + 10 frames travel
		for range 100 {
			advanceCoreFrame(c)
		}

		if got := trg[0].ResistModIsActive("lyney-c4"); got != tc.want {
			t.Errorf("%v: expected C4 Pyro RES decrease active = %v, got %v", tc.name, tc.want, got)
		}
	}
}
