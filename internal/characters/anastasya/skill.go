package anastasya

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

var (
	skillTapFrames  []int
	skillHoldFrames []int
)

const (
	skillAbil      = "Polestar's Divine Judgment"
	crownAbil      = "Palestar Crown"
	particleICDKey = "anastasya-particle-icd"

	stellarConductText = " (Stellar-Conduct)"
	stellarSwirlText   = " (Stellar Swirl)"

	// Skill. Swap cancel assumed the same as Burst.
	skillTapHitmark  = 15
	skillHoldHitmark = 41

	// Palestar Crown: first attack one period after the throw (estimate, may be later)
	crownFirst  = 120
	crownPeriod = 120 // every 2s
	crownGap    = 8
)

func init() {
	// skill (other cancels assumed the same as Burst)
	skillTapFrames = frames.InitAbilSlice(36)
	skillHoldFrames = frames.InitAbilSlice(48)
}

// stellarInfo is a hit "considered DMG from the corresponding Stellar Glimmer reaction": Cryo, no
// gauge, DEF ignored, scaling off her ATK.
func (c *char) stellarInfo(abil string, tag attacks.AttackTag, mult float64) info.AttackInfo {
	if tag == attacks.AttackTagDirectStellarSwirl {
		abil += stellarSwirlText
	} else {
		abil += stellarConductText
	}
	return info.AttackInfo{
		ActorIndex:       c.Index(),
		Abil:             abil,
		AttackTag:        tag,
		ICDTag:           attacks.ICDTagNone,
		ICDGroup:         attacks.ICDGroupDefault,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          attributes.Cryo,
		Durability:       0,
		IgnoreDefPercent: 1,
		Mult:             mult,
	}
}

// glimmerInfo is "Stellar-Conduct reaction DMG" that is dealt as the Stellar Glimmer of her current
// Radiance instead: Stellar Swirl only in Radiance: Stellar Swirl.
func (c *char) glimmerInfo(abil string, ssc, ssw []float64, lvl int) info.AttackInfo {
	if c.getRadiance() == radianceStellarSwirl {
		return c.stellarInfo(abil, attacks.AttackTagDirectStellarSwirl, ssw[lvl])
	}
	return c.stellarInfo(abil, attacks.AttackTagDirectStellarConduct, ssc[lvl])
}

// Elemental Skill: AoE Cryo DMG, then tap: Blessing of Love and the Palestar Crown; hold:
// Blessing of Honor. While a Doom stage is pending, the press uses it instead (seal.go).
func (c *char) Skill(p map[string]int) (action.Info, error) {
	if c.doomReady() {
		return c.doom(), nil
	}

	hold := p["hold"] == 1
	lvl := c.TalentLvlSkill()

	hitmark := skillTapHitmark
	f := skillTapFrames
	mult := skillTap[lvl]
	if hold {
		hitmark = skillHoldHitmark
		f = skillHoldFrames
		mult = skillHold[lvl]
	}

	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       skillAbil,
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       mult,
	}
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 5), hitmark, hitmark, c.particleCB)
	c.SetCD(action.ActionSkill, int(skillCD*60))

	if hold {
		c.startHonor()
	} else {
		c.c6OnTap(hitmark)
		c.endHonor("tap")
		c.Core.Tasks.Add(c.startCrown, hitmark)
	}
	c.a1OnSkill()
	c.c2OnSkill(hold)
	c.c6OnSkill(hold)

	return action.Info{
		Frames:          frames.NewAbilFunc(f),
		AnimationLength: f[action.InvalidAction],
		CanQueueAfter:   f[action.InvalidAction],
		State:           action.SkillState,
	}, nil
}

// particleCB: 5 particles on either press, once per 15s.
func (c *char) particleCB(a info.AttackCB) {
	if a.Target.Type() != info.TargettableEnemy {
		return
	}
	if c.StatusIsActive(particleICDKey) {
		return
	}
	// one frame short of 15s, so a Skill pressed exactly off cooldown still generates particles
	c.AddStatus(particleICDKey, 15*60-1, false)
	c.Core.QueueParticle(c.Base.Key.String(), 5, attributes.Cryo, c.ParticleDelay)
}

