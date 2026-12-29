package lohen

import (
	"fmt"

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

	// Etched Into Bone and Soul: the knife throw state, then the hit state.
	etchedFrames []int
	raidStart    int   // Etched press -> the hit state
	etchedHits   []int // Etched press -> each hit

	// the Etched hits at these fractions of the hit state.
	etchedHitPct = []float64{0.086, 0.2095, 0.4074, 0.5316}

	// Etched hits: circles on the target.
	etchedRadius = []float64{2, 2, 2, 2.5}
	etchedHitlag = []float64{0, 0.01, 0, 0.02}
)

const (
	etchedAbil = "Etched Into Bone and Soul"

	// estimate: dash, jump, swap and -> Skill are Flins', the rest our own
	skillLen    = 30
	skillToNext = 22
	skillToDash = 17
	skillToJump = 18
	skillToSwap = 17

	// estimate: knife throw state (the knife leaves at knifePct of it) and flight
	etchedThrowLen = 14
	knifePct       = 0.21
	knifeTravel    = 4
	// estimate: the hit state; probably too short
	etchedLen = 60
	// estimated: the next action opens just after the 4th hit.
	etchedNextPct = 0.6
)

func init() {
	// Skill (Unforeseen Strike)
	skillFrames = frames.InitAbilSlice(skillLen)
	skillFrames[action.ActionAttack] = skillToNext
	skillFrames[action.ActionCharge] = skillToNext
	skillFrames[action.ActionSkill] = skillToNext
	skillFrames[action.ActionBurst] = skillToNext
	skillFrames[action.ActionDash] = skillToDash
	skillFrames[action.ActionJump] = skillToJump
	skillFrames[action.ActionSwap] = skillToSwap

	// Etched Into Bone and Soul
	raidStart = fracCeil(etchedThrowLen, knifePct) + knifeTravel
	etchedHits = make([]int, len(etchedHitPct))
	for i, p := range etchedHitPct {
		etchedHits[i] = raidStart + fracCeil(etchedLen, p)
	}
	etchedNext := raidStart + fracCeil(etchedLen, etchedNextPct)
	etchedFrames = frames.InitAbilSlice(raidStart + etchedLen) // -> walk
	etchedFrames[action.ActionAttack] = etchedNext
	etchedFrames[action.ActionCharge] = etchedNext
	etchedFrames[action.ActionSkill] = etchedNext
	etchedFrames[action.ActionBurst] = etchedNext
	etchedFrames[action.ActionDash] = etchedNext
	etchedFrames[action.ActionJump] = etchedNext
	etchedFrames[action.ActionSwap] = etchedNext
}

// Skill: outside Masterstroke, Unforeseen Strike (no damage) enters
// Masterstroke; inside it, Etched Into Bone and Soul.
func (c *char) Skill(p map[string]int) (action.Info, error) {
	if c.inMode() {
		return c.etched(), nil
	}

	// Masterstroke and the CD start at the press
	c.SetCD(action.ActionSkill, skillCD*60)
	c.enterMode()

	return action.Info{
		Frames:          frames.NewAbilFunc(skillFrames),
		AnimationLength: skillFrames[action.InvalidAction],
		CanQueueAfter:   skillFrames[action.ActionDash], // earliest cancel
		State:           action.SkillState,
	}, nil
}

// etched spends Joy and Will to Win at the start, before any hit, as the ability
// data does (the description says "after hitting").
func (c *char) etched() action.Info {
	src := c.modeSrc
	w := c.will
	factor := willFactor(w, willRatio)
	c6 := c.c6Crit()
	c.etchedUsed++
	c.joy = 0
	if c.c6FreeWill() {
		c.Core.Log.NewEvent("lohen c6 keeps will to win", glog.LogCharacterEvent, c.Index()).
			Write("will", w)
	} else {
		c.will = 0
	}
	c.Core.Log.NewEvent("lohen etched", glog.LogCharacterEvent, c.Index()).
		Write("use", c.etchedUsed).
		Write("will", w).
		Write("factor", factor)

	// the hit state starts: a pending C6 mark extends Masterstroke
	c.QueueCharTask(func() {
		if c.modeSrc != src {
			return
		}
		c.c6OnRaidStart()
	}, raidStart)

	for i, hitmark := range etchedHits {
		c.QueueCharTask(func() { c.etchedHit(i, factor, w, src, c6) }, hitmark)
	}

	return action.Info{
		Frames:          frames.NewAbilFunc(etchedFrames),
		AnimationLength: etchedFrames[action.InvalidAction],
		CanQueueAfter:   etchedFrames[action.ActionAttack], // earliest cancel
		State:           action.SkillState,
	}
}

func (c *char) etchedHit(i int, factor, consumed float64, src int, c6 bool) {
	ai := info.AttackInfo{
		ActorIndex:         c.Index(),
		Abil:               fmt.Sprintf("%v %v", etchedAbil, i),
		AttackTag:          attacks.AttackTagElementalArt,
		ICDTag:             attacks.ICDTagLohenEtched,
		ICDGroup:           attacks.ICDGroupDefault,
		StrikeType:         attacks.StrikeTypeSpear,
		Element:            attributes.Cryo,
		Durability:         25,
		PoiseDMG:           35,
		Mult:               etched[c.TalentLvlSkill()] * factor,
		HitlagFactor:       0.01,
		HitlagHaltFrames:   etchedHitlag[i] * 60,
		CanBeDefenseHalted: etchedHitlag[i] > 0,
	}
	snap := c.Snapshot(&ai)
	addC6CritDmg(&snap, c6)
	ap := combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, etchedRadius[i])
	c.Core.QueueAttackWithSnap(ai, snap, ap, 0, c.particleCB)

	if i != len(etchedHits)-1 {
		return
	}
	// the 4th hit: Hexerei Secret Rite, C6 refill, C2
	if c.modeSrc != src {
		return
	}
	c.hexOnConsume(consumed)
	c.c6Refill()
	c.c2Arm()
}
