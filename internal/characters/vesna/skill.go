package vesna

import (
	"fmt"
	"math"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

var (
	skillFrames []int
	wsFrames    [3][]int

	// Lv. 3 Windborne Sword (see lv3C)
	lv3BladeHitmarks []int
	lv3RadianceCheck int

	lv3BladeNorm = []float64{0.36, 0.47, 0.58, 0.69}
	lv3Cancel    = lv3CASPoint(lv3CASCancelNorm)
	lv3CapExit   = lv3CASPoint(lv3CASExitNorm)
)

const (
	// counted: tap E press -> hit and Armed for Action.
	tapAbilityStart = 25
	// counted: Lv. 1 press -> hit (point blank; a travelling bullet).
	ws1Hitmark = 9
	// counted: Lv. 2 press -> slash.
	ws2Slash = 7
	// estimate: Lv. 2 animation length (judged).
	ws2Anim = 30

	ws2SlashHitlag       = 0.03
	ws2SlashHitlagFactor = 0.01
)

// Windborne Sword Lv. 3: data gives the points within its state (blades 0.36 /
// 0.47 / 0.58 / 0.69, final hit at the end); the state length 68 is counted.
// The recovery state's length (15) is an estimate; skill and swap open at 0.03
// of it, and after the last allowed Lv. 3 the mode ends at 0.05.
const (
	lv3C             = 68
	lv3CAS           = 15
	radianceNorm     = 0.04
	lv3FinalHitmark  = lv3C
	lv3CASCancelNorm = 0.03
	lv3CASExitNorm   = 0.05
)

func init() {
	slashFrozen := hitlagFrames(ws2SlashHitlag, ws2SlashHitlagFactor, false)

	// Tap E. Counted: -> skill, burst, swap (upper bound). -> N1 is 22 but set
	// to 25, when Armed for Action starts. Dash, walk, length: estimate (Odette).
	skillFrames = frames.InitAbilSlice(48)
	skillFrames[action.ActionAttack] = tapAbilityStart
	skillFrames[action.ActionSkill] = 29
	skillFrames[action.ActionBurst] = tapAbilityStart
	skillFrames[action.ActionDash] = 40
	skillFrames[action.ActionWalk] = 41
	skillFrames[action.ActionSwap] = 43

	// Lv. 1. Counted: -> skill, N1, burst. Charged Attack, dash, jump, walk,
	// length: estimate.
	wsFrames[0] = frames.InitAbilSlice(33)
	wsFrames[0][action.ActionAttack] = 16
	wsFrames[0][action.ActionCharge] = 16
	wsFrames[0][action.ActionSkill] = 31
	wsFrames[0][action.ActionBurst] = 19
	wsFrames[0][action.ActionDash] = 16
	wsFrames[0][action.ActionJump] = 16
	wsFrames[0][action.ActionWalk] = 31

	// Lv. 2. Counted: -> skill, N1. Charged Attack, burst, dash, jump, walk,
	// swap: estimate.
	lv2N1 := realToChar(22, slashFrozen)
	wsFrames[1] = frames.InitAbilSlice(ws2Anim)
	wsFrames[1][action.ActionAttack] = lv2N1
	wsFrames[1][action.ActionCharge] = lv2N1
	wsFrames[1][action.ActionSkill] = 28
	wsFrames[1][action.ActionBurst] = lv2N1
	wsFrames[1][action.ActionDash] = lv2N1
	wsFrames[1][action.ActionJump] = lv2N1
	wsFrames[1][action.ActionWalk] = 28

	// Lv. 3. Counted: -> N1, Charged Attack, burst at the final hit. Dash, jump
	// and walk after the recovery state: estimate.
	wsFrames[2] = frames.InitAbilSlice(lv3C + lv3CAS)
	wsFrames[2][action.ActionAttack] = lv3FinalHitmark
	wsFrames[2][action.ActionCharge] = lv3FinalHitmark
	wsFrames[2][action.ActionBurst] = lv3FinalHitmark
	wsFrames[2][action.ActionSkill] = lv3Cancel
	wsFrames[2][action.ActionSwap] = lv3Cancel

	lv3BladeHitmarks = make([]int, len(lv3BladeNorm))
	for i, norm := range lv3BladeNorm {
		lv3BladeHitmarks[i] = int(math.Round(norm * lv3C))
	}
	lv3RadianceCheck = int(math.Round(radianceNorm * lv3C))
}

// lv3CASPoint converts a normalized recovery state time to frames from the
// press.
func lv3CASPoint(norm float64) int {
	return lv3C + int(math.Ceil(norm*lv3CAS))
}

// Skill: the tap skill The Art of Victory, or Windborne Sword in Armed for
// Action, or Transpose in the C6 window.
func (c *char) Skill(p map[string]int) (action.Info, error) {
	if c.transposeReady() {
		return c.transpose(), nil
	}
	if c.inMode() {
		return c.windborneSword(), nil
	}
	return c.skillTap(), nil
}

// skillTap: an AoE Anemo hit, then the cooldown and Armed for Action, so the hit
// does not get C2's ATK from this entry. A Stellar Swirl from it resolves 3
// frames later and gets C1's bonus, which the game's order suggests it should
// not.
func (c *char) skillTap() action.Info {
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "The Art of Victory",
		AttackTag:  attacks.AttackTagElementalArt,
		// the hit's tag is unique to it and it lands once per cooldown
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		PoiseDMG:   50,
		Element:    attributes.Anemo,
		Durability: 25,
		Mult:       skill[c.TalentLvlSkill()],
	}
	c.QueueCharTask(func() {
		c.Core.QueueAttack(
			ai,
			combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 5),
			0,
			0,
			c.particleCB,
		)
		c.SetCD(action.ActionSkill, skillCDFrames)
		c.enterMode()
	}, tapAbilityStart)

	return action.Info{
		Frames:          frames.NewAbilFunc(skillFrames),
		AnimationLength: skillFrames[action.InvalidAction],
		CanQueueAfter:   earliestCancel(skillFrames),
		State:           action.SkillState,
	}
}

