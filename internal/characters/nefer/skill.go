package nefer

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

var skillFrames []int

const (
	// Elemental Skill.

	// hit, cooldown and Shadow Dance start together (the count has the cooldown 2 f earlier)
	skillStart = 24
	// a second Skill is refused for this long
	skillLock = 69

	skillAbil = "Senet Strategy: Dance of a Thousand Nights"
	// she rushes to the target; gcsim does not move the player, so the hit is centred on it
	skillRadius = 5.0
	skillPoise  = 50
)

func init() {
	// Elemental Skill (a second Skill is also held back by skillLock)
	skillFrames = frames.InitAbilSlice(52)
	skillFrames[action.ActionAttack] = 26
	skillFrames[action.ActionCharge] = 29
	skillFrames[action.ActionBurst] = 38
	skillFrames[action.ActionDash] = 38
	skillFrames[action.ActionJump] = 38
	skillFrames[action.ActionSwap] = 25
	skillFrames[action.ActionWalk] = 34
}

// Skill: the cooldown, the hit, Shadow Dance (9 s, 3 Phantasm Performance
// charges), the A1 seed window and C2's Veil stacks all start together.
func (c *char) Skill(p map[string]int) (action.Info, error) {
	c.QueueCharTask(c.skillStart, skillStart)

	return action.Info{
		Frames:          frames.NewAbilFunc(skillFrames),
		AnimationLength: skillFrames[action.InvalidAction],
		CanQueueAfter:   skillFrames[action.ActionSwap], // earliest cancel
		State:           action.SkillState,
	}, nil
}

func (c *char) skillStart() {
	c.SetCD(action.ActionSkill, skillCD)
	c.AddStatus(skillLockKey, skillLock, true)

	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       skillAbil,
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		PoiseDMG:   skillPoise,
		Element:    attributes.Dendro,
		Durability: 25,
		Mult:       skillAtk[c.TalentLvlSkill()],
		FlatDmg:    c.Stat(attributes.EM) * skillEM[c.TalentLvlSkill()],
	}
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, skillRadius), 0, 0, c.particleCB)

	// a recast refreshes Shadow Dance and resets the charges to 3
	c.AddStatus(danceKey, danceDur, true)
	c.phantasmLeft = phantasmCharges
	c.Core.Log.NewEvent("nefer shadow dance", glog.LogCharacterEvent, c.Index()).
		Write("phantasm", c.phantasmLeft).
		Write("expiry", c.StatusExpiry(danceKey))

	c.a1OnSkill()
	c.c2OnSkill()
	c.c4OnSkill()
}

// 3 Dendro particles (2/3 chance) or 2 on the first Skill hit on an enemy.
func (c *char) particleCB(a info.AttackCB) {
	if a.Target.Type() != info.TargettableEnemy {
		return
	}
	if c.StatusIsActive(particleICDKey) {
		return
	}
	c.AddStatus(particleICDKey, 0.2*60, true)

	count := 2.0
	if c.Core.Rand.Float64() < 0.6667 {
		count = 3
	}
	c.Core.QueueParticle(c.Base.Key.String(), count, attributes.Dendro, c.ParticleDelay)
}
