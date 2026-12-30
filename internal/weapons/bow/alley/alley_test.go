package alley

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func init() {
	testhelper.RegisterTestCharacter()
	testhelper.RegisterTestWeapon()
}

// A wearer on the field from frame 0 with stacks loses them after 4s without a swap.
func TestStartingOnFieldStacksDecay(t *testing.T) {
	c, _ := core.New(core.Opt{
		Seed:  1,
		Debug: true,
	})
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
	trg := enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 0, Y: 0, R: 1},
	})
	c.Combat.AddEnemy(trg)

	prof := testhelper.DefaultProfile(testhelper.TestCharKey, keys.AlleyHunter)
	prof.Weapon.Refine = 1
	prof.Weapon.Params["stacks"] = 10
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	char := c.Player.ByIndex(idx)

	bonus := func() float64 {
		ae := &info.AttackEvent{
			Info: info.AttackInfo{ActorIndex: idx},
		}
		char.ApplyAttackMods(ae, trg)
		return ae.Snapshot.Stats[attributes.DmgP]
	}
	advance := func(frames int) {
		for range frames {
			c.F++
			c.Tick()
		}
	}
	check := func(when string, want float64) {
		t.Helper()
		if got := bonus(); math.Abs(got-want) > 1e-9 {
			t.Errorf("DMG bonus %v: got %v, want %v", when, got, want)
		}
	}

	check("at the start", 0.20)
	advance(239)
	check("just before 4s on field", 0.20)
	advance(2)
	check("just after 4s on field", 0.16)
	advance(60)
	check("just after 5s on field", 0.12)
	advance(180)
	check("just after 8s on field", 0)
}
