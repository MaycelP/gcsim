package valeriy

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

// TODO: count frames; plunge frames and hitboxes are Kaeya's.
var (
	highPlungeFrames []int
	lowPlungeFrames  []int
)

const (
	lowPlungeHitmark  = 45
	highPlungeHitmark = 47
	collisionHitmark  = lowPlungeHitmark - 6
)

const (
	lowPlungePoiseDMG = 100.0
	lowPlungeRadius   = 3.0
)

const (
	highPlungePoiseDMG = 150.0
	highPlungeRadius   = 5.0
)

var errNotAirborne = errors.New("valeriy: plunge can only be used while airborne")

func init() {
	// low_plunge -> x
	lowPlungeFrames = frames.InitAbilSlice(74) // Jump
	lowPlungeFrames[action.ActionAttack] = 55
	lowPlungeFrames[action.ActionSkill] = 55
	lowPlungeFrames[action.ActionBurst] = 55
	lowPlungeFrames[action.ActionDash] = lowPlungeHitmark
	lowPlungeFrames[action.ActionWalk] = 73
	lowPlungeFrames[action.ActionSwap] = 64

	// high_plunge -> x
	highPlungeFrames = frames.InitAbilSlice(77) // Jump
	highPlungeFrames[action.ActionAttack] = 56
	highPlungeFrames[action.ActionSkill] = 57
	highPlungeFrames[action.ActionBurst] = 56
	highPlungeFrames[action.ActionDash] = highPlungeHitmark
	highPlungeFrames[action.ActionWalk] = 75
	highPlungeFrames[action.ActionSwap] = 67
}

// plungeAllowed: a plunge needs a jump buffed by Xianyun's Burst or a Stellar
// Swirl (AirborneStellarSwirl).
func (c *char) plungeAllowed() bool {
	switch c.Core.Player.Airborne() {
	case player.AirborneXianyun, player.AirborneStellarSwirl:
		return true
	default:
		return false
	}
}

// Low Plunge attack damage queue generator
// Use the "collision" optional argument if you want to do a falling hit on the way down
// Default = 0
func (c *char) LowPlungeAttack(p map[string]int) (action.Info, error) {
	defer c.Core.Player.SetAirborne(player.Grounded)
	if !c.plungeAllowed() {
		return action.Info{}, errNotAirborne
	}
	return c.plunge(p, "Low Plunge", lowPlunge, lowPlungePoiseDMG, lowPlungeRadius, lowPlungeHitmark, lowPlungeFrames), nil
}

// High Plunge attack damage queue generator
// Use the "collision" optional argument if you want to do a falling hit on the way down
// Default = 0
func (c *char) HighPlungeAttack(p map[string]int) (action.Info, error) {
	defer c.Core.Player.SetAirborne(player.Grounded)
	if !c.plungeAllowed() {
		return action.Info{}, errNotAirborne
	}
	return c.plunge(p, "High Plunge", highPlunge, highPlungePoiseDMG, highPlungeRadius, highPlungeHitmark, highPlungeFrames), nil
}

func (c *char) plunge(p map[string]int, abil string, mult []float64, poise, radius float64, hitmark int, f []int) action.Info {
	if p["collision"] > 0 {
		c.plungeCollision(collisionHitmark)
	}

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
	c.Core.QueueAttack(
		ai,
		combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 1}, radius),
		hitmark,
		hitmark,
	)

	return action.Info{
		Frames:          frames.NewAbilFunc(f),
		AnimationLength: f[action.InvalidAction],
		CanQueueAfter:   f[action.ActionDash],
		State:           action.PlungeAttackState,
	}
}

// Plunge normal falling attack damage queue generator
// Standard - Always part of high/low plunge attacks
func (c *char) plungeCollision(delay int) {
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Plunge Collision",
		AttackTag:  attacks.AttackTagPlunge,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeSlash,
		Element:    attributes.Physical,
		Durability: 0,
		Mult:       collision[c.TalentLvlAttack()],
	}
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 1}, 1), delay, delay)
}
