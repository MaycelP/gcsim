package beidou

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/reactable"
)

const (
	revelationKey           = "beidou-revelation"
	revelationICDKey        = "beidou-revelation-icd"
	revelationICD           = 15 * 60
	revelationStackInterval = 0.8 * 60
	revelationCDReduction   = 4 * 60
	revelationEnergy        = 8
)

// Additionally, when inside a Polestar Field, Beidou will enter the Radiance: Stellar-Conduct state.
//
// Assumption: the C6 effects check this live during Stormbreaker.
func (c *char) isStellarRadiance() bool {
	if !c.revelation {
		return false
	}
	return c.StatusIsActive(reactable.PolestarFieldKey)
}

// When holding down on the Elemental Skill Tidecaller, 1 stack of power will accumulate every 0.8s,
// even when not under attack. This increases the DMG dealt at the point of unleashing.
//
// Assumptions: a stack counts like a hit taken toward the DMG Bonus (capped at 2), and stacks are
// timed from the start of the hold. A full 3s hold (estimate) gives 3 stacks.
func (c *char) revelationStacks(hold int) int {
	if !c.revelation {
		return 0
	}
	return hold / revelationStackInterval
}

// Additionally, holding down to unleash Tidecaller and hitting the opponent also gives extra boosts
// based on the power accumulated: every stack active decreases Beidou's Elemental Skill CD by 4s, as
// well as regenerates 8 Elemental Energy for her. This effect can trigger once every 15s.
//
// Estimate, not checked in game: no cap, so held stacks plus hits taken (at most 5) all count; the
// other reading caps the boost at 2. Also assumed: hits taken count on short holds, and a hold
// with 0 stacks does not start the 15s cooldown.
// TODO: verify the stack cap and whether hits taken count in game
func (c *char) makeRevelationCB(hold, stacks int) info.AttackCBFunc {
	if !c.revelation || hold <= 0 || stacks <= 0 {
		return nil
	}
	return func(a info.AttackCB) {
		if a.Target.Type() != info.TargettableEnemy {
			return
		}
		if c.StatusIsActive(revelationICDKey) {
			return
		}
		// extended by hitlag (assumption, not stated by the text)
		c.AddStatus(revelationICDKey, revelationICD, true)

		c.ReduceActionCooldown(action.ActionSkill, revelationCDReduction*stacks)
		c.AddEnergy(revelationKey, revelationEnergy*float64(stacks))
	}
}
