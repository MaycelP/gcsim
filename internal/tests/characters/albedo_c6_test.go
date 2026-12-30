package characters

import (
	"errors"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/albedo"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/construct"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

type testMoondrift struct {
	src int
	pos info.Point
}

func (m *testMoondrift) OnDestruct() {}
func (m *testMoondrift) Key() int    { return m.src }
func (m *testMoondrift) Type() construct.GeoConstructType {
	return construct.GeoConstructLunarCrystallize
}
func (m *testMoondrift) Expiry() int           { return m.src + 1200 }
func (m *testMoondrift) IsLimited() bool       { return true }
func (m *testMoondrift) Count() int            { return 1 }
func (m *testMoondrift) Direction() info.Point { return info.Point{Y: 1} }
func (m *testMoondrift) Pos() info.Point       { return m.pos }

// C6: a Moondrift within the Solar Isotoma field gives the DMG bonus without a
// Crystallize shield.
func TestAlbedoC6MoondriftInField(t *testing.T) {
	cases := []struct {
		name     string
		pos      info.Point
		expected bool
	}{
		{"moondrift inside field", info.Point{X: 1, Y: 3}, true},
		{"moondrift outside field", info.Point{X: 0, Y: 40}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, trg := makeCore(1)
			prof := testhelper.DefaultProfile(keys.Albedo, testhelper.TestWeaponKey)
			prof.Base.Cons = 6
			idx, err := c.AddChar(prof)
			if err != nil {
				t.Errorf("error adding char: %v", err)
				t.FailNow()
			}
			c.Player.SetActive(idx)
			err = c.Init()
			if err != nil {
				t.Errorf("error initializing core: %v", err)
				t.FailNow()
			}
			c.Combat.DefaultTarget = trg[0].Key()
			advanceCoreFrame(c)

			for {
				err := c.Player.Exec(action.ActionSkill, keys.Albedo, nil)
				if err == nil {
					break
				}
				if errors.Is(err, player.ErrActionNotReady) || errors.Is(err, player.ErrPlayerNotReady) || errors.Is(err, player.ErrActionNoOp) {
					advanceCoreFrame(c)
					continue
				}
				t.Errorf("encountered unexpected error: %v", err)
				t.FailNow()
			}
			for range 40 {
				advanceCoreFrame(c)
			}
			// no Crystallize shield exists; only a Moondrift
			c.Constructs.NewNoLimitCons(&testMoondrift{src: c.F, pos: tc.pos}, false)
			for range 60 {
				advanceCoreFrame(c)
			}

			got := c.Player.ByIndex(idx).StatModIsActive("albedo-c6")
			if got != tc.expected {
				t.Errorf("expected albedo-c6 active = %v, got %v", tc.expected, got)
			}
		})
	}
}
