package kachina

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

var burstFrames []int

const (
	burstAbil   = "Time to Get Serious!"
	burstOffset = 2.5
	burstRadius = 6.0

	// burst: strike, energy drain and CD
	burstHitmark     = 35
	burstEnergyDelay = 6
	burstCDDelay     = 1
)

func init() {
	// Q -> CA: not counted, set to Q -> N1
	burstFrames = frames.InitAbilSlice(59) // Q -> Walk
	burstFrames[action.ActionAttack] = 55
	burstFrames[action.ActionCharge] = 55 // not counted
	burstFrames[action.ActionSkill] = 53
	burstFrames[action.ActionDash] = 53
	burstFrames[action.ActionJump] = 53
	burstFrames[action.ActionSwap] = 50
}

func (c *char) Burst(p map[string]int) (action.Info, error) {
	wasRiding := c.twirly == twirlyRiding
	// the burst removes the independent Turbo Twirly at its start; it is
	// summoned again at the strike
	if c.twirly == twirlyIndependent {
		c.killGadget()
		c.Core.Log.NewEvent("kachina burst removes the independent turbo twirly", glog.LogCharacterEvent, c.Index())
	}
	// C2: +20 points, or enter the blessing with 20
	if c.Base.Cons >= 2 {
		if c.nightsoulState.HasBlessing() {
			c.nightsoulState.GeneratePoints(c2Points)
		} else {
			c.nightsoulState.EnterBlessing(c2Points)
		}
	}
	c.ConsumeEnergy(burstEnergyDelay)
	c.SetCDWithDelay(action.ActionBurst, burstCD*60, burstCDDelay)

	player := c.Core.Combat.Player()
	center := info.CalcOffsetPoint(player.Pos(), info.Point{Y: burstOffset}, player.Direction())
	ai := info.AttackInfo{
		ActorIndex:         c.Index(),
		Abil:               burstAbil,
		AttackTag:          attacks.AttackTagElementalBurst,
		ICDTag:             attacks.ICDTagNone,
		ICDGroup:           attacks.ICDGroupDefault,
		StrikeType:         attacks.StrikeTypeBlunt,
		Element:            attributes.Geo,
		Durability:         25,
		PoiseDMG:           150,
		Mult:               burst[c.TalentLvlBurst()],
		UseDef:             true,
		IgnoreInfusion:     true,
		HitlagHaltFrames:   0.02 * 60,
		HitlagFactor:       0.05,
		CanBeDefenseHalted: false,
	}
	ap := combat.NewCircleHitOnTarget(player, info.Point{Y: burstOffset}, burstRadius)
	c.Core.QueueAttack(ai, ap, burstHitmark, burstHitmark)

	c.Core.Tasks.Add(func() { c.burstStrike(center, wasRiding) }, burstHitmark)

	return action.Info{
		Frames:          frames.NewAbilFunc(burstFrames),
		AnimationLength: burstFrames[action.InvalidAction],
		CanQueueAfter:   earliestCancel(burstFrames),
		State:           action.BurstState,
	}, nil
}

// burstStrike creates the Turbo Drill Field and, if she was not riding and has
// points left, a new independent Turbo Twirly.
func (c *char) burstStrike(center info.Point, wasRiding bool) {
	c.fieldSrc++
	c.fieldCenter = center
	c.fieldEnd = c.Core.F + fieldDur*60
	c.Core.Log.NewEvent("kachina turbo drill field", glog.LogCharacterEvent, c.Index()).
		Write("center", center).
		Write("end", c.fieldEnd)
	if !wasRiding && c.twirly == twirlyNone && c.nightsoulState.HasBlessing() && c.nightsoulState.Points() > minPoints {
		c.createIndependent(center)
	}
	c.c1Absorb()
	if c.Base.Cons >= 4 {
		c.c4Tick(c.fieldSrc)
	}
}
