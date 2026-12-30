package vesna

import (
	"math"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

// C6 Windborne Sword: Transpose
var transposeRadianceCheck int

// C3 and C5 are talent levels (SkillCon / BurstCon). C4 is applied in a4Init.

const (
	c1Key       = "vesna-c1"
	c2Key       = "vesna-c2"
	c6Key       = "vesna-c6"
	c6WindowKey = "vesna-c6-transpose-window"
)

func init() {
	// Transpose borrows the Lv. 2 frames (estimate).
	transposeRadianceCheck = int(math.Round(radianceNorm * ws2Anim))
}

// C1: Lv. 3 Windborne Sword can be used four times per mode, the first one
// free, and +20% Stellar Swirl DMG while in the mode. C1 does not extend the
// mode.
func (c *char) c1Init() {
	if c.Base.Cons < 1 {
		return
	}
	c.AddReactBonusMod(character.ReactBonusMod{
		Base: modifier.NewBase(c1Key, -1),
		Amount: func(ai info.AttackInfo) float64 {
			switch ai.AttackTag {
			case attacks.AttackTagReactionStellarSwirl,
				attacks.AttackTagDirectStellarSwirl:
			default:
				return 0
			}
			if !c.inMode() {
				return 0
			}
			return c1StellarSwirlBonus
		},
	})
}

// C2 (requires A1): 6 Disciplinary Action stacks on entering Armed for Action,
// and +40% ATK at 6 stacks, which can outlast the mode.
func (c *char) c2Active() bool {
	return c.Base.Cons >= 2 && c.Base.Ascension >= 1
}

func (c *char) c2Init() {
	if !c.c2Active() {
		return
	}
	buff := make([]float64, attributes.EndStatType)
	buff[attributes.ATKP] = c2AtkBonus
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBase(c2Key, -1),
		AffectedStat: attributes.ATKP,
		Amount: func() []float64 {
			if c.a1.Count() != a1MaxStacks {
				return nil
			}
			return buff
		},
	})
}

func (c *char) c2OnModeEnter() {
	if !c.c2Active() {
		return
	}
	for range a1MaxStacks {
		c.a1Gain("c2")
	}
}

// C6: Vesna's Stellar Swirl DMG is elevated by 20%, both her direct hits and
// her share of reactions.
func (c *char) c6Init() {
	if c.Base.Cons < 6 {
		return
	}

	c.Core.Events.Subscribe(event.OnApplyAttack, func(args ...any) {
		atk := args[0].(*info.AttackEvent)
		if atk.Info.ActorIndex != c.Index() || atk.Info.AttackTag != attacks.AttackTagDirectStellarSwirl {
			return
		}
		atk.Info.Elevation += c6StellarSwirlElevate
	}, c6Key)

	c.Core.Events.Subscribe(event.OnSpecialReactionContrib, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.ActorIndex != c.Index() || atk.Info.AttackTag != attacks.AttackTagReactionStellarSwirl {
			return
		}
		atk.Info.Elevation += c6StellarSwirlElevate
	}, c6Key+"-reaction")
}

// C6 Windborne Sword: Transpose. For 5 s after a Lv. 3 Windborne Sword, the next
// attack or skill press is an Anemo hit (150% ATK) and a Spirit Blade (200%).
// Not confirmed in game. gcsim limitation: the attack press counts as a Normal
// Attack action (OnAttack, no OnSkill); use skill to get the skill events.
// Estimates: one per Lv. 3, window from the Lv. 3 press until leaving the field;
// Lv. 2 frames; own hits centred on Vesna; no Essence cost or A1 stack. Unknown
// whether the blade really gets the A1 bonus (the talent text says it does).
const (
	transposeHitmark      = ws2Slash
	transposeBladeHitmark = ws2Slash + lv2BladeDelay + bladeDelay
	transposeHitlag       = 0.04
	transposeHitlagFactor = 0.01
)

func (c *char) transposeReady() bool {
	return c.Base.Cons >= 6 && c.StatusIsActive(c6WindowKey)
}

func (c *char) c6OnLv3() {
	if c.Base.Cons < 6 {
		return
	}
	c.AddStatus(c6WindowKey, c6Window*60, true)
}

func (c *char) transpose() action.Info {
	c.DeleteStatus(c6WindowKey)
	c.Core.Log.NewEvent("vesna c6 windborne sword: transpose", glog.LogCharacterEvent, c.Index())

	radiant := false
	c.QueueCharTask(func() { radiant = c.radiant() }, transposeRadianceCheck)

	c.QueueCharTask(func() {
		ai := info.AttackInfo{
			ActorIndex:       c.Index(),
			Abil:             "Windborne Sword: Transpose",
			AttackTag:        attacks.AttackTagNone,
			ICDTag:           attacks.ICDTagVesnaTranspose,
			ICDGroup:         attacks.ICDGroupVesnaMagicSword,
			StrikeType:       attacks.StrikeTypeDefault,
			PoiseDMG:         40,
			Element:          attributes.Anemo,
			Durability:       25,
			Mult:             c6TransposeDMG,
			HitlagHaltFrames: transposeHitlag * 60,
			HitlagFactor:     transposeHitlagFactor,
		}
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 3), 0, 0, c.particleCB)
		c.summonPinions(1, pinionTravel)
	}, transposeHitmark)

	// on Vesna's clock (estimate, see above)
	c.QueueCharTask(func() {
		c.spiritBlade(bladeTranspose, radiant, c.bladePattern(bladeTranspose))
	}, transposeBladeHitmark)

	// read by NextQueueItemIsValid; cleared by the next Normal Attack
	c.transposed = true

	f := wsFrames[1]
	return action.Info{
		Frames:          frames.NewAbilFunc(f),
		AnimationLength: f[action.InvalidAction],
		CanQueueAfter:   earliestCancel(f),
		State:           action.SkillState,
	}
}
