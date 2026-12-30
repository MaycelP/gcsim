package vesna

import (
	"errors"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
)

// C6: the skill button also unleashes Transpose in the window, instead of
// another Lv. 3 Windborne Sword.
func TestC6TransposeBySkill(t *testing.T) {
	r := newRig(t, 6, 6)
	r.toLv3()
	uses := r.v.lv3Uses
	r.do(action.ActionSkill)
	r.tick(transposeBladeHitmark + 10)
	if len(r.hitsNamed("Windborne Sword: Transpose")) != 1 || len(r.hitsNamed("Windborne Sword: Transpose (Spirit Blade)")) != 1 {
		t.Errorf("want one Transpose hit and one Transpose Spirit Blade from the skill button")
	}
	if r.v.lv3Uses != uses {
		t.Errorf("Lv. 3 uses %v, want %v: Transpose is not a Windborne Sword", r.v.lv3Uses, uses)
	}
}

// C6: leaving the field closes the Transpose window; it also ends Armed for
// Action and clears Disciplinary Action (A1).
func TestSwapClosesWindowModeAndA1(t *testing.T) {
	r := newRig(t, 6, 6)
	r.toLv3()
	if !r.v.transposeReady() || !r.v.inMode() || r.v.a1.Count() == 0 {
		t.Fatalf("before swap: transpose %v mode %v stacks %v", r.v.transposeReady(), r.v.inMode(), r.v.a1.Count())
	}
	r.core.Events.Emit(event.OnCharacterSwap, r.v.Index(), r.v.Index()+1)
	if r.v.transposeReady() || r.v.inMode() || r.v.a1.Count() != 0 || r.v.essence != 0 {
		t.Errorf("after swap: transpose %v mode %v stacks %v essence %v, want false false 0 0",
			r.v.transposeReady(), r.v.inMode(), r.v.a1.Count(), r.v.essence)
	}
}

// C6: both Transpose hits can drop the skill's particle (one per 2.5 s).
func TestC6TransposeParticle(t *testing.T) {
	r := newRig(t, 6, 6)
	r.toLv3()
	// let the Lv. 3 blades land and the particle ICD run out, inside the 5 s
	// window
	r.tick(lv3FinalHitmark + particleICD + 10)
	if !r.v.transposeReady() {
		t.Fatal("window closed too early")
	}
	before := r.particles
	r.do(action.ActionAttack)
	r.tick(transposeHitmark + r.v.ParticleDelay + 5)
	if got := r.particles - before; got != particleCount {
		t.Errorf("particles from Transpose %v, want %v", got, particleCount)
	}
}

// C6: a Charged Attack cannot follow a Transpose from the attack button,
// with an error that says why; attack, attack, charge works.
func TestC6ChargeAfterTranspose(t *testing.T) {
	r := newRig(t, 6, 6)
	r.toLv3()
	r.do(action.ActionAttack) // Transpose
	err := r.v.NextQueueItemIsValid(keys.Vesna, action.ActionCharge, nil)
	if !errors.Is(err, errChargeAfterTranspose) {
		t.Fatalf("charge after Transpose: got %v, want errChargeAfterTranspose", err)
	}
	r.do(action.ActionAttack) // N1
	if err := r.v.NextQueueItemIsValid(keys.Vesna, action.ActionCharge, nil); err != nil {
		t.Errorf("charge after N1: %v", err)
	}
	if len(r.hitsNamed("Windborne Sword: Transpose")) != 1 {
		t.Errorf("want one Transpose")
	}

	// a charge straight after a skill keeps the generic error
	r = newRig(t, 6, 6)
	r.do(action.ActionSkill)
	err = r.v.NextQueueItemIsValid(keys.Vesna, action.ActionCharge, nil)
	if !errors.Is(err, player.ErrInvalidChargeAction) {
		t.Errorf("charge after skill: got %v, want ErrInvalidChargeAction", err)
	}
}

// A Lv. 3 pressed while the previous Lv. 3's checker is live and reaching
// the use cap ends Armed for Action at the press; its blades still land.
func TestLv3ChainedExit(t *testing.T) {
	r := newRig(t, 0, 6)
	r.toLv3() // Lv. 3 use 1
	r.v.essence = essenceMax
	r.do(action.ActionSkill) // use 2
	if !r.v.inMode() {
		t.Fatal("mode ended before the cap")
	}
	r.do(action.ActionSkill) // use 3, pressed at the earliest cancel
	if r.v.inMode() {
		t.Errorf("the chained capping Lv. 3 must end the mode at the press")
	}
	r.tick(lv3FinalHitmark + 1)
	if got := len(r.hitsNamed("Spirit Blade (Lv. 3 Final Hit)")); got != 3 {
		t.Errorf("%v Lv. 3 final hits, want 3", got)
	}
}
