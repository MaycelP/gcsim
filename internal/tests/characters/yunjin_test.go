package characters

import (
	"errors"
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/noelle"
	_ "github.com/genshinsim/gcsim/internal/characters/yunjin"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// yunjinExec executes the action when ready and returns the frames waited.
func yunjinExec(t *testing.T, c *core.Core, a action.Action, k keys.Char, p map[string]int) int {
	t.Helper()
	for i := range 600 {
		// Exec does not wait for the current animation, ReadyCheck does
		err := c.Player.ReadyCheck(a, k, p)
		if err == nil {
			err = c.Player.Exec(a, k, p)
		}
		if errors.Is(err, player.ErrActionNotReady) || errors.Is(err, player.ErrPlayerNotReady) {
			advanceCoreFrame(c)
			continue
		}
		if err != nil {
			t.Fatalf("encountered unexpected error: %v", err)
		}
		return i
	}
	t.Fatalf("action %v never became ready", a)
	return 0
}

type yunjinC6Result struct {
	// ATK SPD at the start of the action, when its frames are worked out
	normalSpd, chargeSpd float64
	// frames from the start of the action until the next one can start
	normalFrames, chargeFrames int
}

// Yun Jin bursts, then Noelle does a Normal Attack from idle and a Charged Attack.
func yunjinC6Run(t *testing.T, cons int) yunjinC6Result {
	t.Helper()
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.YunJin, testhelper.TestWeaponKey)
	prof.Base.Cons = cons
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	noelleIdx, err := c.AddChar(testhelper.DefaultProfile(keys.Noelle, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	c.QueueParticle("system", 1000, attributes.NoElement, 0)
	advanceCoreFrame(c)

	noelle := c.Player.ByIndex(noelleIdx)

	var res yunjinC6Result
	res.normalSpd, res.chargeSpd = math.NaN(), math.NaN()
	c.Events.Subscribe(event.OnAttack, func(...any) {
		res.normalSpd = noelle.Stat(attributes.AtkSpd)
	}, "test-on-attack")
	c.Events.Subscribe(event.OnChargeAttack, func(...any) {
		res.chargeSpd = noelle.Stat(attributes.AtkSpd)
	}, "test-on-charge")

	// Cliffbreaker's Banner grants the Flying Cloud Flag Formation
	yunjinExec(t, c, action.ActionBurst, keys.YunJin, nil)
	yunjinExec(t, c, action.ActionSwap, keys.Noelle, nil)
	// let the swap finish so the Normal Attack starts from idle
	for range 60 {
		advanceCoreFrame(c)
	}
	if c.Player.Active() != noelleIdx {
		t.Fatalf("expected Noelle to be on the field")
	}
	if s := c.Player.CurrentState(); s != action.Idle {
		t.Fatalf("expected idle before the Normal Attack, got %v", s)
	}
	formation := func() bool {
		return noelle.StatusIsActive("yunjin-q") && noelle.Tags["yunjin-q"] > 0
	}
	if !formation() {
		t.Fatalf("expected the Flying Cloud Flag Formation on Noelle after the burst")
	}

	yunjinExec(t, c, action.ActionAttack, keys.Noelle, nil)
	res.normalFrames = yunjinExec(t, c, action.ActionCharge, keys.Noelle, map[string]int{"final": 1})
	res.chargeFrames = yunjinExec(t, c, action.ActionSkill, keys.Noelle, nil)
	if !formation() {
		t.Fatalf("expected the Flying Cloud Flag Formation to still be active after the Charged Attack")
	}
	return res
}

// C6 buffs Normal Attack SPD only: every Normal Attack including the first, never a
// Charged Attack, even one that follows a Normal Attack.
func TestYunJinC6IsNormalAttackSpeedOnly(t *testing.T) {
	c0 := yunjinC6Run(t, 0)
	c6 := yunjinC6Run(t, 6)

	if math.Abs(c0.normalSpd) > 1e-9 || math.Abs(c0.chargeSpd) > 1e-9 {
		t.Fatalf("expected no ATK SPD without C6, got %v (Normal Attack) and %v (Charged Attack)", c0.normalSpd, c0.chargeSpd)
	}

	if math.Abs(c6.normalSpd-0.12) > 1e-9 {
		t.Errorf("Normal Attack from idle: expected 12%% ATK SPD from C6, got %v", c6.normalSpd)
	}
	if c6.normalFrames >= c0.normalFrames {
		t.Errorf("Normal Attack from idle: expected fewer frames with C6 than without (%v), got %v", c0.normalFrames, c6.normalFrames)
	}

	if math.Abs(c6.chargeSpd) > 1e-9 {
		t.Errorf("Charged Attack after a Normal Attack: expected no ATK SPD from C6 (Normal ATK SPD only), got %v", c6.chargeSpd)
	}
	if c6.chargeFrames != c0.chargeFrames {
		t.Errorf("Charged Attack after a Normal Attack: expected the same frames with C6 as without (%v), got %v", c0.chargeFrames, c6.chargeFrames)
	}
}
