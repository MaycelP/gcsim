package klee

import (
	"testing"
	"time"

	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func init() {
	testhelper.RegisterTestWeapon()
}

func advanceFrames(c *core.Core, n int) {
	for range n {
		c.F++
		c.Tick()
	}
}

// Each normal attack hit must use its own entry of attackRadius.
func TestKleeNormalAttackRadius(t *testing.T) {
	c, err := core.New(core.Opt{
		Seed:  time.Now().Unix(),
		Debug: true,
	})
	if err != nil {
		t.Fatalf("error creating core: %v", err)
	}
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
	e := enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 0, Y: 2, R: 1},
	})
	c.Combat.AddEnemy(e)
	c.Combat.DefaultTarget = e.Key()

	prof := testhelper.DefaultProfile(keys.Klee, testhelper.TestWeaponKey)
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}

	got := make(map[string]float64)
	c.Events.Subscribe(event.OnApplyAttack, func(args ...any) {
		ae, ok := args[0].(*info.AttackEvent)
		if !ok || ae.Info.AttackTag != attacks.AttackTagNormal {
			return
		}
		circ, ok := ae.Pattern.Shape.(*info.Circle)
		if !ok {
			t.Errorf("expected %v to be a circle hit", ae.Info.Abil)
			return
		}
		got[ae.Info.Abil] = circ.Radius()
	}, "klee-na-radius-test")

	for range normalHitNum {
		for c.Player.ReadyCheck(action.ActionAttack, keys.Klee, nil) != nil {
			advanceFrames(c, 1)
		}
		if err := c.Player.Exec(action.ActionAttack, keys.Klee, nil); err != nil {
			t.Fatalf("error executing attack: %v", err)
		}
	}
	advanceFrames(c, 120)

	want := map[string]float64{
		"Normal 0": 1,
		"Normal 1": 1,
		"Normal 2": 1.5,
	}
	for abil, r := range want {
		v, ok := got[abil]
		if !ok {
			t.Errorf("%v did not land", abil)
			continue
		}
		if v != r {
			t.Errorf("expected %v to have radius %v, got %v", abil, r, v)
		}
	}
}
