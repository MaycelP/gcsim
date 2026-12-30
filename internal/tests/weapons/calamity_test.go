package weapons

import (
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/weapons/spear/calamity"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/keys"
)

// calamityStacks reads the Consummation stacks from the wearer's ATK% above base (3.2%
// per stack at R1, on field); base is the ATK% before the first skill use.
func calamityStacks(c *core.Core, base float64) int {
	return int(math.Round((c.Player.ByIndex(0).Stat(attributes.ATKP) - base) / 0.032))
}

// A second Skill while stacks are building must not build them faster than one per second.
func TestCalamityQuellerOneStackPerSecondOnRecast(t *testing.T) {
	c, _ := makeCore()
	makeTeam(t, c, 1, 0, keys.CalamityQueller)

	base := c.Player.ByIndex(0).Stat(attributes.ATKP)

	// first cast at frame 0, second cast at frame 28
	c.Events.Emit(event.OnSkill)
	for c.F < 28 {
		c.F++
		c.Tick()
	}
	c.Events.Emit(event.OnSkill)

	// from the first cast on, at most one stack per elapsed second
	for c.F < 500 {
		c.F++
		c.Tick()
		if got, limit := calamityStacks(c, base), c.F/60; got > limit {
			t.Fatalf("frame %v: %v stacks, want at most %v (one per second since the first cast)", c.F, got, limit)
		}
	}
	if got := calamityStacks(c, base); got != 6 {
		t.Errorf("frame %v: %v stacks, want 6", c.F, got)
	}
}

// A single cast builds one stack per second up to 6.
func TestCalamityQuellerSingleCastStacks(t *testing.T) {
	c, _ := makeCore()
	makeTeam(t, c, 1, 0, keys.CalamityQueller)

	base := c.Player.ByIndex(0).Stat(attributes.ATKP)

	c.Events.Emit(event.OnSkill)
	for c.F < 500 {
		c.F++
		c.Tick()
		want := min(c.F/60, 6)
		if got := calamityStacks(c, base); got != want {
			t.Fatalf("frame %v: %v stacks, want %v", c.F, got, want)
		}
	}
}
