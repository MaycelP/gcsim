package characters

import (
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/kazuha"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// C4: When Kaedehara Kazuha's Energy is lower than 45, pressing or holding
// Chihayaburu regenerates 3 or 4 Energy for him, respectively.
func TestKazuhaC4SkillEnergy(t *testing.T) {
	cases := []struct {
		name   string
		cons   int
		hold   int
		start  float64
		expect float64
	}{
		{"c4 press below 45", 4, 0, 0, 3},
		{"c4 hold below 45", 4, 1, 0, 4},
		{"c4 press at 45", 4, 0, 45, 45},
		{"c3 press below 45", 3, 0, 0, 0},
	}
	for _, tc := range cases {
		// no enemies, so no particles: only C4 can change Energy
		c, _ := makeCore(0)
		prof := testhelper.DefaultProfile(keys.KaedeharaKazuha, testhelper.TestWeaponKey)
		prof.Base.Cons = tc.cons
		idx, err := c.AddChar(prof)
		if err != nil {
			t.Fatalf("%v: error adding char: %v", tc.name, err)
		}
		c.Player.SetActive(idx)
		if err := c.Init(); err != nil {
			t.Fatalf("%v: error initializing core: %v", tc.name, err)
		}
		advanceCoreFrame(c)

		char := c.Player.ByIndex(idx)
		char.Energy = tc.start

		if err := c.Player.Exec(action.ActionSkill, keys.KaedeharaKazuha, map[string]int{"hold": tc.hold}); err != nil {
			t.Fatalf("%v: skill failed: %v", tc.name, err)
		}
		for range 120 {
			advanceCoreFrame(c)
		}
		if char.Energy != tc.expect {
			t.Errorf("%v: expected Energy %v, got %v", tc.name, tc.expect, char.Energy)
		}
	}
}
