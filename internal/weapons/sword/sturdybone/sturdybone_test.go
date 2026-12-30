package sturdybone

import (
	"math"
	"testing"
	"time"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func init() {
	testhelper.RegisterTestCharacter()
}

// setup returns a core with the test character wielding Sturdy Bone at the given
// refinement. The character's ATK stats are overwritten with the given values.
func setup(t *testing.T, refine int, baseAtk, atkPct, flatAtk float64) (*core.Core, *character.CharWrapper) {
	t.Helper()
	c, err := core.New(core.Opt{
		Seed:  time.Now().Unix(),
		Debug: true,
	})
	if err != nil {
		t.Fatalf("error creating core: %v", err)
	}
	prof := testhelper.DefaultProfile(testhelper.TestCharKey, keys.SturdyBone)
	prof.Weapon.Refine = refine
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	char := c.Player.ByIndex(idx)
	char.BaseStats[attributes.BaseATK] = baseAtk
	char.BaseStats[attributes.ATKP] = atkPct
	char.BaseStats[attributes.ATK] = flatAtk
	return c, char
}

// naFlatDmg dashes, then sends one Normal Attack hit and returns the flat DMG
// Sturdy Bone added to it.
func naFlatDmg(c *core.Core, char *character.CharWrapper) float64 {
	c.Events.Emit(event.OnDash)
	atk := &info.AttackEvent{
		Info: info.AttackInfo{
			ActorIndex: char.Index(),
			AttackTag:  attacks.AttackTagNormal,
		},
	}
	c.Events.Emit(event.OnEnemyHit, nil, atk)
	return atk.Info.FlatDmg
}

// 16/20/24/28/32% of ATK. The character has only flat ATK here, so total ATK = 1000.
func TestSturdyBoneNormalAttackScalingPerRefine(t *testing.T) {
	want := []float64{0.16, 0.20, 0.24, 0.28, 0.32}
	for i, pct := range want {
		r := i + 1
		c, char := setup(t, r, 0, 0, 1000)
		got := naFlatDmg(c, char)
		if math.Abs(got-pct*1000) > 1e-6 {
			t.Errorf("R%v: expected flat dmg %v (%v of 1000 ATK), got %v", r, pct*1000, pct, got)
		}
	}
}

// "% of ATK" is total ATK: 800 * (1 + 0.5) + 300 = 1500, so R1 adds 240.
func TestSturdyBoneScalesOffTotalAtk(t *testing.T) {
	c, char := setup(t, 1, 800, 0.5, 300)
	got := naFlatDmg(c, char)
	want := 0.16 * 1500
	if math.Abs(got-want) > 1e-6 {
		t.Errorf("expected flat dmg %v (16%% of 1500 total ATK), got %v", want, got)
	}
}

// only sprint is cheaper (15%); other stamina costs are unchanged
func TestSturdyBoneStaminaReductionOnlyOnSprint(t *testing.T) {
	c, _ := setup(t, 1, 0, 0, 1000)
	if got := c.Player.StamPercentMod(action.ActionDash); math.Abs(got-(-0.15)) > 1e-9 {
		t.Errorf("dash: expected stamina mod -0.15, got %v", got)
	}
	for _, a := range []action.Action{action.ActionCharge, action.ActionAim, action.ActionJump} {
		if got := c.Player.StamPercentMod(a); got != 0 {
			t.Errorf("%v: expected no stamina reduction, got %v", a, got)
		}
	}
}
