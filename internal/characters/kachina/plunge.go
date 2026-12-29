package kachina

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
	// plunges: estimate, borrowed from Hu Tao (another polearm user)
	lowPlungeHitmark  = 41 + 3
	highPlungeHitmark = 42 + 3
	collisionHitmark  = lowPlungeHitmark - 6
)

func init() {
	// estimate: Hu Tao's plunge frames
	lowPlungeFrames = frames.InitAbilSlice(75)
	lowPlungeFrames[action.ActionAttack] = 58
	lowPlungeFrames[action.ActionSkill] = 59
	lowPlungeFrames[action.ActionBurst] = 59
	lowPlungeFrames[action.ActionJump] = 74
	lowPlungeFrames[action.ActionSwap] = 61

	highPlungeFrames = frames.InitAbilSlice(76)
	highPlungeFrames[action.ActionAttack] = 59
	highPlungeFrames[action.ActionSkill] = 60
	highPlungeFrames[action.ActionBurst] = 60
	highPlungeFrames[action.ActionSwap] = 64
}

func (c *char) LowPlungeAttack(p map[string]int) (action.Info, error) {
	defer c.Core.Player.SetAirborne(player.Grounded)
	switch c.Core.Player.Airborne() {
	case player.AirborneXianyun, player.AirborneStellarSwirl:
		return c.plunge(p, "Low Plunge", lowPlunge[c.TalentLvlAttack()], 100, 3, lowPlungeHitmark, lowPlungeFrames), nil
	default:
		return action.Info{}, errors.New("low_plunge can only be used while airborne")
	}
}

func (c *char) HighPlungeAttack(p map[string]int) (action.Info, error) {
	defer c.Core.Player.SetAirborne(player.Grounded)
	switch c.Core.Player.Airborne() {
	case player.AirborneXianyun, player.AirborneStellarSwirl:
		return c.plunge(p, "High Plunge", highPlunge[c.TalentLvlAttack()], 150, 5, highPlungeHitmark, highPlungeFrames), nil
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
		StrikeType: attacks.StrikeTypeBlunt,
		Element:    attributes.Physical,
		Durability: 25,
		PoiseDMG:   poise,
		Mult:       mult,
	}
	ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 1}, radius)
	c.Core.QueueAttack(ai, ap, hitmark, hitmark)

	return action.Info{
		Frames:          frames.NewAbilFunc(f),
		AnimationLength: f[action.InvalidAction],
		CanQueueAfter:   earliestCancel(f),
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
		StrikeType: attacks.StrikeTypeSlash,
		Element:    attributes.Physical,
		Durability: 0,
		PoiseDMG:   25,
		Mult:       collision[c.TalentLvlAttack()],
	}
	ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 1}, 1)
	c.Core.QueueAttack(ai, ap, delay, delay)
}
