package danica

// More kit tests (forms, C2, C4, Charged Attack, frames). Expected values are typed from the 7.3
// talent text, or from Noelle's and Dehya's frame tables.

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
)

// edictHold swaps in at C2 (combat-entry Will to Protect) and uses the held attack.
func (r *rig) edictHold(t *testing.T) {
	t.Helper()
	r.waitAnim(action.ActionAttack)
	if err := r.c.Player.Exec(action.ActionAttack, keys.Danica, map[string]int{"hold": 1}); err != nil {
		t.Fatal(err)
	}
}

// Will to Protect's Royal Aegis "lasts until Danica leaves Maid: Royal Guard form", so C2's held
// attack ends it. At C4 the Cleaner Aegis replaces it and ends when she leaves the field.
func TestDanicaRoyalAegisEndsWithRoyalGuardForm(t *testing.T) {
	r := newRig(t, 2, 0)
	r.swapToDanica(t)
	r.tick(1)
	if r.c.Player.Shields.Get(shield.DanicaSkill) == nil {
		t.Fatal("no Royal Aegis from the combat-entry Will to Protect")
	}
	r.tick(purgeHitmark)
	r.edictHold(t)
	r.tick(purgeHitmark + 2)
	if r.d.form != formCombat {
		t.Fatalf("form %v after the held attack", r.d.form)
	}
	if r.c.Player.Shields.Get(shield.DanicaSkill) != nil {
		t.Fatal("the Royal Aegis outlived Royal Guard form at C2")
	}

	// C4: the held attack makes the Cleaner Aegis, and that one ends when she leaves
	r = newRig(t, 4, 0)
	r.swapToDanica(t)
	r.tick(purgeHitmark + 1)
	old := r.c.Player.Shields.Get(shield.DanicaSkill)
	r.edictHold(t)
	r.tick(purgeHitmark + 2)
	now := r.c.Player.Shields.Get(shield.DanicaSkill)
	if now == nil || now == old {
		t.Fatal("no new Aegis in Cleaner form at C4")
	}
	r.swapToPartner(t)
	r.tick(3)
	if r.c.Player.Shields.Get(shield.DanicaSkill) != nil {
		t.Fatal("C4's Cleaner Aegis survived her leaving the field")
	}
}

// Royal Guard form's own Aegis stays when she leaves the field (the form does too), and ends at
// its 25 s.
func TestDanicaRoyalAegisStaysWhenLeavingInRoyalGuard(t *testing.T) {
	r := newRig(t, 2, 0)
	r.swapToDanica(t)
	r.tick(1)
	aegis := r.c.Player.Shields.Get(shield.DanicaSkill)
	protectAt := r.d.formSrc
	r.tick(purgeHitmark)
	r.swapToPartner(t)
	r.tick(3)
	if r.c.Player.Shields.Get(shield.DanicaSkill) != aegis || r.d.form != formGuardian {
		t.Fatal("the Royal Aegis or Royal Guard form ended when she left the field")
	}
	r.tick(protectAt + 25*60 - r.c.F - 1)
	if r.c.Player.Shields.Get(shield.DanicaSkill) == nil {
		t.Fatal("the Royal Aegis ended before its 25 s")
	}
	r.tick(3)
	if r.c.Player.Shields.Get(shield.DanicaSkill) != nil {
		t.Fatal("the Royal Aegis outlived its 25 s")
	}
}

// The held attack is a Skill use, so it resets the Normal Attack sequence: after N1, N2 and a held
// Will to Purge the next string starts over and skips one, giving Normal 2, not 3.
func TestDanicaHeldAttackResetsTheNormalSequence(t *testing.T) {
	r := newRig(t, 2, 0)
	r.swapToDanica(t)
	r.tick(purgeHitmark + 1)
	r.exec(t, action.ActionAttack)
	r.exec(t, action.ActionAttack)
	if r.d.NormalCounter != 2 {
		t.Fatalf("setup: counter %d after two attacks", r.d.NormalCounter)
	}
	r.edictHold(t)
	if r.d.NormalCounter != 0 {
		t.Fatalf("counter %d after the held Will to Purge, want 0", r.d.NormalCounter)
	}
	r.tick(purgeHitmark + 2)
	r.exec(t, action.ActionAttack)
	r.tick(30)
	// hit names count from 0: "Anchor Normal 1" is the second stage
	if r.instances("Anchor Normal 1") != 2 || r.instances("Anchor Normal 2") != 0 {
		t.Fatalf("after the held purge the next attack was not the second stage (skipping 1): second %d third %d",
			r.instances("Anchor Normal 1"), r.instances("Anchor Normal 2"))
	}
}

