package songofdayspast

import (
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/bennett"
	_ "github.com/genshinsim/gcsim/internal/characters/xiangling"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func init() {
	testhelper.RegisterTestWeapon()
}

// makeTwoWearers builds a core with Bennett (index 0) and Xiangling (index 1),
// both wearing Song of Days Past 4pc, with Bennett on field.
func makeTwoWearers(t *testing.T) *core.Core {
	t.Helper()
	c, err := core.New(core.Opt{Seed: 1, Debug: true})
	if err != nil {
		t.Fatalf("error creating core: %v", err)
	}
	for _, k := range []keys.Char{keys.Bennett, keys.Xiangling} {
		if _, err := c.AddChar(testhelper.DefaultProfile(k, testhelper.TestWeaponKey)); err != nil {
			t.Fatalf("error adding char %v: %v", k, err)
		}
	}
	c.Player.SetActive(0)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	for _, char := range c.Player.Chars() {
		s, err := NewSet(c, char, 4, nil)
		if err != nil {
			t.Fatalf("error creating set: %v", err)
		}
		if err := s.Init(); err != nil {
			t.Fatalf("error initializing set: %v", err)
		}
	}
	return c
}

// With two wearers there is still one effect: each hit gets 8% once and uses one of the
// 5 charges.
func TestSoDPTwoWearersApplyWavesOncePerHit(t *testing.T) {
	c := makeTwoWearers(t)

	// one wearer heals 1000: Yearning for 6s, then Waves of Days Past
	c.Events.Emit(event.OnHeal, &info.HealInfo{Caller: 0, Target: 0, Message: "test"}, 0, 1000.0, 0.0, 1000.0)
	for range 6 * 60 {
		c.F++
		c.Tasks.Run()
	}
	if c.Status.Duration(wavesOfDaysPastKey) == 0 {
		t.Fatalf("expected Waves of Days Past to be active after Yearning expired")
	}

	for i := 1; i <= 5; i++ {
		ae := &info.AttackEvent{Info: info.AttackInfo{
			ActorIndex: 0,
			Abil:       "test",
			AttackTag:  attacks.AttackTagNormal,
		}}
		c.Events.Emit(event.OnEnemyHit, nil, ae)
		if math.Abs(ae.Info.FlatDmg-80) > 1e-6 {
			t.Errorf("hit %v: expected 80 added (8%% of 1000 healing), got %v", i, ae.Info.FlatDmg)
		}
		if left := c.Flags.Custom[wavesOfDaysPastKey]; left != float64(5-i) {
			t.Errorf("hit %v: expected %v charges left, got %v", i, 5-i, left)
		}
	}

	ae := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: 0, Abil: "test", AttackTag: attacks.AttackTagNormal}}
	c.Events.Emit(event.OnEnemyHit, nil, ae)
	if ae.Info.FlatDmg != 0 {
		t.Errorf("expected no bonus on the 6th hit, got %v", ae.Info.FlatDmg)
	}
}
