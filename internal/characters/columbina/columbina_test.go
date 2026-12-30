package columbina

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

func init() {
	testhelper.RegisterTestCharacter()
	testhelper.RegisterTestWeapon()
}

// makeTestCore returns a core with Columbina at index 0 (at the given constellation)
// followed by one test character, and a single enemy.
func makeTestCore(t *testing.T, cons int) (*core.Core, *char, *enemy.Enemy) {
	t.Helper()
	c, _ := core.New(core.Opt{
		Seed:  time.Now().Unix(),
		Debug: true,
	})
	a := avatar.New(c, info.Point{X: 0, Y: 0}, 1)
	c.Combat.SetPlayer(a)
	e := enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 0, Y: 0, R: 1},
	})
	c.Combat.AddEnemy(e)

	prof := testhelper.DefaultProfile(keys.Columbina, testhelper.TestWeaponKey)
	prof.Base.Cons = cons
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	if _, err := c.AddChar(testhelper.DefaultProfile(testhelper.TestCharKey, testhelper.TestWeaponKey)); err != nil {
		t.Fatalf("error adding test char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = e.Key()
	col, ok := c.Player.ByIndex(idx).Character.(*char)
	if !ok {
		t.Fatalf("index %v is not columbina", idx)
	}
	return c, col, e
}

func advance(c *core.Core, frames int) {
	for range frames {
		c.F++
		c.Tick()
	}
}

// C1's Gravity Interference effects need Moonsign level 2 (Ascendant Gleam).
// Columbina alone gives level 1, so Lunar-Charged must not restore the 6 Energy.
func TestC1LunarChargedEnergyNeedsAscendantGleam(t *testing.T) {
	for _, tc := range []struct {
		name     string
		moonsign int
		want     float64
	}{
		{"nascent gleam", 0, 0},
		{"ascendant gleam", 1, 6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, col, _ := makeTestCore(t, 1)
			c.Player.ByIndex(1).Moonsign = tc.moonsign
			if got := c.Player.GetMoonsignLevel(); got != 1+tc.moonsign {
				t.Fatalf("expected moonsign level %v, got %v", 1+tc.moonsign, got)
			}

			col.Energy = 0
			col.gravity[LunarCharge] = gravityMax
			col.gravityTick(true)
			advance(c, 100)

			if col.Energy != tc.want {
				t.Errorf("expected %v energy for the active character, got %v", tc.want, col.Energy)
			}
		})
	}
}

// C6: +80% CRIT DMG per element, not stacking. Lunar-Charged and Lunar-Bloom both
// involve Hydro: Hydro gets it once; Electro and Dendro each get their own.
func TestC6HydroCritDmgDoesNotStack(t *testing.T) {
	c, col, e := makeTestCore(t, 6)
	col.applyBurstBuff()
	ae := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: col.Index()}}
	c.Events.Emit(event.OnLunarCharged, e, ae)
	c.Events.Emit(event.OnLunarBloom, e, ae)

	for _, tc := range []struct {
		ele  attributes.Element
		want float64
	}{
		{attributes.Hydro, 0.8},
		{attributes.Electro, 0.8},
		{attributes.Dendro, 0.8},
		{attributes.Geo, 0},
	} {
		atk := &info.AttackEvent{
			Info: info.AttackInfo{
				ActorIndex: col.Index(),
				Element:    tc.ele,
			},
		}
		c.Player.ByIndex(col.Index()).ApplyAttackMods(atk, e)
		if got := atk.Snapshot.Stats[attributes.CD]; got != tc.want {
			t.Errorf("%v: expected crit dmg bonus %v, got %v", tc.ele, tc.want, got)
		}
	}
}
