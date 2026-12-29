package nefer

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

var burstFrames []int

const (
	// Elemental Burst.

	// Veil consumed and gadget spawns (estimate)
	burstStart = 98
	// gadget hits (estimates); taken not to follow Nefer's hitlag
	burstHit1 = 6
	burstHit2 = 51
	// burst -> Charged Attack when a Phantasm is ready
	burstToPhantasm = 124

	burst1Abil   = "Burst (Hit 1)"
	burst2Abil   = "Burst (Hit 2)"
	burstRadius  = 6.5
	burstAhead   = 5.0 // the burst gadget spawns 5 m ahead of her
	burstVeilDur = 10 * 60
	burstPoise1  = 50
	burstPoise2  = 100
)

func init() {
	// Elemental Burst
	burstFrames = frames.InitAbilSlice(131) // Q -> CA
	burstFrames[action.ActionAttack] = 119
	burstFrames[action.ActionSkill] = 119
	burstFrames[action.ActionDash] = 120
	burstFrames[action.ActionJump] = 120
	burstFrames[action.ActionSwap] = 118
	burstFrames[action.ActionWalk] = 119
}

// Veil of Falsehood is consumed at the burst's ability start and boosts its two hits. The
// burst gadget is taken not to follow her hitlag (inferred, not confirmed in game).
func (c *char) Burst(p map[string]int) (action.Info, error) {
	c.SetCD(action.ActionBurst, burstCD)
	c.ConsumeEnergy(0)

	src := c.Core.F
	c.burstSrc = src
	c.QueueCharTask(func() { c.burstStart(src) }, burstStart)

	return action.Info{
		Frames: func(next action.Action) int {
			if next == action.ActionCharge && c.phantasmReady() {
				return burstToPhantasm
			}
			return burstFrames[next]
		},
		AnimationLength: burstFrames[action.InvalidAction],
		CanQueueAfter:   burstFrames[action.ActionSwap], // earliest cancel
		State:           action.BurstState,
	}, nil
}

func (c *char) burstStart(src int) {
	if c.burstSrc != src {
		return
	}
	c.burstVeil = c.consumeVeil()
	bonus := burstVeil[c.TalentLvlBurst()] * float64(c.burstVeil)
	c.Core.Log.NewEvent("nefer burst consumed veil", glog.LogCharacterEvent, c.Index()).
		Write("stacks", c.burstVeil).
		Write("bonus", bonus)

	// taken to be Burst DMG Bonus
	m := make([]float64, attributes.EndStatType)
	m[attributes.DmgP] = bonus
	c.AddAttackMod(character.AttackMod{
		Base: modifier.NewBase(burstVeilKey, burstVeilDur),
		Amount: func(atk *info.AttackEvent, _ info.Target) []float64 {
			if atk.Info.AttackTag != attacks.AttackTagElementalBurst {
				return nil
			}
			return m
		},
	})

	player := c.Core.Combat.Player()
	pos := info.CalcOffsetPoint(player.Pos(), info.Point{Y: burstAhead}, player.Direction())
	c.Core.Tasks.Add(func() { c.burstHit(src, burst1Abil, burst1Atk, burst1EM, burstPoise1, pos) }, burstHit1)
	c.Core.Tasks.Add(func() { c.burstHit(src, burst2Abil, burst2Atk, burst2EM, burstPoise2, pos) }, burstHit2)
}

func (c *char) burstHit(src int, abil string, atk, em []float64, poise float64, pos info.Point) {
	if c.burstSrc != src {
		return
	}
	lvl := c.TalentLvlBurst()
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       abil,
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		PoiseDMG:   poise,
		Element:    attributes.Dendro,
		Durability: 25,
		Mult:       atk[lvl],
		FlatDmg:    c.Stat(attributes.EM) * em[lvl],
	}
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(pos, nil, burstRadius), 0, 0)
}
