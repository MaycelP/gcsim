package characters

import (
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/ayato"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// One Shunsuiken swing gives 1 Namisen stack, however many opponents it hits. A1
// starts the swings at 2, 3 and 4 stacks (max 4 at C0). The bonus is flat DMG per
// stack, so the stacks can be read from each swing's flat DMG.
func TestAyatoNamisenOneStackPerSwing(t *testing.T) {
	c, trg := makeCore(3)
	prof := testhelper.DefaultProfile(keys.KamisatoAyato, testhelper.TestWeaponKey)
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

	flat := make(map[string]float64)
	hits := make(map[string]int)
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		flat[ae.Info.Abil] = ae.Info.FlatDmg
		hits[ae.Info.Abil]++
	}, "ayato-shunsuiken-flat")

	// keep the water illusion from exploding, which would max the stacks
	execWhenReady(t, c, action.ActionSkill, keys.KamisatoAyato, map[string]int{"illusion_delay": 300})
	for range 3 {
		execWhenReady(t, c, action.ActionAttack, keys.KamisatoAyato, nil)
		// Shunsuiken -> Shunsuiken takes 23f (hitmark at 5f)
		for range 23 {
			advanceCoreFrame(c)
		}
	}

	for _, abil := range []string{"Shunsuiken 0", "Shunsuiken 1", "Shunsuiken 2"} {
		if hits[abil] != 3 {
			t.Fatalf("expecting %v to hit all 3 enemies, got %v hits", abil, hits[abil])
		}
	}
	// Namisen DMG Bonus at talent level 1: 0.5611% Max HP per stack
	perStack := c.Player.ByIndex(idx).MaxHP() * 0.005611
	stacks := func(abil string) float64 { return flat[abil] / perStack }
	for i, abil := range []string{"Shunsuiken 0", "Shunsuiken 1", "Shunsuiken 2"} {
		if got := stacks(abil); math.Abs(got-float64(2+i)) > 0.05 {
			t.Errorf("expecting %v Namisen stacks before %v (1 stack per swing), got %.2f", 2+i, abil, got)
		}
	}
}

// Namisen is dispelled when Takimeguri Kanka ends, so the C2 Max HP bonus must
// be gone then, also when Ayato stays on the field.
func TestAyatoNamisenDispelledWhenStateEnds(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.KamisatoAyato, testhelper.TestWeaponKey)
	prof.Base.Cons = 2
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

	ayato := c.Player.ByIndex(idx)
	baseHP := ayato.MaxHP()

	// A1: the water illusion explodes (35f) and sets Namisen to the maximum of 5 stacks
	execWhenReady(t, c, action.ActionSkill, keys.KamisatoAyato, nil)
	for range 120 {
		advanceCoreFrame(c)
	}
	if !ayato.StatusIsActive("soukaikanka") {
		t.Fatalf("expecting Takimeguri Kanka to be active 2s after the Skill")
	}
	if got := ayato.MaxHP(); got <= baseHP*1.01 {
		t.Fatalf("expecting the C2 Max HP bonus during Takimeguri Kanka (base %v), got %v", baseHP, got)
	}

	// 6s state, no attacks and no swap: it runs out on field
	for range 6 * 60 {
		advanceCoreFrame(c)
	}
	if ayato.StatusIsActive("soukaikanka") {
		t.Fatalf("expecting Takimeguri Kanka to have ended")
	}
	if got := ayato.MaxHP(); math.Abs(got-baseHP) > 1e-6 {
		t.Errorf("expecting Max HP back at %v after Takimeguri Kanka ended (Namisen dispelled), got %v", baseHP, got)
	}
}

// Hitlag extends Takimeguri Kanka: the stacks last exactly as long as the state.
func TestAyatoNamisenDispelledWhenStateEndsWithHitlag(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.KamisatoAyato, testhelper.TestWeaponKey)
	prof.Base.Cons = 2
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

	ayato := c.Player.ByIndex(idx)
	baseHP := ayato.MaxHP()

	execWhenReady(t, c, action.ActionSkill, keys.KamisatoAyato, nil)
	start := c.F
	for range 10 {
		execWhenReady(t, c, action.ActionAttack, keys.KamisatoAyato, nil)
		for range 23 {
			advanceCoreFrame(c)
		}
	}
	for ayato.StatusIsActive("soukaikanka") {
		if got := ayato.MaxHP(); got <= baseHP*1.01 {
			t.Fatalf("frame %v: expecting the C2 Max HP bonus while Takimeguri Kanka is up (base %v), got %v", c.F, baseHP, got)
		}
		advanceCoreFrame(c)
	}
	if c.F-start <= 6*60 {
		t.Fatalf("expecting hitlag to extend Takimeguri Kanka past 6s, it ended after %v frames", c.F-start)
	}
	for range 3 {
		advanceCoreFrame(c)
	}
	if got := ayato.MaxHP(); math.Abs(got-baseHP) > 1e-6 {
		t.Errorf("expecting Max HP back at %v after Takimeguri Kanka ended (Namisen dispelled), got %v", baseHP, got)
	}
}
