package characters

import (
	"errors"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/amber"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// C6: the ATK buff lasts 10s.
func TestAmberC6Duration(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Amber, testhelper.TestWeaponKey)
	prof.Base.Cons = 6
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

	for {
		err := c.Player.Exec(action.ActionBurst, keys.Amber, nil)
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
	char := c.Player.ByIndex(idx)
	if !char.StatModIsActive("amber-c6") {
		t.Errorf("expected amber-c6 to be active right after the burst")
	}
	// still active just before 10s, gone a little after 10s
	for range 590 {
		advanceCoreFrame(c)
	}
	if !char.StatModIsActive("amber-c6") {
		t.Errorf("expected amber-c6 to be active 590 frames after the burst")
	}
	for range 30 {
		advanceCoreFrame(c)
	}
	if char.StatModIsActive("amber-c6") {
		t.Errorf("expected amber-c6 to have expired 620 frames after the burst (10s duration)")
	}
}
