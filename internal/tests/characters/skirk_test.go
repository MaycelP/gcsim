package characters

import (
	"errors"
	"slices"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/skirk"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// Outside of Seven-Phase Flash every normal attack has to hit at its hitmark. The 2f windup of N1
// is skipped only if N1 is used out of another normal attack (or the burst); N2 to N5 have none.
func TestSkirkNormalAttackHitmarks(t *testing.T) {
	c, trg := makeCore(1)
	idx, err := c.AddChar(testhelper.DefaultProfile(keys.Skirk, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	advanceCoreFrame(c)

	press := 0
	var hits []int
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		if _, ok := args[1].(*info.AttackEvent); ok {
			hits = append(hits, c.F-press)
		}
	}, "skirk-normal-hits")

	// N1 (from idle) to N5, then N1 again (out of N5)
	want := [][]int{{13}, {7}, {8, 22}, {11}, {35}, {11}}
	p := make(map[string]int)
	for i, w := range want {
		for {
			for !c.Player.CanQueueNextAction() {
				advanceCoreFrame(c)
			}
			err := c.Player.Exec(action.ActionAttack, keys.Skirk, p)
			if err == nil {
				break
			}
			if !errors.Is(err, player.ErrActionNotReady) && !errors.Is(err, player.ErrPlayerNotReady) {
				t.Fatalf("unexpected error on attack %v: %v", i+1, err)
			}
			advanceCoreFrame(c)
		}
		press = c.F
		hits = nil
		for len(hits) < len(w) && c.F < press+100 {
			advanceCoreFrame(c)
		}
		if !slices.Equal(hits, w) {
			t.Errorf("attack %v: expected hits %v frames after the press, got %v", i+1, w, hits)
		}
	}
}
