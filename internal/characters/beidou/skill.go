package beidou

import (
	"fmt"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
)

var (
	skillFrames       []int
	skillHitlagStages = []float64{.09, .09, .15}
	skillRadius       = []float64{6, 7, 8}
)

const (
	skillHitmark = 23
	skillCDStart = 4
	// Estimate: the longest Hold is 3s. With Polaris it decides the stacks of a full hold.
	// TODO: verify the maximum hold duration in game
	skillMaxHold   = 180
	particleICDKey = "beidou-particle-icd"
)

func init() {
	skillFrames = frames.InitAbilSlice(45)
	skillFrames[action.ActionAttack] = 44
	skillFrames[action.ActionDash] = 24
	skillFrames[action.ActionJump] = 24
	skillFrames[action.ActionSwap] = 44
}

func (c *char) Skill(p map[string]int) (action.Info, error) {
	// 0 for base dmg, 1 for 1x bonus, 2 for max bonus
	counter := p["counter"]

	// Holding delays the swing by the time held, clamped to 0..180.
	// TODO: count frames for Hold; release -> hit/cancels/cd start are assumed to be Tap's
	hold := min(max(p["hold"], 0), skillMaxHold)
	hitmark := hold + skillHitmark

	// Polaris stacks count like hits taken. The DMG Bonus (with AoE, particles, hitlag, poise and A4)
	// caps at 2; the CD/Energy boost counts every stack (estimate, see makeRevelationCB).
	hitsTaken := min(counter, 2)
	stacks := hitsTaken + c.revelationStacks(hold)
	counter = min(stacks, 2)

	if counter >= 2 {
		if hold > 0 {
			// assumed to start at the release, not at the hit, like Tap
			c.Core.Tasks.Add(c.a4, hold)
		} else {
			c.a4()
		}
	}

	ai := info.AttackInfo{
		ActorIndex:         c.Index(),
		Abil:               "Tidecaller",
		AttackTag:          attacks.AttackTagElementalArt,
		ICDTag:             attacks.ICDTagNone,
		ICDGroup:           attacks.ICDGroupDefault,
		StrikeType:         attacks.StrikeTypeBlunt,
		PoiseDMG:           float64(100 * (counter + 1)),
		Element:            attributes.Electro,
		Durability:         50,
		Mult:               skillbase[c.TalentLvlSkill()] + skillbonus[c.TalentLvlSkill()]*float64(counter),
		HitlagFactor:       0.01,
		HitlagHaltFrames:   skillHitlagStages[counter] * 60,
		CanBeDefenseHalted: true,
	}
	if counter > 0 {
		ai.Abil += fmt.Sprintf(" (Level %v)", counter)
	}
	c.Core.QueueAttack(
		ai,
		combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, skillRadius[counter]),
		hitmark,
		hitmark,
		c.makeParticleCB(counter),
		c.makeRevelationCB(hold, stacks),
	)

	// add shield
	c.Core.Player.Shields.Add(&shield.Tmpl{
		ActorIndex: c.Index(),
		Target:     c.Index(),
		Src:        c.Core.F,
		ShieldType: shield.BeidouThunderShield,
		Name:       "Tidecaller (Shield)",
		HP:         shieldPer[c.TalentLvlSkill()]*c.MaxHP() + shieldBase[c.TalentLvlSkill()],
		Ele:        attributes.Electro,
		Expires:    c.Core.F + hitmark, // last until hitmark
	})

	c.SetCDWithDelay(action.ActionSkill, 450, hold+skillCDStart)

	return action.Info{
		Frames:          frames.NewAbilFuncWithOffset(skillFrames, hold),
		AnimationLength: skillFrames[action.InvalidAction] + hold,
		CanQueueAfter:   skillFrames[action.ActionDash] + hold, // earliest cancel
		State:           action.SkillState,
	}, nil
}

func (c *char) makeParticleCB(counter int) info.AttackCBFunc {
	return func(a info.AttackCB) {
		if a.Target.Type() != info.TargettableEnemy {
			return
		}
		if c.StatusIsActive(particleICDKey) {
			return
		}
		c.AddStatus(particleICDKey, 0.4*60, true)

		// 2 if no hit, 3 if 1 hit, 4 if perfect
		c.Core.QueueParticle(c.Base.Key.String(), 2+float64(counter), attributes.Electro, c.ParticleDelay)
	}
}
