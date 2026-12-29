package kachina

import (
	"errors"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

var chargeFrames []int

const chargeHitmark = 21

func init() {
	// CA -> dash / jump: not counted, set to the hitmark
	chargeFrames = frames.InitAbilSlice(56) // CA -> Walk
	chargeFrames[action.ActionAttack] = 54
	chargeFrames[action.ActionSkill] = 50
	chargeFrames[action.ActionBurst] = 50
	chargeFrames[action.ActionSwap] = 49
	chargeFrames[action.ActionDash] = chargeHitmark
	chargeFrames[action.ActionJump] = chargeHitmark
}

// Charged Attack: a 0.8 m hit carried 1 m ahead of her lunge. No hitlag.
func (c *char) ChargeAttack(p map[string]int) (action.Info, error) {
	if c.twirly == twirlyRiding {
		return action.Info{}, errors.New("kachina: no charged attack while riding Turbo Twirly")
	}
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Charge",
		AttackTag:  attacks.AttackTagExtra,
		ICDTag:     attacks.ICDTagExtraAttack,
		ICDGroup:   attacks.ICDGroupPoleExtraAttack,
		StrikeType: attacks.StrikeTypeSpear,
		Element:    attributes.Physical,
		Durability: 25,
		PoiseDMG:   120,
		Mult:       charge[c.TalentLvlAttack()],
	}
	ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 1.0}, 0.8)
	c.Core.QueueAttack(ai, ap, chargeHitmark, chargeHitmark)

	return action.Info{
		Frames:          frames.NewAbilFunc(chargeFrames),
		AnimationLength: chargeFrames[action.InvalidAction],
		CanQueueAfter:   earliestCancel(chargeFrames),
		State:           action.ChargeAttackState,
	}, nil
}
