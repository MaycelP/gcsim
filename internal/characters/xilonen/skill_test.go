package xilonen

import (
	"testing"
	"time"

	_ "github.com/genshinsim/gcsim/internal/characters/bennett"
	_ "github.com/genshinsim/gcsim/internal/characters/xingqiu"
	_ "github.com/genshinsim/gcsim/internal/characters/zhongli"
	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

const geoShredKey = samplerShredKey + "-geo"

func init() {
	testhelper.RegisterTestWeapon()
}

func advance(c *core.Core, frames int) {
	for range frames {
		c.F++
		c.Tick()
	}
}

// makeXilonen: with Bennett, Xingqiu and Zhongli (Pyro, Hydro and one Geo Source Sample).
func makeXilonen(t *testing.T, cons int) (*core.Core, *char, *enemy.Enemy) {
	t.Helper()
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

	prof := testhelper.DefaultProfile(keys.Xilonen, testhelper.TestWeaponKey)
	prof.Base.Cons = cons
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding xilonen: %v", err)
	}
	for _, k := range []keys.Char{keys.Bennett, keys.Xingqiu, keys.Zhongli} {
		if _, err := c.AddChar(testhelper.DefaultProfile(k, testhelper.TestWeaponKey)); err != nil {
			t.Fatalf("error adding %v: %v", k, err)
		}
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = e.Key()
	return c, c.Player.ByIndex(idx).Character.(*char), e
}

// The Geo Source Sample stays active in Nightsoul's Blessing after the 15s activation ends.
func TestGeoSampleStaysActiveInBlessingAfterActivationEnds(t *testing.T) {
	c, xilo, e := makeXilonen(t, 0)
	if xilo.samplersConverted != 2 {
		t.Fatalf("expected 2 converted Source Samples, got %v", xilo.samplersConverted)
	}

	// frame 0: enter Nightsoul's Blessing and reach max Nightsoul points
	if _, err := xilo.Skill(nil); err != nil {
		t.Fatalf("skill: %v", err)
	}
	xilo.nightsoulState.GeneratePoints(xilo.nightsoulState.MaxPoints)
	xilo.a1MaxPoints() // Source Samples active until frame 15*60

	// all points were consumed, so this blessing ends
	advance(c, 8*60)
	if xilo.nightsoulState.HasBlessing() {
		t.Fatalf("expected the first Nightsoul's Blessing to have ended")
	}

	// frame 480: enter again while the Source Samples are still active; lasts until frame 1020
	if !xilo.StatusIsActive(activeSamplerKey) {
		t.Fatalf("expected the Source Samples to still be active")
	}
	if _, err := xilo.Skill(nil); err != nil {
		t.Fatalf("skill: %v", err)
	}
	advance(c, 2*60)
	if !e.ResistModIsActive(geoShredKey) {
		t.Fatalf("expected Geo RES decrease while the Source Samples are active")
	}

	// frame 1000: the activation ended at 900, its last 1s RES decrease at 960
	advance(c, 1000-c.F)
	if xilo.StatusIsActive(activeSamplerKey) {
		t.Fatalf("expected the 15s Source Sample activation to have ended")
	}
	if !xilo.nightsoulState.HasBlessing() {
		t.Fatalf("expected Xilonen to still be in Nightsoul's Blessing")
	}
	if !e.ResistModIsActive(geoShredKey) {
		t.Errorf("expected the Geo Source Sample to stay active in Nightsoul's Blessing after the 15s activation ended")
	}
}
