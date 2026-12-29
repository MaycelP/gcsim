package lohen

import (
	"fmt"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

var (
	burstFrames []int
	burstGadget int // burst press -> the gadget that deals the hits

	// burst hit times after the gadget spawns; first tick at spawn is assumed
	burstHitDelays = []int{12, 36, 42, 48, 54, 78}
)

const (
	burstAbil = "Manifest Judgment"

	// estimate: the burst state; the gadget spawns at burstGadgetPc of it
	burstLen      = 100
	burstToNext   = 102
	burstGadgetPc = 0.8775
)

func init() {
	// Burst
	burstGadget = fracCeil(burstLen, burstGadgetPc)
	burstFrames = frames.InitAbilSlice(burstToNext)
	burstFrames[action.ActionSwap] = burstLen
}

// Burst: Manifest Judgment. Energy, CD and the Masterstroke extension apply at
// the press. The gadget then reads and consumes Will to Win and deals six hits.
// C6's refill and C2 come at the end of the burst state, whose length is an
// estimate. No particles.
func (c *char) Burst(p map[string]int) (action.Info, error) {
	c6 := c.c6Crit()
	c.extendMode(burstExtend, "burst")
	c.ConsumeEnergy(0)
	c.SetCD(action.ActionBurst, burstCD*60)

	src := c.modeSrc
	c.QueueCharTask(func() { c.burstGadget(c6) }, burstGadget)
	c.QueueCharTask(func() {
		if c.modeSrc != src {
			return
		}
		c.c6Refill()
		c.c2Arm()
	}, burstLen)

	return action.Info{
		Frames:          frames.NewAbilFunc(burstFrames),
		AnimationLength: burstFrames[action.InvalidAction],
		CanQueueAfter:   burstFrames[action.ActionSwap], // earliest cancel
		State:           action.BurstState,
	}, nil
}

func (c *char) burstGadget(c6 bool) {
	if c.Base.Cons >= 4 && c.inMode() {
		c.will = c.willMax
	}
	w := c.will
	factor := willFactor(w, burstWillRatio)
	c.hexOnConsume(w)
	if !c.c6FreeWill() {
		c.will = 0
	}
	c.c4OnBurstGadget()
	c.Core.Log.NewEvent("lohen burst gadget", glog.LogCharacterEvent, c.Index()).
		Write("will", w).
		Write("factor", factor)

	for i, d := range burstHitDelays {
		c.Core.Tasks.Add(func() { c.burstHit(i, factor, c6) }, d)
	}
}

// burstAP: hit 1 is ahead of Lohen, the rest at the gadget (hit 6 larger).
func (c *char) burstAP(i int) info.AttackPattern {
	pl := c.Core.Combat.Player()
	switch i {
	case 0:
		return combat.NewCircleHitOnTarget(pl, info.Point{Y: 2}, 5)
	case len(burstHitDelays) - 1:
		return combat.NewCircleHitOnTarget(pl, info.Point{Y: 5}, 6.5)
	default:
		return combat.NewCircleHitOnTarget(pl, info.Point{Y: 5}, 5)
	}
}

func (c *char) burstHit(i int, factor float64, c6 bool) {
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       fmt.Sprintf("%v %v", burstAbil, i),
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		PoiseDMG:   40,
		Mult:       burst[c.TalentLvlBurst()] * factor,
	}
	snap := c.Snapshot(&ai)
	addC6CritDmg(&snap, c6)
	c.Core.QueueAttackWithSnap(ai, snap, c.burstAP(i), 0)
}
