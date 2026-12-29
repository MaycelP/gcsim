package characters

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/modifier"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func setupDamageReductionCore(t *testing.T) *core.Core {
	t.Helper()
	c, _ := makeCore(1)
	idx, err := c.AddChar(testhelper.DefaultProfile(testhelper.TestCharKey, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	advanceCoreFrame(c)
	return c
}

func addDR(c *core.Core, key string, amt float64) {
	c.Player.ActiveChar().AddDamageReductionMod(character.DamageReductionMod{
		Base:   modifier.NewBase(key, -1),
		Amount: func() float64 { return amt },
	})
}

func TestIncomingDamageReduction(t *testing.T) {
	c := setupDamageReductionCore(t)
	taken := recordHPLoss(c)

	// no reduction
	hitPlayer(c)
	// 20% reduction: 1000 * 0.8
	addDR(c, "test-dr-a", 0.2)
	hitPlayer(c)
	// reductions add up (sim assumption): 1000 * (1 - 0.2 - 0.3)
	addDR(c, "test-dr-b", 0.3)
	hitPlayer(c)
	// never more than 100% (sim assumption): no HP lost at all
	addDR(c, "test-dr-c", 0.9)
	hitPlayer(c)

	checkTakenAll(t, taken, []float64{1000, 800, 500})
}

// A total above 100% is capped at 100% (sim assumption): the hit deals 0 DMG, never negative
// DMG. A negative hit would add HP to a shield instead of leaving it untouched.
func TestIncomingDamageReductionCappedAt100(t *testing.T) {
	c := setupDamageReductionCore(t)
	taken := recordHPLoss(c)

	addDR(c, "test-dr-a", 0.6)
	addDR(c, "test-dr-b", 0.8)
	c.Player.Shields.Add(&shield.Tmpl{
		ActorIndex: 0,
		Target:     -1,
		Name:       "test-shield",
		ShieldType: shield.Crystallize,
		Ele:        attributes.Cryo,
		HP:         500,
		Expires:    c.F + 600,
	})
	// 140% in total: 0 DMG, the shield keeps its 500 HP
	hitPlayer(c)
	if hp := c.Player.Shields.Get(shield.Crystallize).CurrentHP(); math.Abs(hp-500) > 1e-6 {
		t.Errorf("expected the shield to keep 500 HP after a fully reduced hit, got %v", hp)
	}
	// without the reductions the untouched shield absorbs exactly 500 of the next hit
	c.Player.ActiveChar().DeleteDamageReductionMod("test-dr-a")
	c.Player.ActiveChar().DeleteDamageReductionMod("test-dr-b")
	hitPlayer(c)

	checkTakenAll(t, taken, []float64{500})
}

// The reduction applies to the incoming hit before a shield absorbs it (sim assumption)
func TestIncomingDamageReductionBeforeShield(t *testing.T) {
	c := setupDamageReductionCore(t)
	taken := recordHPLoss(c)

	addDR(c, "test-dr", 0.2)
	c.Player.Shields.Add(&shield.Tmpl{
		ActorIndex: 0,
		Target:     -1,
		Name:       "test-shield",
		ShieldType: shield.Crystallize,
		Ele:        attributes.Cryo,
		HP:         500,
		Expires:    c.F + 600,
	})
	// 1000 * 0.8 = 800, shield absorbs 500 (physical vs cryo shield: no element bonus)
	hitPlayer(c)

	checkTakenAll(t, taken, []float64{300})
}
