package reactable

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/attributes"
)

func stellarSwirlOnce(t *testing.T, level2 bool) int {
	t.Helper()
	c, _ := testCoreWithTrgs(1)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Flags.Custom[StellarSwirlEnableKey] = 1
	if level2 {
		c.Flags.Custom[StellarVortexLevel2Key] = 1
	}
	c.QueueAttackEvent(makeSTAttack(attributes.Cryo, 25, 0), 0)
	advanceCoreFrame(c)
	c.QueueAttackEvent(makeSTAttack(attributes.Anemo, 25, 0), 0)
	advanceCoreFrame(c)
	return int(c.Flags.Custom[sswStackKey])
}

func TestStellarVortexLevel2(t *testing.T) {
	if got := stellarSwirlOnce(t, false); got != 1 {
		t.Errorf("new vortex: expected 1 stack, got %v", got)
	}
	// Level 2 is the third stack (sswStackMult)
	if got := stellarSwirlOnce(t, true); got != 3 {
		t.Errorf("new vortex with %v: expected 3 stacks, got %v", StellarVortexLevel2Key, got)
	}
}

func TestStellarVortexLevel2Cooldown(t *testing.T) {
	c := testCore()
	c.Flags.Custom[StellarVortexLevel2Key] = 1
	r := &Reactable{core: c}
	r.raiseNewVortex()
	if got := r.sswStacks(); got != 2 {
		t.Fatalf("expected 2 stacks added, got %v", got)
	}
	// once every 1s
	advanceCoreFrameMultiple(c, 59)
	r.raiseNewVortex()
	if got := r.sswStacks(); got != 2 {
		t.Errorf("raised again within 1s: %v stacks", got)
	}
	advanceCoreFrameMultiple(c, 1)
	r.raiseNewVortex()
	if got := r.sswStacks(); got != 4 {
		t.Errorf("not raised again after 1s: %v stacks", got)
	}
}

func TestPolestarFieldExtraStacks(t *testing.T) {
	for _, tc := range []struct {
		extra, recorded, want float64
	}{
		{0, 0, 0},
		{0, 5, 5},
		{1, 0, 1},
		{1, 5, 6},
		{1, sscMaxStacks, sscMaxStacks},
	} {
		c := testCore()
		c.Flags.Custom[PolestarFieldExtraStacksKey] = tc.extra
		c.Flags.Custom[sscRecordKey] = tc.recorded
		r := &Reactable{core: c}
		r.newPolestarField()
		if got := c.Flags.Custom[PolestarFieldStacksKey]; got != tc.want {
			t.Errorf("extra %v, recorded %v: expected %v stacks, got %v", tc.extra, tc.recorded, tc.want, got)
		}
	}
}
