package cloudforged

import (
	"math"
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
	testhelper.RegisterTestCharacter()
	testhelper.RegisterTestWeapon()
}

// Energy drained by an Elemental Burst is a decrease and must grant a stack.
func TestBurstEnergyDrainGrantsStack(t *testing.T) {
	c, _ := core.New(core.Opt{
		Seed:  time.Now().Unix(),
		Debug: true,
	})
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
	c.Combat.AddEnemy(enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 0, Y: 0, R: 1},
	}))

	prof := testhelper.DefaultProfile(testhelper.TestCharKey, keys.Cloudforged)
	prof.Weapon.Refine = 1
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	char := c.Player.ByIndex(idx)
	baseEM := char.Stat(attributes.EM)

	char.Energy = 60
	char.ConsumeEnergyPartial(0, 60)
	if got, want := char.Stat(attributes.EM)-baseEM, 40.0; math.Abs(got-want) > 1e-9 {
		t.Errorf("EM bonus after one burst drain: got %v, want %v", got, want)
	}

	char.Energy = 60
	char.ConsumeEnergyPartial(0, 60)
	if got, want := char.Stat(attributes.EM)-baseEM, 80.0; math.Abs(got-want) > 1e-9 {
		t.Errorf("EM bonus after two burst drains: got %v, want %v", got, want)
	}

	// draining an empty energy bar decreases nothing
	char.Energy = 0
	for range 18*60 + 1 {
		c.F++
		c.Tick()
	}
	char.ConsumeEnergyPartial(0, 60)
	if got := char.Stat(attributes.EM) - baseEM; got != 0 {
		t.Errorf("EM bonus after draining 0 energy: got %v, want 0", got)
	}
}
