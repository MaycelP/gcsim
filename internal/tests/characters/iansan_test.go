package characters

import (
	"errors"
	"math"
	"testing"

	"github.com/genshinsim/gcsim/internal/template/nightsoul"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"

	_ "github.com/genshinsim/gcsim/internal/characters/fischl"
	_ "github.com/genshinsim/gcsim/internal/characters/iansan"
	_ "github.com/genshinsim/gcsim/internal/characters/xingqiu"
)

// makeIansanTeam returns a core with Iansan (at cons) in slot 0, Xingqiu in
// slot 1 and Fischl in slot 2, with Iansan on-field.
func makeIansanTeam(t *testing.T, cons int) (*core.Core, []*enemy.Enemy) {
	t.Helper()
	c, trg := makeCore(1)
	for i, k := range []keys.Char{keys.Iansan, keys.Xingqiu, keys.Fischl} {
		prof := testhelper.DefaultProfile(k, testhelper.TestWeaponKey)
		if i == 0 {
			prof.Base.Cons = cons
		}
		if _, err := c.AddChar(prof); err != nil {
			t.Fatalf("error adding char %v: %v", k, err)
		}
	}
	c.Player.SetActive(0)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	advanceCoreFrame(c)
	return c, trg
}

func execUntilDone(t *testing.T, c *core.Core, a action.Action, k keys.Char) {
	t.Helper()
	p := make(map[string]int)
	for {
		err := c.Player.Exec(a, k, p)
		switch {
		case errors.Is(err, player.ErrActionNotReady) || errors.Is(err, player.ErrPlayerNotReady) || errors.Is(err, player.ErrActionNoOp):
			advanceCoreFrame(c)
		case err == nil:
			for !c.Player.CanQueueNextAction() {
				advanceCoreFrame(c)
			}
			return
		default:
			t.Fatalf("encountered unexpected error: %v", err)
		}
	}
}

// C2: the buff only applies to the current active character while Iansan is
// off-field.
func TestIansanC2OnlyActiveCharacter(t *testing.T) {
	c, _ := makeIansanTeam(t, 2)
	xq := c.Player.ByIndex(1)
	fi := c.Player.ByIndex(2)
	xqBase := xq.Stat(attributes.ATKP)
	fiBase := fi.Stat(attributes.ATKP)

	ians := c.Player.ByIndex(0)
	ians.Energy = ians.EnergyMax
	// C2: the burst grants Precise Movement
	execUntilDone(t, c, action.ActionBurst, keys.Iansan)
	if !ians.StatModIsActive("precise-movement") {
		t.Fatalf("expected Precise Movement to be active after the burst")
	}

	// Iansan on-field: no one gets the C2 buff
	if d := xq.Stat(attributes.ATKP) - xqBase; math.Abs(d) > 1e-9 {
		t.Errorf("off-field Xingqiu got %v ATK%% while Iansan is on-field, expected 0", d)
	}
	if d := fi.Stat(attributes.ATKP) - fiBase; math.Abs(d) > 1e-9 {
		t.Errorf("off-field Fischl got %v ATK%% while Iansan is on-field, expected 0", d)
	}

	// Xingqiu on-field: only Xingqiu gets the C2 buff
	execUntilDone(t, c, action.ActionSwap, keys.Xingqiu)
	for i := 0; c.Player.Active() != 1; i++ {
		if i > 120 {
			t.Fatalf("swap to Xingqiu did not happen")
		}
		advanceCoreFrame(c)
	}
	if !ians.StatModIsActive("precise-movement") {
		t.Fatalf("expected Precise Movement to still be active after the swap")
	}
	if d := xq.Stat(attributes.ATKP) - xqBase; math.Abs(d-0.3) > 1e-9 {
		t.Errorf("active Xingqiu got %v ATK%% from Iansan C2, expected 0.3", d)
	}
	if d := fi.Stat(attributes.ATKP) - fiBase; math.Abs(d) > 1e-9 {
		t.Errorf("off-field Fischl got %v ATK%% while Xingqiu is active, expected 0", d)
	}
}

// The Scale leaving the field ends Nightsoul's Blessing, Precise Movement and
// the C2 ATK buff.
func TestIansanBlessingEndsWithScale(t *testing.T) {
	c, _ := makeIansanTeam(t, 2)
	ians := c.Player.ByIndex(0)
	xq := c.Player.ByIndex(1)
	xqBase := xq.Stat(attributes.ATKP)

	ians.Energy = ians.EnergyMax
	execUntilDone(t, c, action.ActionBurst, keys.Iansan)
	execUntilDone(t, c, action.ActionSwap, keys.Xingqiu)

	// keep the active character moving so the Scale keeps Iansan's
	// Nightsoul points up for the whole burst
	f := 0
	for ians.StatusIsActive("iansan-burst") {
		if c.Player.Active() == 1 {
			c.Events.Emit(event.OnMovement, 1.0)
		}
		advanceCoreFrame(c)
		f++
		if f > 20*60 {
			t.Fatalf("Iansan's burst did not end")
		}
	}
	if f < 11*60 {
		t.Fatalf("Iansan's burst ended after %v frames, expected the full 12s Scale duration", f)
	}

	// the Scale is gone: within the Scale's 1s restore tick, the blessing,
	// Precise Movement and the C2 buff are all gone
	for range 60 {
		advanceCoreFrame(c)
	}
	if ians.StatusIsActive(nightsoul.NightsoulBlessingStatus) {
		t.Errorf("Iansan still has Nightsoul's Blessing after the Kinetic Energy Scale left the field")
	}
	if ians.StatModIsActive("precise-movement") {
		t.Errorf("Precise Movement still active after the Kinetic Energy Scale left the field")
	}
	if d := xq.Stat(attributes.ATKP) - xqBase; math.Abs(d) > 1e-9 {
		t.Errorf("active Xingqiu still gets %v ATK%% from Iansan C2 after the Scale left the field", d)
	}
}

// Swift Stormflight DMG scales with the Normal Attack level.
func TestIansanSwiftStormflightUsesNormalAttackLevel(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Iansan, testhelper.TestWeaponKey)
	prof.Talents.Attack = 1
	prof.Talents.Skill = 10
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	advanceCoreFrame(c)

	mult := -1.0
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae := args[1].(*info.AttackEvent)
		if ae.Info.Abil == "Swift Stormflight" {
			mult = ae.Info.Mult
		}
	}, "test-iansan-swift")

	// the skill enters Nightsoul's Blessing, which turns the Charged Attack
	// into Swift Stormflight
	execUntilDone(t, c, action.ActionSkill, keys.Iansan)
	execUntilDone(t, c, action.ActionCharge, keys.Iansan)
	for range 60 {
		advanceCoreFrame(c)
	}
	if mult < 0 {
		t.Fatalf("Swift Stormflight did not hit")
	}
	// Normal Attack talent table, Swift Stormflight DMG at Lv1
	if math.Abs(mult-0.84194) > 1e-9 {
		t.Errorf("Swift Stormflight multiplier is %v, expected the Normal Attack Lv1 value 0.84194", mult)
	}
}
