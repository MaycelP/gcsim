package skirk

import (
	"testing"
	"time"

	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func makeC6Skirk(t *testing.T) (*core.Core, *char, *enemy.Enemy) {
	testhelper.RegisterTestWeapon()
	c, _ := core.New(core.Opt{
		Seed:  time.Now().Unix(),
		Debug: true,
	})
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
	e := enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 0, Y: 0, R: 1},
	})
	c.Combat.AddEnemy(e)

	prof := testhelper.DefaultProfile(keys.Skirk, testhelper.TestWeaponKey)
	prof.Base.Cons = 6
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = e.Key()

	skirk, ok := c.Player.ByIndex(idx).Character.(*char)
	if !ok {
		t.Fatalf("character is not skirk")
	}
	return c, skirk, e
}

func advance(c *core.Core, frames int) {
	for range frames {
		c.F++
		c.Tick()
	}
}

func (c *char) activeC6Stacks() int {
	return c.c6Stacks.Count(func(src int) bool {
		return src+c6Dur >= c.TimePassed
	})
}

// C6: Normal Attack hits blocked by the coordinated attack ICD must not consume a
// Havoc: Sever stack.
func TestSkirkC6OneStackPerNormalAttack(t *testing.T) {
	c, skirk, e := makeC6Skirk(t)

	severHits := 0
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if ae.Info.Abil == "Havoc: Sever (Normal)" {
			severHits++
		}
	}, "skirk-c6-count")

	skirk.c6Stacks.PushOverwrite(skirk.TimePassed)
	skirk.c6Stacks.PushOverwrite(skirk.TimePassed)
	if n := skirk.activeC6Stacks(); n != 2 {
		t.Fatalf("expected 2 stacks before attacking, got %v", n)
	}

	// N3 has several hits: the first triggers C6, the rest (and a same-frame hit) are within the ICD.
	skirk.NormalCounter = 2
	cb := skirk.c6OnAttackCB()
	if cb == nil {
		t.Fatalf("expected a c6 callback for N3")
	}
	cb(info.AttackCB{Target: e})
	cb(info.AttackCB{Target: e})
	advance(c, 12)
	cb(info.AttackCB{Target: e})
	advance(c, 60)

	if severHits != 3 {
		t.Errorf("expected 3 Havoc: Sever (Normal) hits, got %v", severHits)
	}
	if n := skirk.activeC6Stacks(); n != 1 {
		t.Errorf("expected 1 stack left after one N3, got %v", n)
	}
}
