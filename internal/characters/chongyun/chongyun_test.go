package chongyun

import (
	"testing"
	"time"

	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func init() {
	testhelper.RegisterTestWeapon()
}

// C4: "Chongyun regenerates 1 Energy every time he hits an opponent affected by Cryo.
// This effect can only occur once every 2s."
func TestC4RestoresOneEnergy(t *testing.T) {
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
	prof := testhelper.DefaultProfile(keys.Chongyun, testhelper.TestWeaponKey)
	prof.Base.Cons = 4
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = e.Key()
	chongyun := c.Player.ByIndex(idx).Character.(*char)

	// the skill's own Cryo hit leaves the opponent affected by Cryo, so it triggers C4
	chongyun.Energy = 0
	if _, err := chongyun.Skill(nil); err != nil {
		t.Fatalf("skill: %v", err)
	}
	triggered := false
	for range 120 {
		c.F++
		c.Tick()
		if chongyun.StatusIsActive(c4ICDKey) {
			triggered = true
			break
		}
	}
	if !triggered {
		t.Fatalf("C4 did not trigger on a hit against a Cryo-affected opponent")
	}
	if chongyun.Energy != 1 {
		t.Errorf("expected C4 to restore 1 energy, got %v", chongyun.Energy)
	}
}
