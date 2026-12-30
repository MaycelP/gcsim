package mitya

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// Elemental Burst: Analysis: Gradient Theory. The hit comes after the animation and creates
// 3 Beacons.

var burstFrames []int

const (
	burstHitmark    = 112
	burstCancel     = 95 // estimate, not measured
	burstBeaconStep = 9  // 0.15s
	burstBeacons    = 3
)

func init() {
	burstFrames = frames.InitAbilSlice(burstCancel)
}

func (c *char) Burst(p map[string]int) (action.Info, error) {
	lvl := c.TalentLvlBurst()
	c.Core.Tasks.Add(func() {
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "Analysis: Gradient Theory",
			AttackTag:  attacks.AttackTagElementalBurst,
			ICDTag:     attacks.ICDTagNone,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Electro,
			Durability: 50,
			Mult:       burstAtk[lvl],
			FlatDmg:    burstEM[lvl] * c.Stat(attributes.EM),
		}
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, burstRadius), 0, 0)
		c.createBeacon("burst")
		for i := 1; i < burstBeacons; i++ {
			c.Core.Tasks.Add(func() { c.createBeacon("burst") }, i*burstBeaconStep)
		}
	}, burstHitmark)

	c.ConsumeEnergy(5)
	c.SetCD(action.ActionBurst, 15*60)

	return action.Info{
		Frames:          frames.NewAbilFunc(burstFrames),
		AnimationLength: burstFrames[action.InvalidAction],
		CanQueueAfter:   burstFrames[action.ActionSwap],
		State:           action.BurstState,
	}, nil
}
