package sucrose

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

// C6: the extra 8.57142% for Hexerei characters needs Sucrose's own Hexerei upgrade.
func TestSucroseC6HexereiBonusNeedsSucroseHexerei(t *testing.T) {
	cases := []struct {
		name    string
		hexerei int
		want    float64
	}{
		{"sucrose not hexerei", 0, 0.20},
		{"sucrose hexerei", 1, 0.20 + 0.085714},
	}
	testhelper.RegisterTestWeapon()
	testhelper.RegisterTestCharacter()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, _ := core.New(core.Opt{
				Seed:  1,
				Debug: true,
			})
			c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
			e := enemy.New(c, info.EnemyProfile{
				Level:  100,
				Resist: make(map[attributes.Element]float64),
				Pos:    info.Coord{X: 0, Y: 0, R: 1},
			})
			c.Combat.AddEnemy(e)

			prof := testhelper.DefaultProfile(keys.Sucrose, testhelper.TestWeaponKey)
			prof.Base.Cons = 6
			prof.Params["hexerei"] = tc.hexerei
			idx, err := c.AddChar(prof)
			if err != nil {
				t.Fatalf("error adding sucrose: %v", err)
			}
			mateIdx, err := c.AddChar(testhelper.DefaultProfile(testhelper.TestCharKey, testhelper.TestWeaponKey))
			if err != nil {
				t.Fatalf("error adding teammate: %v", err)
			}
			// set before Init so the party's Hexerei count sees the teammate
			mate := c.Player.ByIndex(mateIdx)
			mate.IsHexerei = true
			c.Player.SetActive(idx)
			if err := c.Init(); err != nil {
				t.Fatalf("error initializing core: %v", err)
			}
			c.Combat.DefaultTarget = e.Key()

			suc, ok := c.Player.ByIndex(idx).Character.(*char)
			if !ok {
				t.Fatalf("character is not sucrose")
			}

			before := mate.Stat(attributes.HydroP)
			suc.qAbsorb = attributes.Hydro
			suc.c6()
			got := mate.Stat(attributes.HydroP) - before

			if math.Abs(got-tc.want) > 1e-9 {
				t.Errorf("expected teammate Hydro DMG Bonus from C6 to be %v, got %v", tc.want, got)
			}
		})
	}
}
