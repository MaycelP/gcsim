package characters

import (
	"fmt"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/traveler/electro/aether"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// Energy per Amulet follows the Skill level: 3 at Lv1-3, 3.5 at Lv4-6, 4 from Lv7.
func TestTravelerElectroAmuletEnergyFollowsSkillLevel(t *testing.T) {
	cases := []struct {
		talent int
		cons   int
		want   float64 // per amulet
	}{
		{1, 0, 3},
		{3, 0, 3},
		{4, 0, 3.5},
		{6, 0, 3.5},
		{7, 0, 4},
		{10, 0, 4},
		{1, 5, 3.5}, // Lv. 4 with C5
		{3, 5, 3.5}, // Lv. 6 with C5
		{4, 5, 4},   // Lv. 7 with C5
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("talent %v cons %v", tc.talent, tc.cons), func(t *testing.T) {
			c, trg := makeCore(1)
			prof := testhelper.DefaultProfile(keys.AetherElectro, testhelper.TestWeaponKey)
			prof.Talents.Skill = tc.talent
			prof.Base.Cons = tc.cons
			idx, err := c.AddChar(prof)
			if err != nil {
				t.Fatalf("error adding char: %v", err)
			}
			c.Player.SetActive(idx)
			if err := c.Init(); err != nil {
				t.Fatalf("error initializing core: %v", err)
			}
			c.Combat.DefaultTarget = trg[0].Key()
			// keep Energy above 35% so C4 does not double the amulet energy
			c.Player.ByIndex(idx).Energy = 60

			got := -1.0
			c.Events.Subscribe(event.OnEnergyChange, func(args ...any) {
				if args[3].(string) == "abundance-amulet" {
					got = args[2].(float64)
				}
			}, "amulet-check")
			advanceCoreFrame(c)

			// one blade hits, one amulet
			c.Player.Exec(action.ActionSkill, keys.AetherElectro, map[string]int{"hits": 1})
			for range 200 {
				advanceCoreFrame(c)
			}
			if got != tc.want {
				t.Errorf("energy from 1 Abundance Amulet: got %v, want %v", got, tc.want)
			}
		})
	}
}