// enterMode starts Armed for Action and its timer.
func (c *char) enterMode() {
	c.a1Clear("tap-skill")

	c.AddStatus(modeKey, modeDuration, true)

	c.lv3Max = lv3MaxC0
	if c.Base.Cons >= 1 {
		c.lv3Max = lv3MaxC1
	}
	c.lv3Uses = 0
	c.c1Free = c.Base.Cons >= 1
	c.c2OnModeEnter()
	c.wsLevel = 1
	c.addEssence("tap-skill", essenceSkill)

	src := c.Core.F
	c.modeSrc = src
	c.QueueCharTask(func() { c.exitMode(src, "timer") }, modeDuration)

	c.Core.Log.NewEvent("vesna enters armed for action", glog.LogCharacterEvent, c.Index()).
		Write("essence", c.essence).
		Write("lv3_max", c.lv3Max).
		Write("a1_stacks", c.a1.Count())
}

// windborneSword pays the Essence cost and levels up at the press (the game does
// so at the attack point).
func (c *char) windborneSword() action.Info {
	lvl := c.wsLevel

	if lvl == 3 && c.c1Free {
		// C1: the first Lv. 3 of each mode costs nothing
		c.c1Free = false
	} else {
		c.spendEssence(fmt.Sprintf("windborne-sword-lv%v", lvl), essenceCost)
	}
	c.wsLevel = min(lvl+1, 3)

	switch lvl {
	case 1:
		c.windborneLv1()
	case 2:
		c.windborneLv2()
	default:
		c.windborneLv3()
	}

	f := wsFrames[lvl-1]
	return action.Info{
		Frames:          frames.NewAbilFunc(f),
		AnimationLength: f[action.InvalidAction],
		CanQueueAfter:   earliestCancel(f),
		State:           action.SkillState,
	}
}