// Blessing of Honor: lasts its duration row; The Evernight Yields to Dawn pauses the timer.

func (c *char) startHonor() {
	c.honorActive = true
	c.honorSrc = c.Core.F
	c.honorRemain = int(skillHonorDur * 60)
	c.honorFrom = c.Core.F
	c.NormalCounter = 0
	c.queueHonorCheck()
	c.Core.Log.NewEvent("anastasya gains the blessing of honor", glog.LogCharacterEvent, c.Index()).
		Write("remaining", c.honorRemain)
}

func (c *char) queueHonorCheck() {
	src := c.honorSrc
	c.Core.Tasks.Add(func() {
		if !c.honorActive || c.honorSrc != src || c.evernightOn || c.honorRemainNow() > 0 {
			return
		}
		c.endHonor("expired")
	}, c.honorRemainNow())
}

func (c *char) honorRemainNow() int {
	if c.evernightOn {
		return c.honorRemain
	}
	return max(c.honorRemain-(c.Core.F-c.honorFrom), 0)
}

func (c *char) honorLive() bool {
	return c.honorActive && (c.evernightOn || c.honorRemainNow() > 0)
}

func (c *char) endHonor(reason string) {
	if !c.honorActive {
		return
	}
	c.honorActive = false
	c.NormalCounter = 0
	c.Core.Log.NewEvent("anastasya blessing of honor ends", glog.LogCharacterEvent, c.Index()).
		Write("reason", reason)
}

// Palestar Crown: follows the active character and attacks every 2s; To the New World pauses its
// timer. A new tap replaces the current Crown.

func (c *char) startCrown() {
	c.crownActive = true
	c.crownSrc = c.Core.F
	c.crownRemain = int(skillCrownDur * 60)
	c.crownFrom = c.Core.F
	src := c.crownSrc
	var tick func()
	tick = func() {
		if c.crownSrc != src || !c.crownLive() {
			return
		}
		c.crownAttack()
		c.Core.Tasks.Add(tick, crownPeriod)
	}
	c.Core.Tasks.Add(tick, crownFirst)
	c.Core.Log.NewEvent("anastasya summons the palestar crown", glog.LogCharacterEvent, c.Index()).
		Write("remaining", c.crownRemain)
}

func (c *char) crownRemainNow() int {
	if c.tnwLive() {
		return c.crownRemain
	}
	return max(c.crownRemain-(c.Core.F-c.crownFrom), 0)
}

func (c *char) crownLive() bool {
	return c.crownActive && (c.tnwLive() || c.crownRemainNow() > 0)
}

// crownAttack: 2 instances of AoE Cryo DMG. In Radiance the second becomes Stellar Glimmer DMG
// instead. During To the New World each attack deals 1 additional instance considered
// Stellar-Conduct reaction DMG (Stellar Swirl in Radiance: Stellar Swirl).
func (c *char) crownAttack() {
	lvl := c.TalentLvlSkill()
	ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 4)
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       crownAbil,
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagAnastasyaCrown,
		ICDGroup:   attacks.ICDGroupAnastasyaCrown,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       skillCrown[lvl],
	}
	c.Core.QueueAttack(ai, ap, 0, 1)

	c.Core.Tasks.Add(func() {
		second := ai
		switch c.getRadiance() {
		case radianceStellarConduct:
			second = c.stellarInfo(crownAbil, attacks.AttackTagDirectStellarConduct, skillCrownSSC[lvl])
		case radianceStellarSwirl:
			second = c.stellarInfo(crownAbil, attacks.AttackTagDirectStellarSwirl, skillCrownSSw[lvl])
		}
		c.Core.QueueAttack(second, ap, 0, 1)
	}, crownGap)

	if !c.tnwLive() {
		return
	}
	blvl := c.TalentLvlBurst()
	c.Core.Tasks.Add(func() {
		c.Core.QueueAttack(c.glimmerInfo(crownAbil+" (To the New World)", burstCrownSSC, burstCrownSSw, blvl), ap, 0, 1)
	}, 2*crownGap)
}
