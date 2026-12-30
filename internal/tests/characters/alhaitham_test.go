package characters

import (
	"errors"
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/alhaitham"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// "Single-Instance DMG: {param1} ATK + {param2} Elemental Mastery"
// Both parts scale with the Burst talent level, not the Skill level.
func TestAlhaithamBurstEMScalesWithBurstLevel(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Alhaitham, testhelper.TestWeaponKey)
	prof.Talents = info.TalentProfile{Attack: 1, Skill: 1, Burst: 10}
	prof.Stats[attributes.EM] = 100
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Errorf("error adding char: %v", err)
		t.FailNow()
	}
	c.Player.SetActive(idx)
	err = c.Init()
	if err != nil {
		t.Errorf("error initializing core: %v", err)
		t.FailNow()
	}
	c.Combat.DefaultTarget = trg[0].Key()
	c.QueueParticle("system", 1000, attributes.NoElement, 0)
	advanceCoreFrame(c)

	char := c.Player.ByIndex(idx)
	em := char.Stat(attributes.EM)
	// Lv10 Burst EM multiplier
	const burstEmLv10 = 1.75104
	want := burstEmLv10 * em

	hits := 0
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if ae.Info.Abil != "Particular Field: Fetters of Phenomena" {
			return
		}
		hits++
		if math.Abs(ae.Info.FlatDmg-want) > 1e-6 {
			t.Errorf("expected burst flat dmg %v (Lv10 burst EM ratio x %v EM), got %v", want, em, ae.Info.FlatDmg)
		}
	}, "alhaitham-burst-em")

	for {
		err := c.Player.Exec(action.ActionBurst, keys.Alhaitham, nil)
		if err == nil {
			break
		}
		if errors.Is(err, player.ErrActionNotReady) || errors.Is(err, player.ErrPlayerNotReady) || errors.Is(err, player.ErrActionNoOp) {
			advanceCoreFrame(c)
			continue
		}
		t.Errorf("encountered unexpected error: %v", err)
		t.FailNow()
	}
	for range 300 {
		advanceCoreFrame(c)
	}

	if hits == 0 {
		t.Errorf("expected burst hits, got none")
	}
}
