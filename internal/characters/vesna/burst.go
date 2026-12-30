package vesna

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
)

var burstFrames []int

const (
	// counted: burst press -> Spirit Blade hit.
	burstHitmark = 139
	burstCD      = 15 * 60
	// estimate: Odette's energy drain delay.
	burstEnergyDrainDelay = 7
	// The burst blade samples Radiance when it appears and hits 0.55 s later.
	// 33 frames before the hit is inferred, not confirmed.
	burstGadgetThink = 33
)

func init() {
	// Burst. Counted: -> N1, swap, skill (118 includes input delay). Dash, jump,
	// walk: estimate (Odette's, scaled by ~1.1). Length: estimate.
	burstFrames = frames.InitAbilSlice(138)
	burstFrames[action.ActionAttack] = 126
	burstFrames[action.ActionSkill] = 118
	burstFrames[action.ActionDash] = 119
	burstFrames[action.ActionJump] = 120
	burstFrames[action.ActionSwap] = 130
}

// Burst: one Spirit Blade hit; +30 Sword Essence (also outside Armed for
// Action) and +1 A1 stack. It does not extend Armed for Action. The blade's
// position is fixed at the press (estimate).
func (c *char) Burst(p map[string]int) (action.Info, error) {
	c.addEssence("burst", essenceBurst)
	c.a1Gain("burst")

	ap := c.bladePattern(bladeBurst)
	spawn := burstHitmark - burstGadgetThink
	c.Core.Tasks.Add(func() {
		radiant := c.radiant()
		c.Core.Tasks.Add(func() { c.spiritBlade(bladeBurst, radiant, ap) }, burstGadgetThink)
	}, spawn)

	c.ConsumeEnergy(burstEnergyDrainDelay)
	c.SetCD(action.ActionBurst, burstCD)

	return action.Info{
		Frames:          frames.NewAbilFunc(burstFrames),
		AnimationLength: burstFrames[action.InvalidAction],
		CanQueueAfter:   earliestCancel(burstFrames),
		State:           action.BurstState,
	}, nil
}
