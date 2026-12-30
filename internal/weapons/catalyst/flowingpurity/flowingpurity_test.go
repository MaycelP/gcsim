package flowingpurity

import (
	"math"
	"testing"

	// a real character is needed: the testhelper character stubs HP and Bond of Life
	_ "github.com/genshinsim/gcsim/internal/characters/lisa"
	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// clearedBondBonus uses the Skill repeatedly without healing, then clears the Bond of
// Life with one heal. It returns Max HP, the Bond cleared and the DMG% gained.
func clearedBondBonus(t *testing.T, skills int) (float64, float64, float64) {
	t.Helper()
	c, err := core.New(core.Opt{Seed: 1, Debug: true})
	if err != nil {
		t.Fatalf("error creating core: %v", err)
	}
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
	c.Combat.AddEnemy(enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 0, Y: 0, R: 1},
	}))

	prof := testhelper.DefaultProfile(keys.Lisa, keys.FlowingPurity)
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
	base := char.Stat(attributes.ElectroP)

	for i := range skills {
		if i > 0 {
			for range 10*60 + 1 {
				c.F++
				c.Tick()
			}
		}
		c.Events.Emit(event.OnSkill)
	}
	c.F++
	c.Tick()

	cleared := char.CurrentHPDebt()
	c.Player.Heal(info.HealInfo{
		Caller:  idx,
		Target:  idx,
		Type:    info.HealTypeAbsolute,
		Message: "test heal",
		Src:     cleared,
	})
	if char.CurrentHPDebt() != 0 {
		t.Fatalf("expected the Bond of Life to be cleared, %v left", char.CurrentHPDebt())
	}
	// the 8% skill buff (15s) from the last skill is still up
	return char.MaxHP(), cleared, char.Stat(attributes.ElectroP) - base - 0.08
}

// every 1,000 HP of Bond of Life cleared gives 2% Elemental DMG Bonus, up to 12%
func TestFlowingPurityBonusFromClearedBond(t *testing.T) {
	for skills := 1; skills <= 2; skills++ {
		maxHP, cleared, got := clearedBondBonus(t, skills)
		// with no healing, the Bond cleared is 24% of Max HP per skill
		if want := 0.24 * float64(skills) * maxHP; math.Abs(cleared-want) > 1e-6 {
			t.Fatalf("%v skill(s): expected a Bond of Life of %v, got %v", skills, want, cleared)
		}
		want := cleared / 1000 * 0.02
		if want >= 0.12 {
			t.Fatalf("%v skill(s): test needs a bonus below the 12%% cap, got %v", skills, want)
		}
		if math.Abs(got-want) > 1e-9 {
			t.Errorf("%v skill(s): %.1f HP of Bond of Life cleared, expected ele dmg%% %.6f, got %.6f", skills, cleared, want, got)
		}
	}
}
