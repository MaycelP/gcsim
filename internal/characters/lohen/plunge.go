package lohen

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
	// estimated: plunges from Rosaria.
	lowPlungeHitmark  = 42
	highPlungeHitmark = 43
	collisionHitmark  = lowPlungeHitmark - 6
)

func init() {
	// Plunges (Rosaria)
	lowPlungeFrames = frames.InitAbilSlice(78)
	lowPlungeFrames[action.ActionAttack] = 59
	lowPlungeFrames[action.ActionSkill] = 60
	lowPlungeFrames[action.ActionBurst] = 59
	lowPlungeFrames[action.ActionDash] = 77
	lowPlungeFrames[action.ActionWalk] = 74
	lowPlungeFrames[action.ActionSwap] = 66

	highPlungeFrames = frames.InitAbilSlice(80)
	highPlungeFrames[action.ActionAttack] = 60
	highPlungeFrames[action.ActionSkill] = 60
	highPlungeFrames[action.ActionBurst] = 60
	highPlungeFrames[action.ActionDash] = 77
	highPlungeFrames[action.ActionWalk] = 76
	highPlungeFrames[action.ActionSwap] = 67
}

// Plunges: no ICD; in Masterstroke Cryo off the Skill's rows. Frames are
// Rosaria's.

func (c *char) LowPlungeAttack(p map[string]int) (action.Info, error) {
	defer c.Core.Player.SetAirborne(player.Grounded)
	switch c.Core.Player.Airborne() {
	case player.AirborneXianyun:
		return c.plunge(p, false), nil
	default:
		return action.Info{}, errors.New("low_plunge can only be used while airborne")
	}
}

func (c *char) HighPlungeAttack(p map[string]int) (action.Info, error) {
	defer c.Core.Player.SetAirborne(player.Grounded)
	switch c.Core.Player.Airborne() {
	case player.AirborneXianyun:
		return c.plunge(p, true), nil
	default:
		return action.Info{}, errors.New("high_plunge can only be used while airborne")
	}
}

func (c *char) plunge(p map[string]int, high bool) action.Info {
	mode := c.inMode()
	if p["collision"] > 0 {
		c.plungeCollision(collisionHitmark, mode)
	}
	abil, poise, radius := "Low Plunge", 100.0, 3.0
	hitmark, f := lowPlungeHitmark, lowPlungeFrames
	if high {
		abil, poise, radius = "High Plunge", 150, 5
		hitmark, f = highPlungeHitmark, highPlungeFrames
	}
	c.QueueCharTask(func() {
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       abil,
			AttackTag:  attacks.AttackTagPlunge,
			ICDTag:     attacks.ICDTagNone,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeBlunt,
			Element:    attributes.Physical,
			Durability: 25,
			PoiseDMG:   poise,
		}
		var cbs []info.AttackCBFunc
		switch {
		case mode && high:
			ai.Element, ai.Mult = attributes.Cryo, modeHighPlunge[c.TalentLvlSkill()]
		case mode:
			ai.Element, ai.Mult = attributes.Cryo, modeLowPlunge[c.TalentLvlSkill()]
		case high:
			ai.Mult = highPlunge[c.TalentLvlAttack()]
		default:
			ai.Mult = lowPlunge[c.TalentLvlAttack()]
		}
		if mode {
			ai.IgnoreInfusion = true
			cbs = append(cbs, c.particleCB)
		}
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, radius), 0, 0, cbs...)
	}, hitmark)

	return action.Info{
		Frames:          frames.NewAbilFunc(f),
		AnimationLength: f[action.InvalidAction],
		CanQueueAfter:   f[action.ActionAttack], // earliest cancel
		State:           action.PlungeAttackState,
	}
}

func (c *char) plungeCollision(delay int, mode bool) {
	c.QueueCharTask(func() {
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "Plunge Collision",
			AttackTag:  attacks.AttackTagPlunge,
			ICDTag:     attacks.ICDTagNone,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeSlash,
			Element:    attributes.Physical,
			Durability: 0,
			PoiseDMG:   25,
			Mult:       collision[c.TalentLvlAttack()],
		}
		if mode {
			ai.Element = attributes.Cryo
			ai.IgnoreInfusion = true
			ai.Mult = modeCollision[c.TalentLvlSkill()]
		}
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 1), 0, 0)
	}, delay)
}
