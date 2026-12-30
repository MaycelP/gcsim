package characters

import (
	"errors"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/aloy"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// A Freeze Bomb or Chillwater Bomblet hit gives 1 Coil stack: with 2 bomblets
// hitting, one skill use gives 3.
func TestAloyFreezeBombGivesCoil(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Aloy, testhelper.TestWeaponKey)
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

	p := map[string]int{"bomblets": 2}
	for {
		err := c.Player.Exec(action.ActionSkill, keys.Aloy, p)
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
	for range 120 {
		advanceCoreFrame(c)
	}

	coils, err := c.Player.ByIndex(idx).Condition([]string{"coil"})
	if err != nil {
		t.Errorf("error reading coil stacks: %v", err)
		t.FailNow()
	}
	if coils != 3 {
		t.Errorf("expected 3 coil stacks (Freeze Bomb + 2 bomblets), got %v", coils)
	}
}
