package prototype

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func init() {
	testhelper.RegisterTestCharacter()
}

// After using an Elemental Skill, increases Normal and Charged Attack DMG by 8% for 12s. Max 2 stacks.
// The bonus is a DMG Bonus, not ATK%.
func TestPrototypeStarglitterBuffsNormalAndChargedDmg(t *testing.T) {
	c, err := core.New(core.Opt{})
	if err != nil {
		t.Fatalf("error creating core: %v", err)
	}
	prof := testhelper.DefaultProfile(testhelper.TestCharKey, keys.PrototypeStarglitter)
	prof.Weapon.Refine = 1
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	char := c.Player.ByIndex(idx)

	check := func(tag attacks.AttackTag, wantDmg float64) {
		t.Helper()
		atk := &info.AttackEvent{
			Info: info.AttackInfo{ActorIndex: idx, AttackTag: tag},
		}
		char.ApplyAttackMods(atk, nil)
		if got := atk.Snapshot.Stats[attributes.DmgP]; math.Abs(got-wantDmg) > 1e-9 {
			t.Errorf("tag %v: expected DMG%% bonus %v, got %v", tag, wantDmg, got)
		}
		if got := atk.Snapshot.Stats[attributes.ATKP]; got != 0 {
			t.Errorf("tag %v: expected no ATK%% bonus, got %v", tag, got)
		}
	}

	c.Events.Emit(event.OnSkill)
	check(attacks.AttackTagNormal, 0.08)
	check(attacks.AttackTagExtra, 0.08)
	check(attacks.AttackTagElementalArt, 0)

	c.Events.Emit(event.OnSkill)
	check(attacks.AttackTagNormal, 0.16)

	// max 2 stacks
	c.Events.Emit(event.OnSkill)
	check(attacks.AttackTagNormal, 0.16)
}
