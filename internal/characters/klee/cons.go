package klee

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	c1HexereiKey      = "klee-c1-hexerei"
	c1HexereiDuration = 12 * 60
	c1HexereiAtkP     = 0.6

	// C4 (upgraded): the explosion's DMG is increased by 100% if Klee is on-field
	c4OnFieldDmgBonus = 1.0

	c6HexereiKey    = "klee-c6-hexerei"
	c6HexereiPyroP  = 0.4 // on top of the 10% all party members get: Klee has 50% in total
	c6KeepChance    = 0.5
	c6StrikeChance  = 0.4
	c6PyroDuration  = 25 * 60
	c6PyroPartyBuff = 0.1
)

// C1: Attacks and Skills have a certain chance to summon sparks that bombard opponents, dealing DMG equal to
// 120% of Sparks 'n' Splash's DMG.
// Upgraded: for 12s after triggering the above effect, Klee's ATK is increased by 60%.
func (c *char) c1(delay int) {
	if c.Base.Cons < 1 {
		return
	}
	// 0.1 base change, + 0.08 every failure
	if c.Core.Rand.Float64() > c.c1Chance {
		// failed
		c.c1Chance += 0.08
		return
	}
	c.c1Chance = 0.1

	ai := info.AttackInfo{
		ActorIndex:         c.Index(),
		Abil:               "Sparks'n'Splash (C1)",
		AttackTag:          attacks.AttackTagElementalBurst,
		ICDTag:             attacks.ICDTagElementalBurst,
		ICDGroup:           attacks.ICDGroupDefault,
		StrikeType:         attacks.StrikeTypeDefault,
		Element:            attributes.Pyro,
		Durability:         25,
		Mult:               1.2 * burst[c.TalentLvlBurst()],
		CanBeDefenseHalted: true,
		IsDeployable:       true,
	}
	// TODO: should center on target hit by attack that triggered c1
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, 1.5), 0, delay)

	c.c1Hexerei()
}

// Estimate: the bonus starts when c1 is called; the game rolls C1 part-way into the
// animation. The C1 hit that starts it does not benefit (assumption).
func (c *char) c1Hexerei() {
	if !c.IsHexerei {
		return
	}
	m := make([]float64, attributes.EndStatType)
	m[attributes.ATKP] = c1HexereiAtkP
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBaseWithHitlag(c1HexereiKey, c1HexereiDuration),
		AffectedStat: attributes.ATKP,
		Amount: func() []float64 {
			return m
		},
	})
}

// C2: Being hit by Jumpy Dumpty's mines decreases opponents' DEF by 23% for 10s.
// Upgraded: when Klee's Elemental Skill hits an opponent, that opponent's DEF is decreased by 23% for 10s.
// The value used is 23.3%.
func (c *char) c2(a info.AttackCB) {
	if c.Base.Cons < 2 {
		return
	}
	e, ok := a.Target.(*enemy.Enemy)
	if !ok {
		return
	}
	e.AddDefMod(info.DefMod{
		Base:  modifier.NewBaseWithHitlag("kleec2", 10*60),
		Value: -0.233,
	})
}

// makeC2BounceCB extends C2 to the Jumpy Dumpty bounces when upgraded (mines already apply it).
func (c *char) makeC2BounceCB() info.AttackCBFunc {
	if c.Base.Cons < 2 || !c.IsHexerei {
		return nil
	}
	return c.c2
}

// C4 explosion: 555% of ATK as AoE Pyro DMG.
// Upgraded: also triggered when Sparks 'n' Splash ends, and if Klee is on-field when the explosion occurs,
// its DMG is increased by 100%.
func (c *char) c4Explosion(onField bool) {
	ai := info.AttackInfo{
		ActorIndex:         c.Index(),
		Abil:               "Sparkly Explosion (C4)",
		AttackTag:          attacks.AttackTagNone,
		ICDTag:             attacks.ICDTagNone,
		ICDGroup:           attacks.ICDGroupDefault,
		StrikeType:         attacks.StrikeTypeDefault,
		Element:            attributes.Pyro,
		Durability:         50,
		Mult:               5.55,
		CanBeDefenseHalted: true,
		IsDeployable:       true,
	}
	ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 5)
	if !onField {
		c.Core.QueueAttack(ai, ap, 0, 0)
		return
	}
	snap := c.Snapshot(&ai)
	snap.Stats[attributes.DmgP] += c4OnFieldDmgBonus
	c.Core.QueueAttackWithSnap(ai, snap, ap, 0)
}

// C6 (upgraded): for 25s after Sparks 'n' Splash is used, all other party members gain a 10% Pyro DMG Bonus,
// and Klee gains a 50% Pyro DMG Bonus. burst.go gives everyone the 10%; the other 40% is here.
func (c *char) c6Hexerei() {
	if c.Base.Cons < 6 || !c.IsHexerei {
		return
	}
	m := make([]float64, attributes.EndStatType)
	m[attributes.PyroP] = c6HexereiPyroP
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBaseWithHitlag(c6HexereiKey, c6PyroDuration),
		AffectedStat: attributes.PyroP,
		Amount: func() []float64 {
			return m
		},
	})
}

// C6 (Hexerei: Secret Rite): when Klee uses an Explosive Spark, there is a 50% chance it will not be consumed.
func (c *char) c6KeepsSpark() bool {
	if c.Base.Cons < 6 || !c.secretRite() {
		return false
	}
	return c.Core.Rand.Float64() < c6KeepChance
}
