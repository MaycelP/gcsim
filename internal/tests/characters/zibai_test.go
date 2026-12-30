package characters

import (
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/xingqiu"
	_ "github.com/genshinsim/gcsim/internal/characters/zibai"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// makeZibaiCore: Zibai (active) and Xingqiu; Moonsign level is 1 + partnerMoonsign.
func makeZibaiCore(t *testing.T, partnerMoonsign int) (*core.Core, int) {
	t.Helper()
	c, trg := makeCore(1)
	idx, err := c.AddChar(testhelper.DefaultProfile(keys.Zibai, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	partner, err := c.AddChar(testhelper.DefaultProfile(keys.Xingqiu, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	err = c.Init()
	if err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Player.ByIndex(partner).Moonsign = partnerMoonsign
	c.Combat.DefaultTarget = trg[0].Key()
	advanceCoreFrame(c)
	return c, idx
}

// The 35 Radiance from party Lunar-Crystallize needs Ascendant Gleam (Moonsign 2+).
func TestZibaiLunarCrystallizeRadianceNeedsAscendantGleam(t *testing.T) {
	for _, tc := range []struct {
		name            string
		partnerMoonsign int
		want            float64
	}{
		{"nascent gleam", 0, 0},
		{"ascendant gleam", 1, 35},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, idx := makeZibaiCore(t, tc.partnerMoonsign)
			execWhenReady(t, c, action.ActionSkill, keys.Zibai, nil)
			for range 30 {
				advanceCoreFrame(c)
			}

			char := c.Player.ByIndex(idx)
			radiance := func() float64 {
				v, err := char.Condition([]string{"radiance"})
				if err != nil {
					t.Fatalf("radiance condition: %v", err)
				}
				return v.(float64)
			}

			before := radiance()
			trg, ok := c.Combat.Enemy(0).(*enemy.Enemy)
			if !ok {
				t.Fatalf("expected an enemy target")
			}
			c.Events.Emit(event.OnLunarCrystallize, trg, &info.AttackEvent{})
			got := radiance() - before
			if math.Abs(got-tc.want) > 1e-9 {
				t.Errorf("Moonsign level %v: expected %v radiance from a party Lunar-Crystallize, got %v",
					c.Player.GetMoonsignLevel(), tc.want, got)
			}
		})
	}
}
