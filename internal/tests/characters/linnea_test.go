package characters

import (
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/linnea"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// Linnea C1: each consumed Field Catalog stack adds 75% of DEF to Lunar-Crystallize DMG
// (150% per stack, up to 5, for Million Ton Crush). C6 consumes twice the stacks for 150% of
// that increase in total.
func TestLinneaC6FieldCatalogBoost(t *testing.T) {
	cases := []struct {
		cons int
		// expected flat dmg as a multiple of Linnea's DEF
		other   float64
		million float64
	}{
		{cons: 1, other: 0.75, million: 5 * 1.5},
		{cons: 6, other: 1.5 * 0.75, million: 1.5 * 5 * 1.5},
	}
	for _, tc := range cases {
		c, trg := makeCore(1)
		prof := testhelper.DefaultProfile(keys.Linnea, testhelper.TestWeaponKey)
		prof.Base.Cons = tc.cons
		idx, err := c.AddChar(prof)
		if err != nil {
			t.Fatalf("error adding char: %v", err)
		}
		c.Player.SetActive(idx)
		if err := c.Init(); err != nil {
			t.Fatalf("error initializing core: %v", err)
		}
		char := c.Player.ByIndex(idx)

		// grant Field Catalog stacks (C6: max stacks)
		c.Events.Emit(event.OnMoondriftHarmony, trg[0], &info.AttackEvent{})
		def := char.TotalDef(false)

		flat := func(abil string) float64 {
			ae := &info.AttackEvent{
				Info: info.AttackInfo{
					ActorIndex: idx,
					Abil:       abil,
					AttackTag:  attacks.AttackTagReactionLunarCrystallize,
				},
			}
			c.Events.Emit(event.OnSpecialReactionContrib, trg[0], ae)
			return ae.Info.FlatDmg
		}

		if got, want := flat("lunar-crystallize"), tc.other*def; math.Abs(got-want) > 1e-6 {
			t.Errorf("C%v: Lunar-Crystallize flat dmg: expected %.2f (%.4f x DEF), got %.2f (%.4f x DEF)",
				tc.cons, want, tc.other, got, got/def)
		}
		if got, want := flat("Lumi Million Ton Crush"), tc.million*def; math.Abs(got-want) > 1e-6 {
			t.Errorf("C%v: Million Ton Crush flat dmg: expected %.2f (%.4f x DEF), got %.2f (%.4f x DEF)",
				tc.cons, want, tc.million, got, got/def)
		}
	}
}
