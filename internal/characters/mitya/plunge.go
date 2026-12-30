package mitya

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

// TODO: plunge frames and hitboxes are Yae Miko's; count Mitya's.
var (
	highPlungeFrames []int
	lowPlungeFrames  []int
)

const (
	lowPlungeHitmark  = 46
	highPlungeHitmark = 49
	collisionHitmark  = lowPlungeHitmark - 6

	lowPlungeRadius  = 3.0
	highPlungeRadius = 3.5
)

func init() {
	// low_plunge -> x
	lowPlungeFrames = frames.InitAbilSlice(66)
	lowPlungeFrames[action.ActionAttack] = 58
	lowPlungeFrames[action.ActionCharge] = 57 - 9
	lowPlungeFrames[action.ActionSkill] = 58
	lowPlungeFrames[action.ActionBurst] = 58
	lowPlungeFrames[action.ActionDash] = lowPlungeHitmark
	lowPlungeFrames[action.ActionSwap] = 50

	// high_plunge -> x
	highPlungeFrames = frames.InitAbilSlice(68)
	highPlungeFrames[action.ActionAttack] = 60
	highPlungeFrames[action.ActionCharge] = 59 - 8
	highPlungeFrames[action.ActionSkill] = 60
	highPlungeFrames[action.ActionBurst] = 60
	highPlungeFrames[action.ActionDash] = highPlungeHitmark
	highPlungeFrames[action.ActionSwap] = 52
}

// Low Plunge attack damage queue generator
// Use the "collision" optional argument if you want to do a falling hit on the way down
// Default = 0
func (c *char) LowPlungeAttack(p map[string]int) (action.Info, error) {
	defer c.Core.Player.SetAirborne(player.Grounded)
	switch c.Core.Player.Airborne() {
	case player.AirborneXianyun:
		return c.plunge(p, "Low Plunge", lowPlunge, lowPlungeRadius, lowPlungeHitmark, lowPlungeFrames), nil
	default:
		return action.Info{}, errors.New("low_plunge can only be used while airborne")
	}
}

// High Plunge attack damage queue generator
// Use the "collision" optional argument if you want to do a falling hit on the way down
// Default = 0
func (c *char) HighPlungeAttack(p map[string]int) (action.Info, error) {
	defer c.Core.Player.SetAirborne(player.Grounded)
	switch c.Core.Player.Airborne() {
	case player.AirborneXianyun:
		return c.plunge(p, "High Plunge", highPlunge, highPlungeRadius, highPlungeHitmark, highPlungeFrames), nil
	default:
		return action.Info{}, errors.New("high_plunge can only be used while airborne")
	}
}

func (c *char) plunge(p map[string]int, abil string, mult []float64, radius float64, hitmark int, f []int) action.Info {
	if p["collision"] > 0 {
		c.plungeCollision(collisionHitmark)
	}

	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       abil,
		AttackTag:  attacks.AttackTagPlunge,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       mult[c.TalentLvlAttack()],
	}
	c.Core.QueueAttack(
		ai,
		combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, radius),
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
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 0,
		Mult:       collision[c.TalentLvlAttack()],
	}
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 1.5), delay, delay)
}
