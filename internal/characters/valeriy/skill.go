package valeriy

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

// TODO: Skill frames and hitbox size are estimates.
var skillFrames []int

const (
	skillHitmark   = 12
	skillCancels   = 15
	skillCD        = 10 * 60
	skillMomentum  = 40
	shieldDuration = 18 * 60
	particleICDKey = "valeriy-particle-icd"
	particleICD    = 0.3 * 60

	c2EMKey      = "valeriy-c2-em"
	c2EMDuration = 18 * 60
	c2EM         = 100
	c2PerPoint   = 0.08
	c2MaxPoints  = 20 // per shield
)

func init() {
	skillFrames = frames.InitAbilSlice(skillCancels)
}

func (c *char) Skill(p map[string]int) (action.Info, error) {
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Active Defense: Bastion Charge",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       skill[c.TalentLvlSkill()],
	}
	c.Core.QueueAttack(
		ai,
		combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 1.5}, 3.5),
		skillHitmark,
		skillHitmark,
		c.particleCB,
	)

	c.c2EM()
	c.QueueCharTask(func() {
		c.genShield()
		gain := float64(skillMomentum)
		if c.Base.Cons >= 1 && c.c1FirstSkill {
			// C1: +150% for the first Skill of the fight
			gain *= 2.5
		}
		c.c1FirstSkill = false
		c.addMomentum(gain)
	}, skillHitmark)

	c.SetCDWithDelay(action.ActionSkill, skillCD, skillHitmark)
	c.Core.Tasks.Add(c.openNAMortar, skillCancels)

	return action.Info{
		Frames:          frames.NewAbilFunc(skillFrames),
		AnimationLength: skillFrames[action.InvalidAction],
		CanQueueAfter:   skillFrames[action.ActionSwap],
		State:           action.SkillState,
	}, nil
}

func (c *char) particleCB(a info.AttackCB) {
	if a.Target.Type() != info.TargettableEnemy {
		return
	}
	if c.StatusIsActive(particleICDKey) {
		return
	}
	c.AddStatus(particleICDKey, particleICD, true)
	c.Core.QueueParticle(c.Base.Key.String(), 3, attributes.Electro, c.ParticleDelay)
}

// genShield creates the Supercharged Shield, a team shield; a new one replaces
// the old one.
func (c *char) genShield() {
	lvl := c.TalentLvlSkill()
	hp := shieldPct[lvl]*c.TotalAtk() + shieldFlat[lvl]
	c.c2Overflow = 0
	c.Core.Player.Shields.Add(&shield.Tmpl{
		ActorIndex: c.Index(),
		Target:     -1,
		Src:        c.Core.F,
		ShieldType: shield.ValeriySkill,
		Name:       "Supercharged Shield",
		HP:         hp,
		Ele:        attributes.Electro,
		Expires:    c.Core.F + shieldDuration,
	})
	c.Core.Log.NewEvent("valeriy shield", glog.LogCharacterEvent, c.Index()).Write("hp", hp)
}

// c2OverflowShield: at C2, Impact Momentum above the cap adds 8% of Valeriy's
// ATK per point to the shield, up to 20 points per shield.
func (c *char) c2OverflowShield(over float64) {
	if c.Base.Cons < 2 || over <= 0 {
		return
	}
	s, ok := c.Core.Player.Shields.Get(shield.ValeriySkill).(*shield.Tmpl)
	if !ok || s == nil {
		return
	}
	add := min(over, c2MaxPoints-c.c2Overflow)
	if add <= 0 {
		return
	}
	c.c2Overflow += add
	s.HP += add * c2PerPoint * c.TotalAtk()
}

func (c *char) c2EM() {
	if c.Base.Cons < 2 {
		return
	}
	m := make([]float64, attributes.EndStatType)
	m[attributes.EM] = c2EM
	for _, ch := range c.Core.Player.Chars() {
		ch.AddStatMod(character.StatMod{
			Base:         modifier.NewBaseWithHitlag(c2EMKey, c2EMDuration),
			AffectedStat: attributes.EM,
			Amount: func() []float64 {
				return m
			},
		})
	}
}