// "The corresponding enhancements are removed when Danica leaves her Attendant Form." C2's held
// attack leaves Royal Guard form, so the Burst's window ends: no Cleaner refill and Will to Purge
// at 150% of the plain row.
func TestDanicaHeldAttackEndsTheBurstWindow(t *testing.T) {
	r := newRig(t, 2, 0)
	r.radiance()
	r.swapToDanica(t)
	r.tick(2)
	r.d.Energy = r.d.EnergyMax
	r.exec(t, action.ActionBurst)
	r.tick(2)
	if !r.d.guardOn {
		t.Fatal("setup: Royal Guard not enhanced after the Burst in Radiance")
	}
	r.edictHold(t)
	if r.d.guardOn || r.d.restored || r.d.excitement != 0 || r.d.combatEnhancement() != 0 {
		t.Fatalf("after the held attack: guard %v refilled %v Will to Cleanse %v bonus %v",
			r.d.guardOn, r.d.restored, r.d.excitement, r.d.combatEnhancement())
	}
	r.tick(purgeHitmark + 2)
	hits := r.hits[onFieldAbil+stellarText]
	if len(hits) == 0 || !near(hits[0].Info.Mult, 1.5*skillOnfield[9]) {
		t.Fatalf("held Will to Purge %v, want 150%% of the row %v", hits, skillOnfield[9])
	}
	r.tick(30)
	if r.d.restored || r.d.excitement != 0 {
		t.Fatal("the Cleaner enhancement attached later in the same 20s")
	}
}

// The held attack is "the special Elemental Skill Will to Purge": a Skill use.
func TestDanicaHeldAttackIsASkillUse(t *testing.T) {
	r := newRig(t, 2, 0)
	r.swapToDanica(t)
	r.tick(purgeHitmark + 1)
	skills := 0
	r.c.Events.Subscribe(event.OnSkill, func(args ...any) { skills++ }, "test-skill")
	r.edictHold(t)
	if skills != 1 {
		t.Fatalf("%d OnSkill events from the held Will to Purge, want 1", skills)
	}
	if got := r.c.Player.CurrentState(); got != action.SkillState {
		t.Fatalf("state %v, want the Skill state", got)
	}
}

// Noelle's Charged Attack: poise 60 / 120, hitlag 0.03s / 0.15s, defense halt; hitboxes radius 3
// (offset 0.3) and 3.5.
func TestDanicaChargedAttackPoiseAndHitlag(t *testing.T) {
	r := newRig(t, 0, 0)
	r.bringOnField()
	r.exec(t, action.ActionCharge)
	r.tick(200)
	spin, fin := r.hits["Charge Attack"], r.hits["Charge Attack (Finisher)"]
	if len(spin) == 0 || len(fin) == 0 {
		t.Fatalf("%d spin and %d final hits", len(spin), len(fin))
	}
	check := func(name string, ai info.AttackInfo, poise, halt float64) {
		if ai.PoiseDMG != poise || !near(ai.HitlagHaltFrames, halt*60) || ai.HitlagFactor != 0.01 || !ai.CanBeDefenseHalted {
			t.Errorf("%s: poise %v halt %v factor %v defense halt %v", name, ai.PoiseDMG, ai.HitlagHaltFrames, ai.HitlagFactor, ai.CanBeDefenseHalted)
		}
		if ai.Element != attributes.Physical {
			t.Errorf("%s is %v", name, ai.Element)
		}
	}
	check("spin", spin[0].Info, 60, 0.03)
	check("final", fin[0].Info, 120, 0.15)
	if got := chargeHitboxes; got[0] != 3 || got[1] != 3.5 || chargeOffsets[0] != 0.3 {
		t.Errorf("hitboxes %v offsets %v", got, chargeOffsets)
	}
}

