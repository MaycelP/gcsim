package characters

import (
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/xiao"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func setupXiao(t *testing.T, cons int) *character.CharWrapper {
	t.Helper()
	c, _ := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Xiao, testhelper.TestWeaponKey)
	prof.Base.Cons = cons
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	advanceCoreFrame(c)
	return c.Player.ByIndex(idx)
}

// C4: When Xiao's HP falls below 50%, he gains a 100% DEF Bonus.
// With no other DEF sources, a 100% DEF bonus doubles his base DEF.
func TestXiaoC4DefBonusBelowHalfHP(t *testing.T) {
	x := setupXiao(t, 4)

	x.SetHPByRatio(0.6)
	high := x.TotalDef(false)
	x.SetHPByRatio(0.4)
	low := x.TotalDef(false)

	if high <= 0 {
		t.Fatalf("expected Xiao to have base DEF, got %v", high)
	}
	if math.Abs(low-2*high) > 1e-6 {
		t.Errorf("expected DEF below 50%% HP (%v) to be double the DEF above 50%% HP (%v)", low, high)
	}
}

func TestXiaoBelowC4NoDefBonus(t *testing.T) {
	x := setupXiao(t, 3)

	x.SetHPByRatio(0.6)
	high := x.TotalDef(false)
	x.SetHPByRatio(0.4)
	low := x.TotalDef(false)

	if math.Abs(low-high) > 1e-6 {
		t.Errorf("expected DEF to not depend on HP below C4, got %v at 40%% HP and %v at 60%% HP", low, high)
	}
}

// "Falls below 50%": at exactly 50% HP there is no bonus
func TestXiaoC4NoDefBonusAtExactlyHalfHP(t *testing.T) {
	x := setupXiao(t, 4)

	x.SetHPByRatio(0.6)
	high := x.TotalDef(false)
	x.SetHPByRatio(0.5)
	half := x.TotalDef(false)

	if math.Abs(half-high) > 1e-6 {
		t.Errorf("expected no DEF bonus at exactly 50%% HP, got %v at 50%% HP and %v at 60%% HP", half, high)
	}
}
