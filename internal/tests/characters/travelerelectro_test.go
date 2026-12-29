package characters

import (
	"fmt"
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/traveler/electro/aether"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// travelerElectroAmuletCases is Lightning Blade's talent table, "Energy Regeneration: X Per Amulet":
// 3 at Lv1-3, 3.5 at Lv4-6 and 4 from Lv7. C5 raises Lightning Blade's level by 3.
var travelerElectroAmuletCases = []struct {
	talent int
	cons   int
	want   float64
}{
	{1, 0, 3},
	{3, 0, 3},
	{4, 0, 3.5},
	{6, 0, 3.5},
	{7, 0, 4},
	{10, 0, 4},
	{1, 5, 3.5},
	{3, 5, 3.5},
	{4, 5, 4},
	{10, 5, 4},
}

// One Abundance Amulet of Lightning Blade restores the Energy of the skill's current level.
func TestTravelerElectroAmuletEnergy(t *testing.T) {
	for _, tc := range travelerElectroAmuletCases {
		t.Run(fmt.Sprintf("talent%v_c%v", tc.talent, tc.cons), func(t *testing.T) {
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
			// full Energy keeps C4 (amulet Energy doubled below 35% Energy) out of the test
			char := c.Player.ByIndex(idx)
			char.Energy = char.EnergyMax

			var gains []float64
			c.Events.Subscribe(event.OnEnergyChange, func(args ...any) {
				if args[3].(string) == "abundance-amulet" {
					gains = append(gains, args[2].(float64))
				}
			}, "traveler-electro-test-amulet-energy")
			advanceCoreFrame(c)

			if err := c.Player.Exec(action.ActionSkill, keys.AetherElectro, map[string]int{"hits": 1}); err != nil {
				t.Fatalf("skill failed: %v", err)
			}
			for range 150 {
				advanceCoreFrame(c)
			}
			if len(gains) != 1 {
				t.Fatalf("expected 1 amulet pickup, got %v", gains)
			}
			if math.Abs(gains[0]-tc.want) > 1e-9 {
				t.Errorf("one amulet should restore %v Energy, got %v", tc.want, gains[0])
			}
		})
	}
}
