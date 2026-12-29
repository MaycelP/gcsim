package anastasya

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	c1ATK = 0.15
	c1EM  = 60.0

	c2Key       = "anastasya-c2"
	c2LoveKey   = "anastasya-c2-love"
	c2HonorKey  = "anastasya-c2-honor"
	c2CD        = 0.5
	c2LoveDur   = 30 * 60
	c2HonorMult = 1.3
	c2HonorDur  = 15 * 60
	c2Elevation = 0.05

	c4Mult = 1.3

	c6Key       = "anastasya-c6"
	c6ICDKey    = "anastasya-c6-icd"
	c6Dur       = 30 * 60
	c6ICD       = 15 * 60
	c6Triumph   = 2.0
	c6PartyElev = 0.10
	c6Doom      = 2.5
	c6SelfElev  = 0.20
	c6DoomAbil  = doomAbil + " (C6)"
)

func (c *char) c4Mult() float64 {
	if c.Base.Cons >= 4 {
		return c4Mult
	}
	return 1
}

// C1: Accolades also give Cryo characters ATK +15% and others EM +60. Sharing does not dispel
// the sharer's own; while she is Sealed, each shared part counts 300% (accolades, asc.go).
func (c *char) c1Init(char *character.CharWrapper) {
	idx := char.Index()
	m := make([]float64, attributes.EndStatType)
	stat, amt := attributes.EM, c1EM
	if char.Base.Element == attributes.Cryo {
		stat, amt = attributes.ATKP, c1ATK
	}
	char.AddStatMod(character.StatMod{
		Base:         modifier.NewBase(a1Key+"-c1", -1),
		AffectedStat: stat,
		Amount: func() []float64 {
			n := c.accolades(idx)
			if n <= 0 {
				return nil
			}
			m[stat] = amt * n * c.c4Mult()
			return m
		},
	})
}

// C2: after her Skill, by Blessing: Love, party Stellar Glimmer CRIT DMG +50% for 30s; Honor,
// her Normal Attacks, The Evernight and Doom at 130% for 15s. Party Stellar Glimmer DMG is
// also Elevated by 5%.
func (c *char) c2OnSkill(hold bool) {
	if c.Base.Cons < 2 {
		return
	}
	if hold {
		c.AddStatus(c2HonorKey, c2HonorDur, true)
		return
	}
	c.AddStatus(c2LoveKey, c2LoveDur, true)
}

// c2HonorMult scales the talent multiplier only, not flat DMG.
func (c *char) c2HonorMult(ai *info.AttackInfo) {
	if c.Base.Cons < 2 || !c.StatusIsActive(c2HonorKey) {
		return
	}
	ai.Mult *= c2HonorMult
}

func (c *char) c2Init() {
	if c.Base.Cons < 2 {
		return
	}
	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if !atk.Info.AttackTag.IsStellarDirect() {
			return
		}
		atk.Info.Elevation += c2Elevation
		if c.StatusIsActive(c2LoveKey) {
			atk.Snapshot.Stats[attributes.CD] += c2CD
		}
	}, c2Key)
	// the reaction's elevation and CRIT DMG apply to each contribution, not to the final attack
	c.Core.Events.Subscribe(event.OnSpecialReactionContrib, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if !atk.Info.AttackTag.IsStellarReact() {
			return
		}
		atk.Info.Elevation += c2Elevation
		if c.StatusIsActive(c2LoveKey) {
			atk.Snapshot.Stats[attributes.CD] += c2CD
		}
	}, c2Key+"-reaction")
}

// C6: after her Skill, by Blessing, for 30s, once every 15s. Love: the next switch to another
// character triggers Triumph at 200%; party Stellar Glimmer Elevated 10%. Honor: the next tap
// triggers Doom's third attack at 250% (with all Accolades if the others are not Sealed); her
// Stellar Glimmer Elevated 20%. See c6OnOthersSealEnd for removal.
func (c *char) c6OnSkill(hold bool) {
	if c.Base.Cons < 6 || c.StatusIsActive(c6ICDKey) {
		return
	}
	// 1 f short of 15s, so a Skill pressed exactly off cooldown triggers C6 again
	c.AddStatus(c6ICDKey, c6ICD-1, false)
	// TODO: overlap of the two effects not confirmed; here each runs its own 30s and both stack
	if hold {
		c.c6HonorUntil = c.Core.F + c6Dur
		c.c6HonorArmed = true
		return
	}
	c.c6LoveUntil = c.Core.F + c6Dur
	c.c6LoveArmed = true
}

// c6OnOthersSealEnd removes only Honor's pending Doom, not the Elevation.
func (c *char) c6OnOthersSealEnd() {
	c.c6HonorArmed = false
}

func (c *char) c6OnTap(delay int) {
	if c.Base.Cons < 6 || !c.c6HonorArmed || c.Core.F >= c.c6HonorUntil {
		return
	}
	c.c6HonorArmed = false
	ap := combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, 5)
	c.Core.Tasks.Add(func() {
		ai := c.glimmerInfo(c6DoomAbil, burstDoom3SSC, burstDoom3SSw, c.TalentLvlBurst())
		// TODO: unknown whether C2's Honor line applies to this hit; it does not here
		ai.Mult *= c6Doom
		c.Core.QueueAttack(ai, ap, 0, 1)
	}, delay)
}

func (c *char) isC6Doom(atk *info.AttackEvent) bool {
	return atk.Info.ActorIndex == c.Index() &&
		(atk.Info.Abil == c6DoomAbil+stellarConductText || atk.Info.Abil == c6DoomAbil+stellarSwirlText)
}

func (c *char) c6Init() {
	if c.Base.Cons < 6 {
		return
	}
	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if !atk.Info.AttackTag.IsStellarDirect() {
			return
		}
		c.c6Elevate(atk)
		// the Doom hit itself carries the Honor effect that triggered it
		if c.isC6Doom(atk) && !c.othersSealed() {
			// add the Accolades she lacks, with C1's ATK and C4's 130%
			n := float64(len(c.Core.Player.Chars()))
			missing := max(n-c.accolades(c.Index()), 0) * c.c4Mult()
			atk.Snapshot.Stats[attributes.CD] += accoladeCD * missing
			atk.Snapshot.Stats[attributes.ATKP] += c1ATK * missing
		}
	}, c6Key)
	c.Core.Events.Subscribe(event.OnSpecialReactionContrib, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if !atk.Info.AttackTag.IsStellarReact() {
			return
		}
		c.c6Elevate(atk)
	}, c6Key+"-reaction")

	c.Core.Events.Subscribe(event.OnCharacterSwap, func(args ...any) {
		next := args[1].(int)
		if next == c.Index() || !c.c6LoveArmed || c.Core.F >= c.c6LoveUntil {
			return
		}
		c.c6LoveArmed = false
		c.triumph(c6Triumph)
	}, c6Key+"-triumph")
}

// c6Elevate: Love Elevates the party's Stellar Glimmer DMG, Honor hers. The C6 Doom hit always
// has Honor's, even if it lands after the 30s.
func (c *char) c6Elevate(atk *info.AttackEvent) {
	if c.Core.F < c.c6LoveUntil {
		atk.Info.Elevation += c6PartyElev
	}
	if atk.Info.ActorIndex != c.Index() {
		return
	}
	if c.Core.F < c.c6HonorUntil || c.isC6Doom(atk) {
		atk.Info.Elevation += c6SelfElev
	}
}
