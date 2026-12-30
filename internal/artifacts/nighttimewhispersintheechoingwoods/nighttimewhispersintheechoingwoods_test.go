package nighttimewhispersintheechoingwoods

import (
	"math"
	"testing"
	"time"

	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/construct"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func init() {
	testhelper.RegisterTestCharacter()
	testhelper.RegisterTestWeapon()
}

// fakeMoondrift stands in for a Moondrift formed by Lunar-Crystallize.
type fakeMoondrift struct {
	key int
}

func (m *fakeMoondrift) OnDestruct() {}
func (m *fakeMoondrift) Key() int    { return m.key }
func (m *fakeMoondrift) Type() construct.GeoConstructType {
	return construct.GeoConstructLunarCrystallize
}
func (m *fakeMoondrift) Expiry() int           { return math.MaxInt32 }
func (m *fakeMoondrift) IsLimited() bool       { return false }
func (m *fakeMoondrift) Count() int            { return 1 }
func (m *fakeMoondrift) Direction() info.Point { return info.Point{X: 0, Y: 1} }
func (m *fakeMoondrift) Pos() info.Point       { return info.Point{X: 0, Y: 0} }

// makeCore sets up a core with the 4pc holder at index 0 and a filler
// character at index 1. The holder is active.
func makeCore(t *testing.T) *core.Core {
	t.Helper()
	c, _ := core.New(core.Opt{
		Seed:  time.Now().Unix(),
		Debug: true,
	})
	a := avatar.New(c, info.Point{X: 0, Y: 0}, 1)
	c.Combat.SetPlayer(a)

	holder := testhelper.DefaultProfile(testhelper.TestCharKey, testhelper.TestWeaponKey)
	holder.Sets[keys.NighttimeWhispersInTheEchoingWoods] = 4
	if _, err := c.AddChar(holder); err != nil {
		t.Fatalf("error adding holder: %v", err)
	}
	filler := testhelper.DefaultProfile(testhelper.TestCharKey, testhelper.TestWeaponKey)
	if _, err := c.AddChar(filler); err != nil {
		t.Fatalf("error adding filler: %v", err)
	}
	c.Player.SetActive(0)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	return c
}

func advance(c *core.Core, frames int) {
	for range frames {
		c.F++
		c.Tick()
	}
}

func swap(c *core.Core, from, to int) {
	c.Player.SetActive(to)
	c.Events.Emit(event.OnCharacterSwap, from, to)
}

// setGeo returns the Geo DMG% the 4pc set adds to the holder right now.
func setGeo(c *core.Core, base float64) float64 {
	return c.Player.ByIndex(0).Stat(attributes.GeoP) - base
}

func checkGeo(t *testing.T, c *core.Core, base, want float64, when string) {
	t.Helper()
	if got := setGeo(c, base); math.Abs(got-want) > 1e-9 {
		t.Errorf("%v (frame %v): expected 4pc Geo DMG bonus %v, got %v", when, c.F, want, got)
	}
}

// The Moondrift increase (0.2 * 2.5 = 0.5) must apply to the first cast of the fight too.
func TestMoondriftBoostOnFirstSkill(t *testing.T) {
	c := makeCore(t)
	base := c.Player.ByIndex(0).Stat(attributes.GeoP)
	c.Constructs.NewNoLimitCons(&fakeMoondrift{key: c.Rand.Int()}, false)
	advance(c, 1)

	c.Events.Emit(event.OnSkill)
	advance(c, 1)
	checkGeo(t, c, base, 0.5, "right after the first skill with a Moondrift nearby")
	advance(c, 300)
	checkGeo(t, c, base, 0.5, "5s after the first skill with a Moondrift nearby")
	advance(c, 400)
	checkGeo(t, c, base, 0, "after the 10s buff ended")
}

// A Moondrift formed while the holder is off field must give the increase on swap back
// within the buff's 10s, with no shield.
func TestMoondriftBoostAfterSwapBack(t *testing.T) {
	c := makeCore(t)
	base := c.Player.ByIndex(0).Stat(attributes.GeoP)
	advance(c, 1)

	c.Events.Emit(event.OnSkill)
	advance(c, 1)
	checkGeo(t, c, base, 0.2, "after the skill with no Moondrift nearby")

	swap(c, 0, 1)
	advance(c, 60)
	c.Constructs.NewNoLimitCons(&fakeMoondrift{key: c.Rand.Int()}, false)
	advance(c, 120)
	swap(c, 1, 0)
	advance(c, 1)
	checkGeo(t, c, base, 0.5, "after swapping back in with a Moondrift nearby")
}

// A Moondrift leaving must not cut the increase short while a Crystallize shield is up.
func TestMoondriftDoesNotShortenCrystallizeShield(t *testing.T) {
	c := makeCore(t)
	base := c.Player.ByIndex(0).Stat(attributes.GeoP)
	advance(c, 1)

	c.Player.Shields.Add(&shield.Tmpl{
		ActorIndex: 0,
		Target:     -1,
		Name:       "Crystallize",
		Src:        c.F,
		ShieldType: shield.Crystallize,
		Ele:        attributes.Geo,
		HP:         1000,
		Expires:    c.F + 15*60,
	})
	md := &fakeMoondrift{key: c.Rand.Int()}
	c.Constructs.NewNoLimitCons(md, false)
	advance(c, 1)

	// the second cast lands while the buff is active
	c.Events.Emit(event.OnSkill)
	c.Events.Emit(event.OnSkill)
	advance(c, 1)
	checkGeo(t, c, base, 0.5, "after the skill under a Crystallize shield")

	c.Constructs.Destroy(md.Key())
	advance(c, 300)
	checkGeo(t, c, base, 0.5, "5s after the Moondrift left, Crystallize shield still up")
}