// Noelle's final -> x counts from the final's own 26 f windup: N1 106, Skill and Burst 63, walk
// 103, anything else 108; dash, jump and swap at the hit. Her windup is 56, 11 less after N3.
func TestDanicaChargedAttackFramesAreNoelles(t *testing.T) {
	r := newRig(t, 0, 0)
	r.bringOnField()
	act, err := r.d.ChargeAttack(map[string]int{"spins": 1})
	if err != nil {
		t.Fatal(err)
	}
	final := 56 + 23 + 13 + 26
	want := map[action.Action]int{
		action.ActionAttack: final - 26 + 106,
		action.ActionSkill:  final - 26 + 63,
		action.ActionBurst:  final - 26 + 63,
		action.ActionWalk:   final - 26 + 103,
		action.ActionDash:   final,
		action.ActionJump:   final,
		action.ActionSwap:   final,
	}
	for next, w := range want {
		if got := act.Frames(next); got != w {
			t.Errorf("charge -> %v: %d f, want %d", next, got, w)
		}
	}
	if got := act.AnimationLength; got != final-26+108 {
		t.Errorf("length %d, want %d", got, final-26+108)
	}

	// after N3 the windup is 11 f shorter, after N1 it is not
	for _, tc := range []struct{ counter, windup int }{{3, 45}, {1, 56}} {
		r = newRig(t, 0, 0)
		r.bringOnField()
		r.exec(t, action.ActionAttack)
		r.d.NormalCounter = tc.counter
		if got := r.d.chargeWindupFrames(); got != tc.windup {
			t.Errorf("windup after counter %d: %d, want %d", tc.counter, got, tc.windup)
		}
	}
}

// Dehya's Skill cancels (Burst 29, dash 26, jump 28, swap 25) kept at the same distance from
// Danica's estimated Burst cancel (39).
func TestDanicaSkillCancelsKeepDehyasDistances(t *testing.T) {
	burst := skillFrames[action.ActionBurst]
	if burst != 39 {
		t.Fatalf("counted Skill -> Burst %d, want 39", burst)
	}
	want := map[action.Action]int{
		action.ActionDash: burst - (29 - 26),
		action.ActionJump: burst - (29 - 28),
		action.ActionSwap: burst - (29 - 25),
	}
	for next, w := range want {
		if got := skillFrames[next]; got != w {
			t.Errorf("Skill -> %v: %d, want %d", next, got, w)
		}
	}
}

// N3's second hit is 14 f after the first on her own clock, so the first hit's hitlag delays it.
func TestDanicaThirdStageSecondHitWaitsForHitlag(t *testing.T) {
	r := newRig(t, 0, 0)
	r.c.Combat.EnableHitlag = true
	r.bringOnField()
	r.d.NormalCounter = 2
	r.exec(t, action.ActionAttack)
	r.tick(attackHitmarks[2][1] + 10)
	hits := r.hits["Normal 2"]
	if len(hits) < 2 {
		t.Fatalf("%d hits", len(hits))
	}
	first, last := hits[0].SourceFrame, hits[len(hits)-1].SourceFrame
	gap := 14
	halt := int(attackHitlagHaltFrame[2]*60) + 1
	if got := last - first; got <= gap || got > gap+halt {
		t.Fatalf("second hit %d f after the first, want 14 f plus the first hit's hitlag (at most %d)", got, gap+halt)
	}
}

// The Will to Cleanse field has the game's name.
func TestDanicaWillToCleanseField(t *testing.T) {
	r := newRig(t, 0, 0)
	r.summon()
	r.d.excitement = 75
	got, err := r.d.Condition([]string{"will-to-cleanse"})
	if err != nil || got != 75.0 {
		t.Fatalf("will-to-cleanse = %v, %v", got, err)
	}
}
