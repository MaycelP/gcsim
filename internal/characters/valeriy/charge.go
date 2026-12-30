package valeriy

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
)

// TODO: count frames. Charged Attack frames are Kuki Shinobu's; Direct-Fire
// Mortar frames are estimates. Both hitbox sizes are estimates too.
var (
	chargeFrames []int
	mortarFrames [2][]int
)

const (
	chargeHitmark = 25
	mortarState   = 58
	mortarHit     = 36
	mortarHoldLag = 9 // hold detection, from a Charged Attack only
	mortarBuffLag = 5

	mortarMinPts = 40
	odStacksMax  = 15
	odDuration   = 18 * 60

	c1EnergyICDKey = "valeriy-c1-icd"
	c1EnergyICD    = 15 * 60
	c1EnergyBase   = 6.0
	c1EnergyPer10  = 1.5
	c1SpentCeil    = 100.0
)

func init() {
	chargeFrames = frames.InitAbilSlice(35) // CA -> N1/E/Q
	chargeFrames[action.ActionDash] = 31    // CA -> D
	chargeFrames[action.ActionJump] = 31    // CA -> J
	chargeFrames[action.ActionSwap] = 29    // CA -> Swap

	mortarFrames[0] = frames.InitAbilSlice(mortarState)                 // from a Normal Attack
	mortarFrames[1] = frames.InitAbilSlice(mortarState + mortarHoldLag) // from a Charged Attack
}

func (c *char) mortarReady() bool { return c.momentum >= mortarMinPts }

// NextQueueItemIsValid: the Mortar does not need a Normal Attack before it.
func (c *char) NextQueueItemIsValid(k keys.Char, a action.Action, p map[string]int) error {
	if a == action.ActionCharge && c.mortarReady() {
		return nil
	}
	return c.Character.NextQueueItemIsValid(k, a, p)
}

func (c *char) ChargeAttack(p map[string]int) (action.Info, error) {
	if c.mortarReady() {
		return c.mortar(true), nil
	}

	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Charge Attack",
		AttackTag:  attacks.AttackTagExtra,
		ICDTag:     attacks.ICDTagExtraAttack,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Physical,
		Durability: 25,
		Mult:       charge[c.TalentLvlAttack()],
	}
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 2.9), chargeHitmark, chargeHitmark)

	return action.Info{
		Frames:          frames.NewAbilFunc(chargeFrames),
		AnimationLength: chargeFrames[action.InvalidAction],
		CanQueueAfter:   chargeHitmark,
		State:           action.ChargeAttackState,
	}, nil
}

// mortar is Direct-Fire Mortar: Point-Blank Bombardment. It consumes all Impact
// Momentum at the hit; Offensive Directive follows a few frames later.
func (c *char) mortar(charged bool) action.Info {
	hit := mortarHit
	f := mortarFrames[0]
	if charged {
		hit += mortarHoldLag
		f = mortarFrames[1]
	}
	c.Core.Log.NewEvent("valeriy direct-fire mortar", glog.LogCharacterEvent, c.Index()).
		Write("momentum", c.momentum)

	c.QueueCharTask(func() {
		mult := mortar[c.TalentLvlAttack()]
		if c.Base.Cons >= 6 {
			// C6: +100% DMG, read as a multiplier on the talent value
			mult *= 2
		}
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "Direct-Fire Mortar: Point-Blank Bombardment",
			AttackTag:  attacks.AttackTagExtra,
			ICDTag:     attacks.ICDTagNone,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypePierce,
			Element:    attributes.Electro,
			Durability: 25,
			Mult:       mult,
		}
		// estimate: 4m circle in front of the player
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 1}, 4), 0, 0, c.c6CB)

		spent := c.momentum
		c.momentum = 0
		c.odSpent = spent
		c.c1Energy(spent)
	}, hit)
	c.QueueCharTask(c.grantDirective, hit+mortarBuffLag)

	return action.Info{
		Frames:          frames.NewAbilFunc(f),
		AnimationLength: f[action.InvalidAction],
		CanQueueAfter:   f[action.ActionSwap],
		State:           action.ChargeAttackState,
	}
}

// c1Energy: 6 Energy plus 1.5 per 10 points consumed beyond 40 (no rounding
// down), up to 15; once every 15s.
func (c *char) c1Energy(spent float64) {
	if c.Base.Cons < 1 || c.StatusIsActive(c1EnergyICDKey) {
		return
	}
	c.AddStatus(c1EnergyICDKey, c1EnergyICD, true)
	v := max(mortarMinPts, min(spent, c1SpentCeil))
	c.AddEnergy("valeriy-c1", c1EnergyBase+c1EnergyPer10*(v-mortarMinPts)*0.1)
}
