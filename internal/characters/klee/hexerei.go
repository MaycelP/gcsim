package klee

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/enemy"
)

const (
	boomBadgeNormalKey = "klee-boom-badge-normal"
	boomBadgeSkillKey  = "klee-boom-badge-skill"
	boomBadgeBurstKey  = "klee-boom-badge-burst"
	boomBadgeDuration  = 20 * 60

	secretRiteStrikeRadius = 3
)

// Boom-Boom Strike deals 115%/130%/150% of its original DMG with 1/2/3 Boom Badges.
var boomBadgeMult = []float64{1, 1.15, 1.30, 1.50}

// secretRite reports whether Hexerei: Secret Rite is active for Klee.
func (c *char) secretRite() bool {
	return c.IsHexerei && c.Core.Player.GetHexereiCount() >= 2
}

// secretRiteNormals reports whether the Secret Rite part of Pounding Surprise (A1) applies.
func (c *char) secretRiteNormals() bool {
	return c.Base.Ascension >= 1 && c.secretRite()
}

// Witch's Eve Rite: Sparkborne Magic (Hexerei: Secret Rite)
// When Klee deals DMG with Normal Attacks, Elemental Skills, or Elemental Bursts, she gains 1 Boom Badge
// that lasts 20s. Each type of attack can grant at most 1 Boom Badge this way, and each badge has its own
// independent timer. While Klee has 1/2/3 Boom Badges, her special Charged Attack Boom-Boom Strike deals
// 115%/130%/150% of its original DMG.
func (c *char) boomBadgeInit() {
	if !c.IsHexerei {
		return
	}
	c.Core.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		if _, ok := args[0].(*enemy.Enemy); !ok {
			return
		}
		atk := args[1].(*info.AttackEvent)
		if atk.Info.ActorIndex != c.Index() {
			return
		}
		if !c.secretRite() {
			return
		}
		// Estimate: a later hit of the same type refreshes that badge's 20s timer.
		switch atk.Info.AttackTag {
		case attacks.AttackTagNormal:
			c.AddStatus(boomBadgeNormalKey, boomBadgeDuration, true)
		case attacks.AttackTagElementalArt:
			c.AddStatus(boomBadgeSkillKey, boomBadgeDuration, true)
		case attacks.AttackTagElementalBurst:
			c.AddStatus(boomBadgeBurstKey, boomBadgeDuration, true)
		}
	}, "klee-boom-badge")
}

func (c *char) boomBadgeCount() int {
	count := 0
	for _, k := range []string{boomBadgeNormalKey, boomBadgeSkillKey, boomBadgeBurstKey} {
		if c.StatusIsActive(k) {
			count++
		}
	}
	return count
}

// boomBoomMult is the factor applied to a Boom-Boom Strike's talent multiplier by Boom Badges.
func (c *char) boomBoomMult() float64 {
	if !c.secretRite() {
		return 1
	}
	return boomBadgeMult[c.boomBadgeCount()]
}

// Hexerei: Secret Rite: during Sparks 'n' Splash the third Normal Attack consumes 1 Explosive Spark
// for an extra Boom-Boom Strike. C6: the first and second have a 40% chance to do the same.
//
// The extra strike triggers A4 but grants no Boom Badge and rolls for neither a Spark nor C1.
// It is decided when the Normal Attack starts, so cancelling does not stop it. Estimates: it is
// released at the Normal Attack's hitmark, travels like a Charged Attack, and the Spark is
// spent and the badges read at the start (in game slightly later).
func (c *char) trySecretRiteStrike(normalIndex, release, travel int) {
	if !c.secretRiteNormals() {
		return
	}
	if c.Core.Status.Duration(burstKey) <= 0 {
		return
	}
	if c.sparkCount() < 1 {
		return
	}
	switch normalIndex {
	case 2:
	case 0, 1:
		if c.Base.Cons < 6 {
			return
		}
		if c.Core.Rand.Float64() >= c6StrikeChance {
			return
		}
	default:
		return
	}

	ai := c.chargeAttackInfo("Boom-Boom Strike (Secret Rite)")
	ai.Mult *= c.boomBoomMult()
	c.Core.Log.NewEvent("klee secret rite: extra boom-boom strike", glog.LogCharacterEvent, c.Index()).
		Write("normal", normalIndex+1).
		Write("badges", c.boomBadgeCount()).
		Write("sparks_before", c.sparkCount())
	c.consumeSpark()

	c.Core.Tasks.Add(func() {
		snap := c.Snapshot(&ai)
		snap.Stats[attributes.DmgP] += a1SparkDmgBonus
		c.Core.QueueAttackWithSnap(
			ai,
			snap,
			combat.NewCircleHit(c.Core.Combat.Player(), c.Core.Combat.PrimaryTarget(), nil, secretRiteStrikeRadius),
			travel,
			c.makeA4CB(),
		)
	}, release)
}
