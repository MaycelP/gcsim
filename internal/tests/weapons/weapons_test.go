package weapons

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
	testhelper.RegisterTestCharacter()
	testhelper.RegisterTestWeapon()
}

//nolint:unparam // the enemies are currently not used but that can change
func makeCore() (*core.Core, []*enemy.Enemy) {
	c, _ := core.New(core.Opt{
		Seed:  time.Now().Unix(),
		Debug: true,
	})
	a := avatar.New(c, info.Point{X: 0, Y: 0}, 1)
	c.Combat.SetPlayer(a)

	e := enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos: info.Coord{
			X: 0,
			Y: 0,
			R: 1,
		},
	})
	c.Combat.AddEnemy(e)

	c.Player.SetActive(0)

	return c, []*enemy.Enemy{e}
}

// makeTeam adds a party of test characters. The character in slot holderSlot
// equips weap at refine 1; everyone else uses the test weapon.
func makeTeam(t *testing.T, c *core.Core, size, holderSlot int, weap keys.Weapon) {
	t.Helper()
	for i := range size {
		w := testhelper.TestWeaponKey
		if i == holderSlot {
			w = weap
		}
		prof := testhelper.DefaultProfile(testhelper.TestCharKey, w)
		prof.Weapon.Refine = 1
		if _, err := c.AddChar(prof); err != nil {
			t.Fatalf("error adding char: %v", err)
		}
	}
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
}