// windborneLv1: one single-target hit (a fast bullet).
func (c *char) windborneLv1() {
	c.QueueCharTask(func() {
		c.a1Gain("windborne-sword-lv1")
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "Windborne Sword Lv. 1",
			AttackTag:  attacks.AttackTagElementalArt,
			ICDTag:     attacks.ICDTagVesnaElementalArt,
			ICDGroup:   attacks.ICDGroupVesnaMagicSword,
			StrikeType: attacks.StrikeTypePierce,
			PoiseDMG:   50,
			Element:    attributes.Anemo,
			Durability: 25,
			Mult:       windborne[0][c.TalentLvlSkill()],
		}
		c.Core.QueueAttack(ai, combat.NewSingleTargetHit(c.Core.Combat.PrimaryTarget().Key()), 0, 0, c.particleCB)
	}, ws1Hitmark)
}

// windborneLv2: a slash, then a Spirit Blade that samples Radiance on creation
// and ignores Vesna's hitlag.
func (c *char) windborneLv2() {
	c.QueueCharTask(func() {
		c.a1Gain("windborne-sword-lv2")

		ai := info.AttackInfo{
			ActorIndex:       c.Index(),
			Abil:             "Windborne Sword Lv. 2",
			AttackTag:        attacks.AttackTagElementalArt,
			ICDTag:           attacks.ICDTagVesnaElementalArt,
			ICDGroup:         attacks.ICDGroupVesnaMagicSword,
			StrikeType:       attacks.StrikeTypeDefault,
			Element:          attributes.Anemo,
			Durability:       25,
			Mult:             windborne[1][c.TalentLvlSkill()],
			HitlagHaltFrames: ws2SlashHitlag * 60,
			HitlagFactor:     ws2SlashHitlagFactor,
		}
		c.Core.QueueAttack(
			ai,
			combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 2.3}, 5),
			0,
			0,
			c.particleCB,
		)

		radiant := c.radiant()
		c.Core.Tasks.Add(func() { c.spiritBlade(bladeLv2, radiant, c.bladePattern(bladeLv2)) }, lv2BladeDelay+bladeDelay)
	}, ws2Slash)
}

// windborneLv3: four Spirit Blades and a final hit, on Vesna's clock. After the
// last allowed use the mode ends at lv3CapExit, or at the press if the previous
// Lv. 3's checker is still live (the blades then land outside the mode).
func (c *char) windborneLv3() {
	chained := c.StatusIsActive(lv3CheckerKey)

	c.lv3Uses++
	c.a1Gain("windborne-sword-lv3")
	c.AddStatus(lv3CheckerKey, min(lv3CapExit, lv3ExitCap), true)
	c.c6OnLv3()

	radiant := false
	c.QueueCharTask(func() { radiant = c.radiant() }, lv3RadianceCheck)
	for _, hm := range lv3BladeHitmarks {
		c.QueueCharTask(func() { c.spiritBlade(bladeLv3, radiant, c.bladePattern(bladeLv3)) }, hm+bladeDelay)
	}
	c.QueueCharTask(func() { c.spiritBlade(bladeLv3Final, radiant, c.bladePattern(bladeLv3Final)) }, lv3FinalHitmark)

	if c.lv3Uses >= c.lv3Max {
		src := c.modeSrc
		if chained {
			c.exitMode(src, "lv3-cap-chained")
			return
		}
		c.QueueCharTask(func() { c.exitMode(src, "lv3-cap") }, min(lv3CapExit, lv3ExitCap))
	}
}

// particleCB: 1 Anemo particle per skill, burst or C6 Transpose hit, 2.5 s
// ICD.
func (c *char) particleCB(a info.AttackCB) {
	if a.Target.Type() != info.TargettableEnemy {
		return
	}
	if c.StatusIsActive(particleICDKey) {
		return
	}
	c.AddStatus(particleICDKey, particleICD, true)
	c.Core.QueueParticle(c.Base.Key.String(), particleCount, attributes.Anemo, c.ParticleDelay)
}
