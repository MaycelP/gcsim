package anastasya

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
	// Plunges: Dehya's, from Xianyun's lift
	lowPlungeHitmark  = 38
	highPlungeHitmark = 41
	collisionHitmark  = 32
)

func init() {
	// plunges (Dehya's)
	lowPlungeFrames = frames.InitAbilSlice(80)
	lowPlungeFrames[action.ActionDash] = lowPlungeHitmark
	highPlungeFrames = frames.InitAbilSlice(83)
	highPlungeFrames[action.ActionDash] = highPlungeHitmark
}

// Plunging Attacks are only possible after Xianyun's lift or a Stellar Vortex jump.

func (c *char) airborne() bool {
	switch c.Core.Player.Airborne() {
	case player.AirborneXianyun, player.AirborneStellarSwirl:
		return true
	default:
		return false
	}
}

func (c *char) LowPlungeAttack(p map[string]int) (action.Info, error) {
	defer c.Core.Player.SetAirborne(player.Grounded)
	if !c.airborne() {
		return action.Info{}, errors.New("low_plunge can only be used while airborne")
	}
	return c.plunge(p, "Low Plunge", lowPlunge, 3, lowPlungeHitmark, lowPlungeFrames), nil
}

func (c *char) HighPlungeAttack(p map[string]int) (action.Info, error) {
	defer c.Core.Player.SetAirborne(player.Grounded)
	if !c.airborne() {
		return action.Info{}, errors.New("high_plunge can only be used while airborne")
	}
	return c.plunge(p, "High Plunge", highPlunge, 5, highPlungeHitmark, highPlungeFrames), nil
}

func (c *char) plunge(p map[string]int, abil string, mult []float64, radius float64, hitmark int, f []int) action.Info {
	lvl := c.TalentLvlAttack()
	if p["collision"] > 0 {
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "Plunge Collision",
			AttackTag:  attacks.AttackTagPlunge,
			ICDTag:     attacks.ICDTagNone,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Physical,
			Durability: 0,
			Mult:       plunge[lvl],
		}
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 1}, 1), collisionHitmark, collisionHitmark)
	}

	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       abil,
		AttackTag:  attacks.AttackTagPlunge,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypePierce,
		Element:    attributes.Physical,
		Durability: 25,
		Mult:       mult[lvl],
	}
	if c.honorLive() {
		// TODO: a Cryo plunge during Honor is inferred
		ai.Element = attributes.Cryo
	}
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 1}, radius), hitmark, hitmark)

	return action.Info{
		Frames:          frames.NewAbilFunc(f),
		AnimationLength: f[action.InvalidAction],
		CanQueueAfter:   hitmark,
		State:           action.PlungeAttackState,
	}
}
