package vesna

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

var (
	chargeFrames    []int
	chargeModeCheck int

	chargeHitNorm = 0.4615384
)

const (
	// estimate: Odette's Charged Attack hit.
	chargeHitmark      = 30
	chargeHitlag       = 0.03
	chargeHitlagFactor = 0.01
)

func init() {
	caFrozen := hitlagFrames(chargeHitlag, chargeHitlagFactor, false)

	chargeModeCheck = modeCheckFrame(chargeHitmark, chargeHitNorm)

	// Charged Attack. Counted: -> N1, skill, burst. Walk, dash, jump, swap:
	// estimate (Odette's shape).
	caN1 := realToChar(48, caFrozen)
	caWS := realToChar(33, caFrozen)
	chargeFrames = frames.InitAbilSlice(caN1)
	chargeFrames[action.ActionAttack] = caN1
	chargeFrames[action.ActionSkill] = caWS
	chargeFrames[action.ActionBurst] = caWS
	chargeFrames[action.ActionDash] = chargeHitmark
	chargeFrames[action.ActionJump] = chargeHitmark
	chargeFrames[action.ActionWalk] = caN1 - 1
	chargeFrames[action.ActionSwap] = chargeHitmark
}

// ChargeAttack: one hit. In Armed for Action it is non-overridable Anemo and
// summons two Wind Pinions.
func (c *char) ChargeAttack(p map[string]int) (action.Info, error) {
	wind := false
	c.QueueCharTask(func() { wind = c.inMode() }, chargeModeCheck)

	c.QueueCharTask(func() {
		ai := info.AttackInfo{
			ActorIndex:       c.Index(),
			Abil:             "Charge",
			AttackTag:        attacks.AttackTagExtra,
			ICDTag:           attacks.ICDTagExtraAttack,
			ICDGroup:         attacks.ICDGroupDefault,
			StrikeType:       attacks.StrikeTypeSlash,
			PoiseDMG:         120,
			Element:          attributes.Physical,
			Durability:       25,
			Mult:             charge[c.TalentLvlAttack()],
			HitlagFactor:     chargeHitlagFactor,
			HitlagHaltFrames: chargeHitlag * 60,
		}
		if wind {
			ai.Element = attributes.Anemo
			ai.IgnoreInfusion = true
		}
		c.Core.QueueAttack(
			ai,
			combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 0.57}, 3),
			0,
			0,
		)
		c.summonPinions(pinionsCharge, pinionTravelCA)
	}, chargeHitmark)

	return action.Info{
		Frames:          frames.NewAbilFunc(chargeFrames),
		AnimationLength: chargeFrames[action.InvalidAction],
		CanQueueAfter:   chargeHitmark,
		State:           action.ChargeAttackState,
	}, nil
}
