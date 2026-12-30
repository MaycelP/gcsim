package danica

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

// Plunging Attacks. Frames, poise and hitboxes are Dehya's (borrowed). Physical: the Storm
// Anchor converts only Normal Attacks, and no Plunging Attack is allowed while it is out.

var (
	lowPlungeFrames  []int
	highPlungeFrames []int

	errPlungeAnchor = errors.New("danica: no Plunging Attack while the Storm Anchor is out")
)

const (
	lowPlungePoiseDMG  = 150.0
	lowPlungeRadius    = 3.0
	highPlungePoiseDMG = 200.0
	highPlungeRadius   = 5.0

	// Plunges: Dehya's
	lowPlungeHitmark  = 38
	highPlungeHitmark = 41
	collisionHitmark  = lowPlungeHitmark - 6
)

func init() {
	// low_plunge -> x
	lowPlungeFrames = frames.InitAbilSlice(80)
	lowPlungeFrames[action.ActionAttack] = 51
	lowPlungeFrames[action.ActionSkill] = 51
	lowPlungeFrames[action.ActionBurst] = 50
	lowPlungeFrames[action.ActionDash] = lowPlungeHitmark
	lowPlungeFrames[action.ActionWalk] = 79
	lowPlungeFrames[action.ActionSwap] = 62

	// high_plunge -> x
	highPlungeFrames = frames.InitAbilSlice(83)
	highPlungeFrames[action.ActionAttack] = 54
	highPlungeFrames[action.ActionSkill] = 55
	highPlungeFrames[action.ActionBurst] = 53
	highPlungeFrames[action.ActionDash] = highPlungeHitmark
	highPlungeFrames[action.ActionWalk] = 82
	highPlungeFrames[action.ActionSwap] = 64
}

func (c *char) airborne() bool {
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
	if !c.airborne() {
		return action.Info{}, errors.New("low_plunge can only be used while airborne")
	}
	if c.anchorLive() {
		return action.Info{}, errPlungeAnchor
	}
	return c.plunge(p, "Low Plunge", attackPlungeLow, lowPlungePoiseDMG, lowPlungeRadius,
		lowPlungeHitmark, lowPlungeFrames), nil
}

// High Plunge attack damage queue generator
// Use the "collision" optional argument if you want to do a falling hit on the way down
// Default = 0
func (c *char) HighPlungeAttack(p map[string]int) (action.Info, error) {
	defer c.Core.Player.SetAirborne(player.Grounded)
	if !c.airborne() {
		return action.Info{}, errors.New("high_plunge can only be used while airborne")
	}
	if c.anchorLive() {
		return action.Info{}, errPlungeAnchor
	}
	return c.plunge(p, "High Plunge", attackPlungeHigh, highPlungePoiseDMG, highPlungeRadius,
		highPlungeHitmark, highPlungeFrames), nil
}

func (c *char) plunge(p map[string]int, abil string, row []float64, poise, radius float64, hitmark int, f []int) action.Info {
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
		Mult:       row[c.TalentLvlAttack()],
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
		Mult:       attackPlunge[c.TalentLvlAttack()],
	}
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 1}, 1), delay, delay)
}
