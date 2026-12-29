package nefer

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

// Plunging Attack: Lisa's frames
const (
	lowPlungeHitmark  = 45
	highPlungeHitmark = 47
	collisionHitmark  = lowPlungeHitmark - 6
)

func init() {
	// Plunging Attack (Lisa)
	lowPlungeFrames = frames.InitAbilSlice(67)
	lowPlungeFrames[action.ActionAttack] = 58
	lowPlungeFrames[action.ActionCharge] = 56 - 8
	lowPlungeFrames[action.ActionSkill] = 58
	lowPlungeFrames[action.ActionBurst] = 57
	lowPlungeFrames[action.ActionDash] = lowPlungeHitmark
	lowPlungeFrames[action.ActionWalk] = 66
	lowPlungeFrames[action.ActionSwap] = 50

	highPlungeFrames = frames.InitAbilSlice(68)
	highPlungeFrames[action.ActionAttack] = 60
	highPlungeFrames[action.ActionCharge] = 59 - 8
	highPlungeFrames[action.ActionSkill] = 58
	highPlungeFrames[action.ActionBurst] = 59
	highPlungeFrames[action.ActionDash] = highPlungeHitmark
	highPlungeFrames[action.ActionWalk] = 67
	highPlungeFrames[action.ActionSwap] = 52
}

// Plunging Attack, only while airborne (Xianyun, Stellar Swirl). The
// template's jump in a Stellar Swirl vortex sets AirborneStellarSwirl and
// allows only a plunge next, so that state is accepted here as well.

func (c *char) LowPlungeAttack(p map[string]int) (action.Info, error) {
	defer c.Core.Player.SetAirborne(player.Grounded)
	switch c.Core.Player.Airborne() {
	case player.AirborneXianyun, player.AirborneStellarSwirl:
		return c.plunge(p, "Low Plunge", lowPlunge[c.TalentLvlAttack()], 50, 3, lowPlungeHitmark, lowPlungeFrames), nil
	default:
		return action.Info{}, errors.New("low_plunge can only be used while airborne")
	}
}

func (c *char) HighPlungeAttack(p map[string]int) (action.Info, error) {
	defer c.Core.Player.SetAirborne(player.Grounded)
	switch c.Core.Player.Airborne() {
	case player.AirborneXianyun, player.AirborneStellarSwirl:
		return c.plunge(p, "High Plunge", highPlunge[c.TalentLvlAttack()], 100, 3.5, highPlungeHitmark, highPlungeFrames), nil
	default:
		return action.Info{}, errors.New("high_plunge can only be used while airborne")
	}
}

func (c *char) plunge(p map[string]int, abil string, mult, poise, radius float64, hitmark int, f []int) action.Info {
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
		PoiseDMG:   poise,
		Element:    attributes.Dendro,
		Durability: 25,
		Mult:       mult,
	}
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, radius), hitmark, hitmark)

	return action.Info{
		Frames:          frames.NewAbilFunc(f),
		AnimationLength: f[action.InvalidAction],
		CanQueueAfter:   f[action.ActionDash],
		State:           action.PlungeAttackState,
	}
}

func (c *char) plungeCollision(delay int) {
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Plunge Collision",
		AttackTag:  attacks.AttackTagPlunge,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		PoiseDMG:   5,
		Element:    attributes.Dendro,
		Durability: 0,
		Mult:       collision[c.TalentLvlAttack()],
	}
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 1.5), delay, delay)
}
