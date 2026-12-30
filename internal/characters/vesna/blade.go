package vesna

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const (
	// The Lv. 2 Spirit Blade hits 0.5 s after it is created.
	lv2BladeDelay = 30
	// counted: the Lv. 2 blade and the first four Lv. 3 blades land this much
	// after their animation points; cause unknown.
	bladeDelay = 4

	stellarSwirlText = " (Stellar Swirl)"
)

type bladeKind int

const (
	bladeLv2 bladeKind = iota
	bladeLv3
	bladeLv3Final
	bladeBurst
	bladeTranspose
)

// bladeSpec is the game data of one kind of Spirit Blade.
type bladeSpec struct {
	abil      string
	mult      []float64 // per talent level; nil for C6
	ssMult    []float64 // the "Stellar Swirl DMG" row
	flatMult  float64   // C6: one value for both variants
	burst     bool      // burst talent level, Elemental Burst DMG, no ICD
	tag       attacks.AttackTag
	strike    attacks.StrikeType
	icdTag    attacks.ICDTag
	poise     float64
	starPoise float64
	// onTarget: centred on the target; otherwise offsetY in front of Vesna
	onTarget   bool
	radius     float64
	offsetY    float64
	haltFrames float64
	factor     float64
	deployable bool
}

var bladeSpecs = map[bladeKind]bladeSpec{
	// Centred on the target, as Vesna dashes to it (approximation).
	bladeLv2: {
		abil:       "Spirit Blade (Lv. 2)",
		mult:       spiritBladeLv2,
		ssMult:     spiritBladeLv2SSw,
		tag:        attacks.AttackTagElementalArt,
		strike:     attacks.StrikeTypeSlash,
		icdTag:     attacks.ICDTagVesnaElementalArt,
		poise:      50,
		starPoise:  50,
		onTarget:   true,
		radius:     5,
		deployable: true,
	},
	bladeLv3: {
		abil:       "Spirit Blade (Lv. 3)",
		mult:       spiritBladeLv3,
		ssMult:     spiritBladeLv3SSw,
		tag:        attacks.AttackTagElementalArt,
		strike:     attacks.StrikeTypeSlash,
		icdTag:     attacks.ICDTagVesnaElementalArt,
		poise:      20,
		starPoise:  25,
		radius:     6,
		offsetY:    1,
		haltFrames: 0.03 * 60,
		factor:     0.01,
	},
	bladeLv3Final: {
		abil:       "Spirit Blade (Lv. 3 Final Hit)",
		mult:       spiritBladeLv3Final,
		ssMult:     spiritBladeLv3FinalSSw,
		tag:        attacks.AttackTagElementalArt,
		strike:     attacks.StrikeTypeSlash,
		icdTag:     attacks.ICDTagVesnaElementalArt,
		poise:      40,
		starPoise:  50,
		radius:     6,
		offsetY:    1,
		haltFrames: 0.03 * 60,
		factor:     0.01,
	},
	// Placed 5 m in front of Vesna at the press and does not move (position
	// fixed at the press: estimate).
	bladeBurst: {
		abil:       "For the Tsaritsa! (Spirit Blade)",
		mult:       burst,
		ssMult:     burstSSw,
		burst:      true,
		tag:        attacks.AttackTagElementalBurst,
		strike:     attacks.StrikeTypeSlash,
		icdTag:     attacks.ICDTagNone,
		poise:      125,
		starPoise:  150,
		radius:     6.5,
		offsetY:    5,
		haltFrames: 0.05 * 60,
		factor:     0.05,
		deployable: true,
	},
	// C6: no attack tag, so not Elemental Skill DMG. Estimate: Vesna's own hit
	// (not a gadget), centred on her.
	bladeTranspose: {
		abil:       "Windborne Sword: Transpose (Spirit Blade)",
		flatMult:   c6TransposeBladeDMG,
		tag:        attacks.AttackTagNone,
		icdTag:     attacks.ICDTagVesnaTranspose,
		poise:      40,
		starPoise:  40,
		radius:     4,
		haltFrames: 0.03 * 60,
		factor:     0.01,
	},
}

func (c *char) bladePattern(kind bladeKind) info.AttackPattern {
	spec := bladeSpecs[kind]
	if spec.onTarget {
		return combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, spec.radius)
	}
	return combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: spec.offsetY}, spec.radius)
}

// spiritBlade deals one Spirit Blade hit now. All get the A1 bonus, read at the
// hit (C6 blade: estimate). In Radiance the hit is Stellar Swirl DMG instead:
// no gauge, no ICD, ignores DEF.
func (c *char) spiritBlade(kind bladeKind, radiant bool, ap info.AttackPattern) {
	spec := bladeSpecs[kind]

	lvl := c.TalentLvlSkill()
	if spec.burst {
		lvl = c.TalentLvlBurst()
	}
	mult, ssMult := spec.flatMult, spec.flatMult
	if spec.mult != nil {
		mult, ssMult = spec.mult[lvl], spec.ssMult[lvl]
	}
	a1 := c.a1Mult()

	ai := info.AttackInfo{
		ActorIndex:       c.Index(),
		Abil:             spec.abil,
		StrikeType:       spec.strike,
		Element:          attributes.Anemo,
		HitlagHaltFrames: spec.haltFrames,
		HitlagFactor:     spec.factor,
		IsDeployable:     spec.deployable,
	}
	if radiant {
		ai.Abil += stellarSwirlText
		ai.AttackTag = attacks.AttackTagDirectStellarSwirl
		ai.ICDTag = attacks.ICDTagNone
		ai.ICDGroup = attacks.ICDGroupDefault
		ai.Durability = 0
		ai.IgnoreDefPercent = 1
		ai.PoiseDMG = spec.starPoise
		ai.Mult = ssMult * a1
	} else {
		ai.AttackTag = spec.tag
		ai.ICDTag = spec.icdTag
		ai.ICDGroup = attacks.ICDGroupVesnaMagicSword
		if spec.icdTag == attacks.ICDTagNone {
			ai.ICDGroup = attacks.ICDGroupDefault
		}
		ai.Durability = 25
		ai.PoiseDMG = spec.poise
		ai.Mult = mult * a1
	}

	c.Core.QueueAttack(ai, ap, 0, 0, c.particleCB)
}
