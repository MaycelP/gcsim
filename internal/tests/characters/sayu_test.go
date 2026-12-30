package characters

import (
	"errors"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/sayu"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// The Muji-Muji Daruma acts 7 times: first at 145 frames, then every 90.
func TestSayuDarumaTickCount(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Sayu, testhelper.TestWeaponKey)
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

	ticks := 0
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if ae.Info.Abil == "Muji-Muji Daruma" {
			ticks++
		}
	}, "daruma-count")

	p := make(map[string]int)
	for {
		err := c.Player.ReadyCheck(action.ActionBurst, keys.Sayu, p)
		if err == nil {
			err = c.Player.Exec(action.ActionBurst, keys.Sayu, p)
		}
		if err == nil {
			break
		}
		if !errors.Is(err, player.ErrActionNotReady) && !errors.Is(err, player.ErrPlayerNotReady) {
			t.Fatalf("unexpected error: %v", err)
		}
		advanceCoreFrame(c)
	}
	for range 900 {
		advanceCoreFrame(c)
	}

	if ticks != 7 {
		t.Errorf("expecting 7 Daruma attacks, got %v", ticks)
	}
}
