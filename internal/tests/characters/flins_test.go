package characters

import (
	"errors"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/flins"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/reactable"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func makeFlinsCore(t *testing.T) (*core.Core, int) {
	t.Helper()
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Flins, testhelper.TestWeaponKey)
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	c.QueueParticle("system", 1000, attributes.NoElement, 0)
	advanceCoreFrame(c)
	return c, idx
}

func execFlins(t *testing.T, c *core.Core, a action.Action) {
	t.Helper()
	for {
		err := c.Player.Exec(a, keys.Flins, nil)
		switch {
		case errors.Is(err, player.ErrActionNotReady) || errors.Is(err, player.ErrPlayerNotReady) || errors.Is(err, player.ErrActionNoOp):
			advanceCoreFrame(c)
		case err == nil:
			return
		default:
			t.Fatalf("encountered unexpected error: %v", err)
		}
	}
}

// The burst CD is 20s.
func TestFlinsBurstCD(t *testing.T) {
	c, idx := makeFlinsCore(t)
	execFlins(t, c, action.ActionBurst)
	if cd := c.Player.ByIndex(idx).Cooldown(action.ActionBurst); cd != 20*60 {
		t.Errorf("expecting burst cd of %v frames, got %v", 20*60, cd)
	}
}

// The 2 extra middle-phase hits need a thundercloud; without one there are only 2.
func TestFlinsBurstMidHitsNeedThundercloud(t *testing.T) {
	for _, tc := range []struct {
		name  string
		cloud bool
		want  int
	}{
		{"no thundercloud", false, 2},
		{"thundercloud", true, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, idx := makeFlinsCore(t)
			c.Player.ByIndex(idx).Moonsign = 2
			if c.Player.GetMoonsignLevel() < 2 {
				t.Fatalf("expecting Ascendant Gleam, got moonsign level %v", c.Player.GetMoonsignLevel())
			}
			mid := 0
			c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
				ae, ok := args[1].(*info.AttackEvent)
				if !ok {
					return
				}
				if ae.Info.Abil == "Cometh the Night (Mid)" {
					mid++
				}
			}, "flins-mid-count")
			if tc.cloud {
				c.Status.Add(reactable.LcKey, 30*60)
			}
			execFlins(t, c, action.ActionBurst)
			for range 300 {
				advanceCoreFrame(c)
			}
			if mid != tc.want {
				t.Errorf("expecting %v middle-phase hits, got %v", tc.want, mid)
			}
		})
	}
}

// The Manifest Flame Charged Attack scales with the Skill talent level.
func TestFlinsManifestFlameChargeUsesSkillLevel(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Flins, testhelper.TestWeaponKey)
	prof.Talents = info.TalentProfile{Attack: 1, Skill: 9, Burst: 1}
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

	mult := -1.0
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if ae.Info.Abil == "Charge" && ae.Info.Element == attributes.Electro {
			mult = ae.Info.Mult
		}
	}, "flins-charge-mult")

	execFlins(t, c, action.ActionSkill)
	for range 30 {
		advanceCoreFrame(c)
	}
	execFlins(t, c, action.ActionCharge)
	for range 120 {
		advanceCoreFrame(c)
	}

	if mult < 0 {
		t.Fatalf("expecting an Electro Charged Attack hit in Manifest Flame, got none")
	}
	const want = 1.95432 // Skill Lv9 "Charged Attack DMG"
	if diff := mult - want; diff > 1e-6 || diff < -1e-6 {
		t.Errorf("expecting Manifest Flame Charged Attack multiplier %v (skill Lv9), got %v", want, mult)
	}
}
