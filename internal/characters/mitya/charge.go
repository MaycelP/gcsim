package mitya

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// Charged Attack: a plain catalyst Charged Attack or, while his Overloaded Core is out and
// he holds at least 1 Beacon, Gradient Detonation (no Stamina): 1 Electro hit, then one
// Beacon consumed per step, each a Stellar-Conduct hit, until no Beacon is left or after
// the `beacons` param steps.

var chargeFrames []int

const (
	// TODO: plain Charged Attack frames are Yae Miko's
	chargeHitmark = 90
	// Gradient Detonation's opening hit
	gdFirstHitmark = 21
	// opening hit -> first Beacon hit
	gdFirstBeacon = 41
	// Beacon to Beacon
	gdInterval = 18
	// the last Beacon of a hold of 2 or more lands later than the spacing
	gdLastGap = 30
	// last Beacon -> next action, estimate
	// TODO: assumed the same for Normal Attack, Charged Attack, dash, jump and walk
	gdReleaseLag = 14
)

// gdBeaconAt returns the frame of Beacon i (from 0) of a hold of steps Beacons, counted from
// the press.
func gdBeaconAt(i, steps int) int {
	f := gdFirstHitmark + gdFirstBeacon
	if i == 0 {
		return f
	}
	if i == steps-1 {
		return f + (steps-2)*gdInterval + gdLastGap
	}
	return f + i*gdInterval
}

func init() {
	chargeFrames = frames.InitAbilSlice(96) // CA -> N1/E/Q
	chargeFrames[action.ActionCharge] = 95  // CA -> CA
	chargeFrames[action.ActionDash] = 46    // CA -> D
	chargeFrames[action.ActionJump] = 47    // CA -> J
	chargeFrames[action.ActionSwap] = 94    // CA -> Swap
}

func (c *char) gdReady() bool {
	return c.coreNow() == coreOverloaded && c.beaconCount() > 0
}

func (c *char) ActionStam(a action.Action, p map[string]int) float64 {
	if a == action.ActionCharge && c.gdReady() {
		return 0
	}
	return c.Character.ActionStam(a, p)
}

func (c *char) ChargeAttack(p map[string]int) (action.Info, error) {
	if c.gdReady() {
		return c.gradientDetonation(p), nil
	}
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Charge Attack",
		AttackTag:  attacks.AttackTagExtra,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       charge[c.TalentLvlAttack()],
	}

	// skip CA windup if we're in NA animation
	windup := 0
	if c.Core.Player.CurrentState() == action.NormalAttackState {
		windup = 14
	}
	c.Core.QueueAttack(
		ai,
		combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, chargeRadius),
		chargeHitmark-windup,
		chargeHitmark-windup,
	)

	return action.Info{
		Frames:          func(next action.Action) int { return chargeFrames[next] - windup },
		AnimationLength: chargeFrames[action.InvalidAction] - windup,
		CanQueueAfter:   chargeFrames[action.ActionDash] - windup,
		State:           action.ChargeAttackState,
	}, nil
}

func (c *char) gradientDetonation(p map[string]int) action.Info {
	limit := c.maxBeacons()
	if v, ok := p["beacons"]; ok && v > 0 {
		limit = v
	}
	c.prolong()
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Gradient Detonation",
		AttackTag:  attacks.AttackTagExtra,
		// shares its attenuation tag with the Steady State Core's hit
		ICDTag:     attacks.ICDTagElementalArt,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       gd[c.TalentLvlAttack()],
	}
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, gdRadius), gdFirstHitmark, gdFirstHitmark)

	// Steps are fixed at the press. In game a Beacon created during the hold keeps it going
	// while 2 or more are left; here it is left for the next Charged Attack.
	steps := min(limit, c.beaconCount())
	for i := range steps {
		last := i == steps-1
		c.QueueCharTask(func() { c.gdStep(last) }, gdBeaconAt(i, steps))
	}

	length := gdBeaconAt(steps-1, steps) + gdReleaseLag
	return action.Info{
		Frames:          func(action.Action) int { return length },
		AnimationLength: length,
		CanQueueAfter:   length,
		State:           action.ChargeAttackState,
	}
}

// gdStep consumes one Beacon. Every step but the last runs prolong().
func (c *char) gdStep(last bool) {
	if !last {
		c.prolong()
	}
	if !c.takeBeacon() {
		return
	}
	c.Core.Log.NewEvent("mitya gradient detonation consumes a beacon", glog.LogCharacterEvent, c.Index()).
		Write("left", c.beacons).
		Write("last", last)
	c.Core.QueueAttack(
		c.stellarHit("Gradient Detonation", gdSC[c.TalentLvlAttack()]),
		combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, gdRadius),
		0,
		0,
	)
	c.useShard()
}
