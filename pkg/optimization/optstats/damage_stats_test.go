package optstats

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func init() {
	testhelper.RegisterTestCharacter()
	testhelper.RegisterTestWeapon()
}

// enemyTarget only needs to report its type for OptimizerDmgStat
type enemyTarget struct {
	info.Target
}

func (e *enemyTarget) Type() info.TargettableType { return info.TargettableEnemy }

func TestOptimizerDmgStatWeakPointAlwaysCrits(t *testing.T) {
	c, err := core.New(core.Opt{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.AddChar(testhelper.DefaultProfile(testhelper.TestCharKey, testhelper.TestWeaponKey)); err != nil {
		t.Fatal(err)
	}

	collector, err := OptimizerDmgStat(c)
	if err != nil {
		t.Fatal(err)
	}

	const cr, cd = 0.5, 1.0
	newAtk := func(weakPoint bool) *info.AttackEvent {
		atk := &info.AttackEvent{
			Info: info.AttackInfo{ActorIndex: 0, HitWeakPoint: weakPoint},
		}
		atk.Snapshot.Stats[attributes.CR] = cr
		atk.Snapshot.Stats[attributes.CD] = cd
		return atk
	}
	trg := &enemyTarget{}

	// weak point: 100 * (1 + CD) = 200, and Crit Rate adds nothing
	c.Events.Emit(event.OnEnemyDamage, trg, newAtk(true), 200.0, true)
	got := collector.Flush(c).ExpectedDmgCumu[0]
	if math.Abs(got-200) > 1e-9 {
		t.Errorf("expecting weak point hit to count as 200 expected damage, got %v", got)
	}

	// an ordinary hit (crit or not) still counts as base * (1 + CR * CD) = 150
	c.Events.Emit(event.OnEnemyDamage, trg, newAtk(false), 200.0, true)
	c.Events.Emit(event.OnEnemyDamage, trg, newAtk(false), 100.0, false)
	got = collector.Flush(c).ExpectedDmgCumu[0]
	if math.Abs(got-500) > 1e-9 {
		t.Errorf("expecting 200 + 150 + 150 = 500 expected damage, got %v", got)
	}
}
