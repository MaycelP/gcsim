package vesna

import (
	"errors"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player"
)

var (
	lowPlungeFrames  []int
	highPlungeFrames []int
)

const (
	// estimate: Keqing's plunges.
	lowPlungeHitmark  = 46
	highPlungeHitmark = 48
	collisionHitmark  = lowPlungeHitmark - 6
)

func init() {
	// Plunges: estimate (Keqing).
	lowPlungeFrames = frames.InitAbilSlice(73)
	lowPlungeFrames[action.ActionAttack] = 57
	lowPlungeFrames[action.ActionSkill] = 57
	lowPlungeFrames[action.ActionBurst] = 58
	lowPlungeFrames[action.ActionDash] = lowPlungeHitmark
	lowPlungeFrames[action.ActionSwap] = 60

	highPlungeFrames = frames.InitAbilSlice(75)
	highPlungeFrames[action.ActionAttack] = 59
	highPlungeFrames[action.ActionSkill] = 59
	highPlungeFrames[action.ActionBurst] = 59
	highPlungeFrames[action.ActionDash] = highPlungeHitmark
	highPlungeFrames[action.ActionWalk] = 73
	highPlungeFrames[action.ActionSwap] = 61
}

// Plunges are Anemo in Armed for Action, checked at each damage instance. The
// impact summons two Wind Pinions.

var errNotAirborne = errors.New("vesna: plunge can only be used while airborne")

func (c *char) plungeAllowed() bool {
	switch c.Core.Player.Airborne() {
	case player.AirborneXianyun, player.AirborneStellarSwirl:
		return true
	default:
		return false
	}
}

// LowPlungeAttack. Use the "collision" param to add the falling hit on the way
// down (default 0).
func (c *char) LowPlungeAttack(p map[string]int) (action.Info, error) {
	defer c.Core.Player.SetAirborne(player.Grounded)
	if !c.plungeAllowed() {
		return action.Info{}, errNotAirborne
	}
	return c.plunge(p, "Low Plunge", lowPlunge, 100, 3, lowPlungeHitmark, lowPlungeFrames), nil
}

// HighPlungeAttack. Use the "collision" param to add the falling hit on the
// way down (default 0).
func (c *char) HighPlungeAttack(p map[string]int) (action.Info, error) {
	defer c.Core.Player.SetAirborne(player.Grounded)
	if !c.plungeAllowed() {
		return action.Info{}, errNotAirborne
	}
	return c.plunge(p, "High Plunge", highPlunge, 150, 5, highPlungeHitmark, highPlungeFrames), nil
}

func (c *char) plunge(p map[string]int, abil string, mult []float64, poise, radius float64, hitmark int, f []int) action.Info {
	if p["collision"] > 0 {
		c.plungeCollision(collisionHitmark)
	}

	c.QueueCharTask(func() {
		inMode := c.inMode()
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       abil,
			AttackTag:  attacks.AttackTagPlunge,
			ICDTag:     attacks.ICDTagNone,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeBlunt,
			PoiseDMG:   poise,
			Element:    attributes.Physical,
			Durability: 25,
			Mult:       mult[c.TalentLvlAttack()],
		}
		if inMode {
			ai.Element = attributes.Anemo
			ai.IgnoreInfusion = true
		}
		c.Core.QueueAttack(
			ai,
			combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 1}, radius),
			0,
			0,
		)
		c.summonPinions(pinionsPlunge, pinionTravel)
	}, hitmark)

	return action.Info{
		Frames:          frames.NewAbilFunc(f),
		AnimationLength: f[action.InvalidAction],
		CanQueueAfter:   earliestCancel(f),
		State:           action.PlungeAttackState,
	}
}

// plungeCollision is the falling hit on the way down. It applies no element.
func (c *char) plungeCollision(delay int) {
	c.QueueCharTask(func() {
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "Plunge Collision",
			AttackTag:  attacks.AttackTagPlunge,
			ICDTag:     attacks.ICDTagNone,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeSlash,
			PoiseDMG:   25,
			Element:    attributes.Physical,
			Durability: 0,
			Mult:       collision[c.TalentLvlAttack()],
		}
		if c.inMode() {
			ai.Element = attributes.Anemo
			ai.IgnoreInfusion = true
		}
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 1}, 1), 0, 0)
	}, delay)
}
