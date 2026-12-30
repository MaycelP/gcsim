package characters

import (
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/lisa"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// Lisa C4: the first Lightning Rose attack releases at least 1 bolt, as below C4.
func TestLisaC4FirstLightningRoseAttack(t *testing.T) {
	for _, cons := range []int{3, 4} {
		// the bolt count is random at C4: repeat to cover both outcomes
		for range 20 {
			c, trg := makeCore(3)
			prof := testhelper.DefaultProfile(keys.Lisa, testhelper.TestWeaponKey)
			prof.Base.Cons = cons
			idx, err := c.AddChar(prof)
			if err != nil {
				t.Fatalf("error adding char: %v", err)
			}
			c.Player.SetActive(idx)
			if err := c.Init(); err != nil {
				t.Fatalf("error initializing core: %v", err)
			}
			c.QueueParticle("system", 1000, attributes.NoElement, 0)
			advanceCoreFrame(c)

			// all 3 opponents share a spot: hits on one = bolts released
			bolts := 0
			c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
				e, ok := args[0].(*enemy.Enemy)
				if !ok || e.Key() != trg[0].Key() {
					return
				}
				ae := args[1].(*info.AttackEvent)
				if ae.Info.Abil == "Lightning Rose (Tick)" {
					bolts++
				}
			}, "test-lisa-tick-count")

			if err := c.Player.Exec(action.ActionBurst, keys.Lisa, make(map[string]int)); err != nil {
				t.Fatalf("error using burst: %v", err)
			}
			// first attack is 119 frames after the burst, the second 30 frames later
			for range 125 {
				advanceCoreFrame(c)
			}

			if cons < 4 {
				if bolts != 1 {
					t.Fatalf("C%v: expected 1 bolt from the first Lightning Rose attack, got %v", cons, bolts)
				}
				continue
			}
			if bolts < 1 || bolts > 3 {
				t.Fatalf("C%v: expected 1-3 bolts from the first Lightning Rose attack, got %v", cons, bolts)
			}
		}
	}
}
