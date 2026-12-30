package tartaglia

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func advance(c *core.Core, frames int) {
	for range frames {
		c.F++
		c.Tick()
	}
}

// C4: every opponent affected by Riptide keeps receiving the trigger.
func TestTartagliaC4TriggersOnEveryRiptideTarget(t *testing.T) {
	testhelper.RegisterTestWeapon()
	c, _ := core.New(core.Opt{
		Seed:  1,
		Debug: true,
	})
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))

	// far enough apart that a Riptide Flash on one (radius 3) cannot hit the other
	enemies := make([]*enemy.Enemy, 0, 2)
	for _, x := range []float64{-10, 10} {
		e := enemy.New(c, info.EnemyProfile{
			Level:  100,
			Resist: make(map[attributes.Element]float64),
			Pos:    info.Coord{X: x, Y: 0, R: 1},
		})
		c.Combat.AddEnemy(e)
		enemies = append(enemies, e)
	}

	prof := testhelper.DefaultProfile(keys.Tartaglia, testhelper.TestWeaponKey)
	prof.Base.Cons = 4
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = enemies[0].Key()

	childe, ok := c.Player.ByIndex(idx).Character.(*char)
	if !ok {
		t.Fatalf("character is not tartaglia")
	}

	flashHits := make(map[info.TargetKey]int)
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		trg, ok := args[0].(*enemy.Enemy)
		if !ok {
			return
		}
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if ae.Info.Abil == "Riptide Flash" {
			flashHits[trg.Key()]++
		}
	}, "tartaglia-c4-count")

	advance(c, 1)
	childe.applyRiptide("test", enemies[0])
	advance(c, 100)
	childe.applyRiptide("test", enemies[1])
	// two C4 triggers (3.9s apart) fit on each opponent before its Riptide expires
	advance(c, 500)

	for i, e := range enemies {
		if got := flashHits[e.Key()]; got != 6 {
			t.Errorf("enemy %v: expected 6 Riptide Flash hits from C4, got %v", i, got)
		}
	}
}
