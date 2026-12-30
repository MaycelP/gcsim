package characters

import (
	"errors"
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/beidou"
	_ "github.com/genshinsim/gcsim/internal/characters/razor"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// razorMakeCore: Razor in slot 0, Beidou as a second Hexerei character in slot 1.
func razorMakeCore(t *testing.T, cons int) (*core.Core, *character.CharWrapper) {
	t.Helper()
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Razor, testhelper.TestWeaponKey)
	prof.Base.Cons = cons
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding razor: %v", err)
	}
	bidx, err := c.AddChar(testhelper.DefaultProfile(keys.Beidou, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding beidou: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Player.ByIndex(bidx).IsHexerei = true
	c.Combat.DefaultTarget = trg[0].Key()
	c.QueueParticle("system", 1000, attributes.NoElement, 0)
	advanceCoreFrame(c)
	return c, c.Player.ByIndex(idx)
}

func razorExec(t *testing.T, c *core.Core, a action.Action, p map[string]int) {
	t.Helper()
	for range 2000 {
		err := c.Player.ReadyCheck(a, keys.Razor, p)
		if err == nil {
			err = c.Player.Exec(a, keys.Razor, p)
		}
		if err == nil {
			return
		}
		if errors.Is(err, player.ErrActionNotReady) || errors.Is(err, player.ErrPlayerNotReady) || errors.Is(err, player.ErrActionNoOp) {
			advanceCoreFrame(c)
			continue
		}
		t.Fatalf("encountered unexpected error: %v", err)
	}
	t.Fatalf("action %v never became ready", a)
}

// The CRIT bonus after consuming Electro Sigils exists only in the upgraded C6.
func TestRazorHexereiCritBuffNeedsC6(t *testing.T) {
	for _, tc := range []struct {
		cons int
		want bool
	}{
		{cons: 0, want: false},
		{cons: 5, want: false},
		{cons: 6, want: true},
	} {
		c, razor := razorMakeCore(t, tc.cons)
		// press E for a Sigil, then hold E to consume it
		razorExec(t, c, action.ActionSkill, nil)
		for range 6 * 60 {
			advanceCoreFrame(c)
		}
		razorExec(t, c, action.ActionSkill, map[string]int{"hold": 1})
		for range 120 {
			advanceCoreFrame(c)
		}
		if got := razor.StatModIsActive("razor-hexerei-c6-buff"); got != tc.want {
			t.Errorf("C%v: expected CRIT buff active = %v after consuming Sigils, got %v", tc.cons, tc.want, got)
		}
	}
}

// Hexerei: overflowing Sigils call down a strike only while the Wolf Within is active.
func TestRazorSurgeOfLightningNeedsBurst(t *testing.T) {
	c, _ := razorMakeCore(t, 0)
	surges := 0
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae := args[1].(*info.AttackEvent)
		if ae.Info.Abil == "Surge of Lightning" {
			surges++
		}
	}, "test-surge-count")

	// 5 presses without the burst: Sigils reach 3 and then overflow twice
	for range 5 {
		razorExec(t, c, action.ActionSkill, nil)
		for range 120 {
			advanceCoreFrame(c)
		}
	}
	if surges != 0 {
		t.Errorf("expected no Surge of Lightning without the burst, got %v", surges)
	}

	// At C6 Hexerei each press grants 3 Sigils, so the second press overflows.
	c, _ = razorMakeCore(t, 6)
	surges = 0
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae := args[1].(*info.AttackEvent)
		if ae.Info.Abil == "Surge of Lightning" {
			surges++
		}
	}, "test-surge-count")
	razorExec(t, c, action.ActionBurst, nil)
	for range 100 {
		advanceCoreFrame(c)
	}
	for range 2 {
		razorExec(t, c, action.ActionSkill, nil)
		for range 60 {
			advanceCoreFrame(c)
		}
	}
	for range 120 {
		advanceCoreFrame(c)
	}
	if surges != 1 {
		t.Errorf("expected 1 Surge of Lightning from a Sigil overflow during the burst, got %v", surges)
	}
}

// HitlagHaltFrames is in frames: 0.1s / 0.1s / 0.1s / 0.15s = 6 / 6 / 6 / 9.
func TestRazorNormalAttackHitlagInFrames(t *testing.T) {
	c, _ := razorMakeCore(t, 0)
	got := make(map[string]float64)
	c.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		ae := args[1].(*info.AttackEvent)
		got[ae.Info.Abil] = ae.Info.HitlagHaltFrames
	}, "test-hitlag")

	for range 4 {
		razorExec(t, c, action.ActionAttack, nil)
	}
	for range 120 {
		advanceCoreFrame(c)
	}
	want := map[string]float64{"Normal 0": 6, "Normal 1": 6, "Normal 2": 6, "Normal 3": 9}
	for abil, w := range want {
		v, ok := got[abil]
		if !ok {
			t.Errorf("%v did not hit", abil)
			continue
		}
		if math.Abs(v-w) > 1e-9 {
			t.Errorf("%v: expected HitlagHaltFrames %v, got %v", abil, w, v)
		}
	}
}
