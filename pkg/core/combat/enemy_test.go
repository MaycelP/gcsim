package combat

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/info"
)

// Enemy must return nil for any index outside the enemy list, len(enemies) included.
func TestEnemyIndexOutOfRange(t *testing.T) {
	c := newCombatCtrl()
	trg := &testtarg{typ: info.TargettableEnemy, hdlr: c, alive: true}
	c.AddEnemy(trg)

	if got := c.Enemy(0); got != trg {
		t.Errorf("Enemy(0): expected the only enemy, got %v", got)
	}

	for _, i := range []int{-1, c.EnemyCount(), c.EnemyCount() + 1} {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("Enemy(%v) with %v enemy panicked: %v", i, c.EnemyCount(), r)
				}
			}()
			if got := c.Enemy(i); got != nil {
				t.Errorf("Enemy(%v) with %v enemy: expected nil, got %v", i, c.EnemyCount(), got)
			}
		}()
	}
}
