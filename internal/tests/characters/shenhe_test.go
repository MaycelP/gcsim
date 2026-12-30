package characters

import (
	"errors"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/shenhe"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// The Skill press generates 3 Cryo particles regardless of the number of opponents hit.
func TestShenhePressParticlesMultiTarget(t *testing.T) {
	c, trg := makeCore(2)
	prof := testhelper.DefaultProfile(keys.Shenhe, testhelper.TestWeaponKey)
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

	var cryo float64
	c.Events.Subscribe(event.OnParticleReceived, func(args ...any) {
		p, ok := args[0].(character.Particle)
		if !ok {
			return
		}
		if p.Source == keys.Shenhe.String() && p.Ele == attributes.Cryo {
			cryo += p.Num
		}
	}, "shenhe-particles")

	p := make(map[string]int)
	for {
		err := c.Player.ReadyCheck(action.ActionSkill, keys.Shenhe, p)
		if err == nil {
			err = c.Player.Exec(action.ActionSkill, keys.Shenhe, p)
		}
		if err == nil {
			break
		}
		if !errors.Is(err, player.ErrActionNotReady) && !errors.Is(err, player.ErrPlayerNotReady) {
			t.Fatalf("unexpected error: %v", err)
		}
		advanceCoreFrame(c)
	}
	for range 400 {
		advanceCoreFrame(c)
	}

	if cryo != 3 {
		t.Errorf("expecting 3 Cryo particles from the press, got %v", cryo)
	}
}
