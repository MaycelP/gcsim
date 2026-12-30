package characters

import (
	"errors"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/ningguang"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// execNingguangBurst runs burst with the given jade param and returns its error.
func execNingguangBurst(t *testing.T, jade int) (*core.Core, error) {
	t.Helper()
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Ningguang, testhelper.TestWeaponKey)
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

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("burst[jade=%v] panicked: %v", jade, r)
		}
	}()
	p := map[string]int{"jade": jade}
	for range 600 {
		err = c.Player.Exec(action.ActionBurst, keys.Ningguang, p)
		if errors.Is(err, player.ErrActionNotReady) || errors.Is(err, player.ErrPlayerNotReady) || errors.Is(err, player.ErrActionNoOp) {
			advanceCoreFrame(c)
			continue
		}
		return c, err
	}
	t.Fatalf("burst never became ready")
	return c, nil
}

// A jade param above the 6 gem hitmarks must be reported as an invalid param.
func TestNingguangBurstJadeParam(t *testing.T) {
	t.Run("jade=7 is an error", func(t *testing.T) {
		_, err := execNingguangBurst(t, 7)
		if err == nil {
			t.Errorf("expected an invalid param error for burst[jade=7], got none")
		}
	})

	t.Run("jade=6 fires 6 gems", func(t *testing.T) {
		c, err := execNingguangBurst(t, 6)
		if err != nil {
			t.Fatalf("unexpected error for burst[jade=6]: %v", err)
		}
		gems := 0
		c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
			ae, ok := args[1].(*info.AttackEvent)
			if !ok {
				return
			}
			if ae.Info.Abil == "Starshatter" {
				gems++
			}
		}, "ningguang-gem-count")
		for range 200 {
			advanceCoreFrame(c)
		}
		if gems != 6 {
			t.Errorf("expected 6 Starshatter gems, got %v", gems)
		}
	})
}
