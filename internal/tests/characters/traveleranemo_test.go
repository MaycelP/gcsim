package characters

import (
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/traveler/anemo/aether"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// Gust Surge: Lv1 80.8%/24.8%, Lv10 145.44%/44.64% (Tornado/Additional Elemental).
func TestTravelerAnemoBurstMultipliers(t *testing.T) {
	cases := []struct {
		lvl     int
		tornado float64
		absorb  float64
	}{
		{1, 0.808, 0.248},
		{10, 1.4544, 0.4464},
	}
	for _, tc := range cases {
		c, trg := makeCore(1)
		prof := testhelper.DefaultProfile(keys.AetherAnemo, testhelper.TestWeaponKey)
		prof.Talents.Burst = tc.lvl
		idx, err := c.AddChar(prof)
		if err != nil {
			t.Fatalf("error adding char: %v", err)
		}
		c.Player.SetActive(idx)
		if err := c.Init(); err != nil {
			t.Fatalf("error initializing core: %v", err)
		}
		c.Combat.DefaultTarget = trg[0].Key()

		tornado := 0
		absorbed := 0
		c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
			atk := args[1].(*info.AttackEvent)
			switch atk.Info.Abil {
			case "Gust Surge":
				tornado++
				if math.Abs(atk.Info.Mult-tc.tornado) > 1e-9 {
					t.Errorf("lvl %v: Gust Surge mult %v, want %v", tc.lvl, atk.Info.Mult, tc.tornado)
				}
			case "Gust Surge (Absorbed)":
				absorbed++
				if math.Abs(atk.Info.Mult-tc.absorb) > 1e-9 {
					t.Errorf("lvl %v: Gust Surge (Absorbed) mult %v, want %v", tc.lvl, atk.Info.Mult, tc.absorb)
				}
			}
		}, "gust-surge-check")

		// put a pyro aura on the enemy so the tornado absorbs pyro
		c.QueueAttackEvent(&info.AttackEvent{
			Info: info.AttackInfo{
				Element:    attributes.Pyro,
				Durability: 100,
			},
			Pattern: combat.NewCircleHitOnTarget(info.Point{}, nil, 100),
		}, 0)
		advanceCoreFrame(c)

		c.Player.Exec(action.ActionBurst, keys.AetherAnemo, make(map[string]int))
		for range 600 {
			advanceCoreFrame(c)
		}
		if tornado != 9 {
			t.Errorf("lvl %v: expected 9 Gust Surge hits, got %v", tc.lvl, tornado)
		}
		if absorbed == 0 {
			t.Errorf("lvl %v: expected Gust Surge (Absorbed) hits, got none", tc.lvl)
		}
	}
}
