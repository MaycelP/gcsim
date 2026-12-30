package characters

import (
	"strings"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// Both Charged Attack strikes are Charged Attack DMG.
func TestAlbedoChargeIsChargedAttackDMG(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Albedo, testhelper.TestWeaponKey)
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
	advanceCoreFrame(c)

	hits := 0
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if !strings.HasPrefix(ae.Info.Abil, "Charge ") {
			return
		}
		hits++
		if ae.Info.AttackTag != attacks.AttackTagExtra {
			t.Errorf("expected %v to be a charged attack (AttackTagExtra), got attack tag %v", ae.Info.Abil, ae.Info.AttackTag)
		}
	}, "albedo-charge-tag")

	albedoExec(t, c, action.ActionCharge)
	for range 60 {
		advanceCoreFrame(c)
	}

	if hits != 2 {
		t.Errorf("expected 2 charged attack hits, got %v", hits)
	}
}
