package danica

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

var skillFrames []int

const (
	skillAbil = "Scouring Anchor"

	skillHitmark = 22

	// the Skill's hit and Will to Protect's share one 16s particle gate
	particleCount = 5.0
	particleICD   = 16*60 - 1 // a status is still active on its expiry frame
)

func init() {
	// skill -> x; N1 is Dehya's, Skill and Burst reuse it (estimates)
	skillFrames = frames.InitAbilSlice(39) // E -> N1
	skillFrames[action.ActionSkill] = 39
	skillFrames[action.ActionBurst] = 39
	skillFrames[action.ActionDash] = 36 // Dehya's offset, estimate
	skillFrames[action.ActionJump] = 38 // Dehya's offset, estimate
	skillFrames[action.ActionSwap] = 35 // Dehya's offset, estimate
}

func (c *char) Skill(p map[string]int) (action.Info, error) {
	if c.onFieldE2Ready() {
		return c.onFieldE2(1), nil
	}

	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       skillAbil,
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       skillSkill[c.TalentLvlSkill()],
	}
	c.Core.QueueAttack(
		ai,
		combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 4.5),
		skillHitmark,
		skillHitmark,
		c.particleCB,
	)
	// summoned at the swing's hit (estimate)
	c.Core.Tasks.Add(c.summonAnchor, skillHitmark)
	c.SetCD(action.ActionSkill, int(skillSkillCd*60))

	return action.Info{
		Frames:          frames.NewAbilFunc(skillFrames),
		AnimationLength: skillFrames[action.InvalidAction],
		CanQueueAfter:   skillFrames[action.ActionSwap],
		State:           action.SkillState,
	}, nil
}

// Will to Purge's hit generates no particles
func (c *char) particleCB(a info.AttackCB) {
	if a.Target.Type() != info.TargettableEnemy {
		return
	}
	if c.StatusIsActive(skillParticleICDKey) {
		return
	}
	c.AddStatus(skillParticleICDKey, particleICD, false)
	c.Core.QueueParticle(c.Base.Key.String(), particleCount, attributes.Electro, c.ParticleDelay)
}
