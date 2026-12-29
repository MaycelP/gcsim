package nefer

import (
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/gadget"
)

// Seed of Deceit: cannot be hit and never bursts. It does not count toward the Dendro Core
// limit (whether it should is not known).
const (
	seedLife   = 12 * 60
	seedRadius = 0.5 // seeds are never hit
)

type seed struct {
	*gadget.Gadget
}

func (c *char) newSeed(pos info.Point) *seed {
	s := &seed{}
	s.Gadget = gadget.New(c.Core, pos, seedRadius, info.GadgetTypSeedOfDeceit)
	s.Duration = seedLife
	c.seeds = append(c.seeds, s)
	return s
}

func (s *seed) HandleAttack(*info.AttackEvent) float64 { return 0 }

func (s *seed) Attack(*info.AttackEvent, glog.Event) (float64, bool) { return 0, false }

// liveSeeds drops seeds that are gone and returns how many are on the field.
func (c *char) liveSeeds() int {
	n := 0
	for _, s := range c.seeds {
		if c.seedOnField(s) {
			c.seeds[n] = s
			n++
		}
	}
	c.seeds = c.seeds[:n]
	return n
}

// seedOnField: alive and still in the gadget list (not absorbed or expired).
func (c *char) seedOnField(s *seed) bool {
	if !s.IsAlive() {
		return false
	}
	for _, g := range c.Core.Combat.Gadgets() {
		if g != nil && g.Key() == s.Key() {
			return true
		}
	}
	return false
}
