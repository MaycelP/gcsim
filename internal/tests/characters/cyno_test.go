package characters

import (
	"errors"
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/cyno"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// HitlagHaltFrames is in frames; config.yml gives hitlag in seconds.
func TestCynoNormalAttackHitlagInFrames(t *testing.T) {
	c, trg := makeCore(1)
	idx, err := c.AddChar(testhelper.DefaultProfile(keys.Cyno, testhelper.TestWeaponKey))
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

	got := make(map[string]float64)
	c.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		ae := args[1].(*info.AttackEvent)
		got[ae.Info.Abil] = math.Max(got[ae.Info.Abil], ae.Info.HitlagHaltFrames)
	}, "test-hitlag")

	exec := func(a action.Action) {
		for range 2000 {
			err := c.Player.ReadyCheck(a, keys.Cyno, nil)
			if err == nil {
				err = c.Player.Exec(a, keys.Cyno, nil)
			}
			if err == nil {
				return
			}
			if errors.Is(err, player.ErrActionNotReady) || errors.Is(err, player.ErrPlayerNotReady) || errors.Is(err, player.ErrActionNoOp) {
				advanceCoreFrame(c)
				continue
			}
			t.Fatalf("encountered unexpected error: %v", err)
		}
		t.Fatalf("action %v never became ready", a)
	}

	for range 4 {
		exec(action.ActionAttack)
	}
	exec(action.ActionBurst)
	for range 5 {
		exec(action.ActionAttack)
	}
	for range 120 {
		advanceCoreFrame(c)
	}

	want := map[string]float64{
		"Normal 0":                0.01 * 60,
		"Normal 1":                0.06 * 60,
		"Normal 2":                0.02 * 60,
		"Normal 3":                0.04 * 60,
		"Pactsworn Pathclearer 0": 0.01 * 60,
		"Pactsworn Pathclearer 1": 0.01 * 60,
		"Pactsworn Pathclearer 2": 0.03 * 60,
		"Pactsworn Pathclearer 3": 0.03 * 60,
		"Pactsworn Pathclearer 4": 0.05 * 60,
	}
	for abil, w := range want {
		v, ok := got[abil]
		if !ok {
			t.Errorf("%v did not hit", abil)
			continue
		}
		if math.Abs(v-w) > 1e-9 {
			t.Errorf("%v: expected HitlagHaltFrames %v, got %v", abil, w, v)
		}
	}
}
