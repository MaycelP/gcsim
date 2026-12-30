package characters

import (
	"errors"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/eula"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// A4: the burst's Grimheart stack lasts 18s, so a Hold E right after consumes it.
func TestEulaA4GrimheartStack(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Eula, testhelper.TestWeaponKey)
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

	icewhirl := 0
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if ae.Info.Abil == "Icetide Vortex (Icewhirl)" {
			icewhirl++
		}
	}, "icewhirl-count")

	exec := func(a action.Action, p map[string]int) {
		for {
			err := c.Player.Exec(a, keys.Eula, p)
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

	exec(action.ActionBurst, nil)
	exec(action.ActionSkill, map[string]int{"hold": 1})
	for range 300 {
		advanceCoreFrame(c)
	}

	if icewhirl != 1 {
		t.Errorf("expecting 1 Icewhirl Brand hit from the A4 Grimheart stack, got %v", icewhirl)
	}
}
