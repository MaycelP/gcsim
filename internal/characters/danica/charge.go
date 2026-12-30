package danica

import (
	"errors"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// `spins` param: spin slashes (default 1, at most 5s) before the final. Noelle's frames, poise,
// hitlag and hitboxes. Simplified: the final is always played, and all Stamina is taken at the
// press instead of drained over time.

var (
	chargeFrames []int // from the final hit; 0: at the final hit

	chargePoiseDMG        = []float64{60, 120} // spin, final
	chargeHitlagHaltFrame = []float64{0.03, 0.15}
	chargeHitboxes        = []float64{3, 3.5}
	chargeOffsets         = []float64{0.3, 0}
)

const (
	chargeMaxFrames = attackCaMaxS * 60

	// Charged Attack: Noelle's
	chargeWindup            = 56 // from idle
	chargeWindupAfterN3     = 11 // windup saved after the third Normal Attack
	chargeWindupAfterCA     = 15
	chargeWindupAfterPlunge = 9
	chargeWindupAfterDash   = 12
	chargeSpin              = 23 // windup -> each spin hit
	chargeTransition        = 13 // last spin -> final
	chargeFinal             = 26 // final's own windup -> hit
)

func init() {
	// charge final hit -> x: Noelle's final -> x less her final's 26 f windup
	chargeFrames = frames.InitAbilSlice(108 - chargeFinal)
	chargeFrames[action.ActionAttack] = 106 - chargeFinal
	chargeFrames[action.ActionSkill] = 63 - chargeFinal
	chargeFrames[action.ActionBurst] = 63 - chargeFinal
	chargeFrames[action.ActionWalk] = 103 - chargeFinal
	chargeFrames[action.ActionDash] = 0
	chargeFrames[action.ActionJump] = 0
	chargeFrames[action.ActionSwap] = 0
}

func (c *char) chargeSpins(p map[string]int) int {
	spins, ok := p["spins"]
	if !ok {
		return 1
	}
	return min(max(spins, 1), max(chargeMaxFrames/chargeSpin, 1))
}

func (c *char) ActionStam(a action.Action, p map[string]int) float64 {
	if a == action.ActionCharge {
		return attackCaStam * float64(c.chargeSpins(p)*chargeSpin) / 60
	}
	return c.Character.ActionStam(a, p)
}

func (c *char) chargeWindupFrames() int {
	windup := chargeWindup
	switch c.Core.Player.CurrentState() {
	case action.NormalAttackState:
		if c.NormalCounter == 3 {
			windup -= chargeWindupAfterN3
		}
	case action.ChargeAttackState:
		windup -= chargeWindupAfterCA
	case action.PlungeAttackState:
		windup -= chargeWindupAfterPlunge
	case action.DashState:
		windup -= chargeWindupAfterDash
	}
	return windup
}

func (c *char) ChargeAttack(p map[string]int) (action.Info, error) {
	if c.anchorLive() {
		return action.Info{}, errors.New("danica: no Charged Attack while the Storm Anchor is out")
	}
	spins := c.chargeSpins(p)
	lvl := c.TalentLvlAttack()
	windup := c.chargeWindupFrames()

	for i := 1; i <= spins; i++ {
		c.QueueCharTask(func() { c.queueChargeHit(0, attackCaSpin[lvl]) }, windup+i*chargeSpin)
	}
	final := windup + spins*chargeSpin + chargeTransition + chargeFinal
	c.QueueCharTask(func() { c.queueChargeHit(1, attackCaFinal[lvl]) }, final)

	atkspd := c.Stat(attributes.AtkSpd)
	return action.Info{
		Frames: func(next action.Action) int {
			f := chargeFrames[next]
			if f == 0 {
				return final
			}
			return final + frames.AtkSpdAdjust(f, atkspd)
		},
		AnimationLength: final + chargeFrames[action.InvalidAction],
		CanQueueAfter:   final,
		State:           action.ChargeAttackState,
	}, nil
}

func (c *char) queueChargeHit(i int, mult float64) {
	ai := info.AttackInfo{
		ActorIndex:         c.Index(),
		Abil:               "Charge Attack",
		AttackTag:          attacks.AttackTagExtra,
		ICDTag:             attacks.ICDTagNormalAttack,
		ICDGroup:           attacks.ICDGroupDefault,
		StrikeType:         attacks.StrikeTypeBlunt,
		PoiseDMG:           chargePoiseDMG[i],
		Element:            attributes.Physical,
		Durability:         25,
		Mult:               mult,
		HitlagFactor:       0.01,
		HitlagHaltFrames:   chargeHitlagHaltFrame[i] * 60,
		CanBeDefenseHalted: true,
	}
	if i == 1 {
		ai.Abil = "Charge Attack (Finisher)"
	}
	ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: chargeOffsets[i]}, chargeHitboxes[i])
	c.Core.QueueAttack(ai, ap, 0, 0)
}
