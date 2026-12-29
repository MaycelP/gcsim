package anemo

import (
	"slices"

	"github.com/genshinsim/gcsim/internal/characters/traveler/common"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/enemy"
)

const (
	foreignCDKey     = "traveleranemo-whirlwind-cd"
	foreignActiveKey = "traveleranemo-whirlwind-active"
	foreignName      = "Whirlwind"
	// one stack per element: Pyro, Hydro, Cryo and Electro
	foreignMax     = 4
	foreignNeed    = 2
	foreignBonus   = 0.6
	foreignStackNm = "traveleranemo blade of the dawn breeze"
	bladeWindMult  = 0.5
)

// Foreign Windwrath:
// Additionally, when Pyro, Hydro, Cryo, or Electro attacks from nearby party members hit opponents,
// Traveler will receive 1 stack of Blade of the Dawn Breeze. Each Elemental Type can grant 1 Blade of
// the Dawn Breeze stack. After obtaining at least 2 stacks of Blade of the Dawn Breeze, performing a
// Charged Attack will consume all stacks of Blade of the Dawn Breeze and transform into the special
// Charged Attack: Whirlwind.
// Assumed: any DMG of these elements from a party member (Traveler included) counts,
// transformative reactions included.
func (c *Traveler) foreignInit() {
	if !c.foreign.Enabled() {
		return
	}
	c.Core.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		if _, ok := args[0].(*enemy.Enemy); !ok {
			return
		}
		atk := args[1].(*info.AttackEvent)
		switch atk.Info.Element {
		case attributes.Pyro, attributes.Hydro, attributes.Cryo, attributes.Electro:
		default:
			return
		}
		// For the duration of Charged Attack: Whirlwind, no Blade of the Dawn Breeze will be obtained.
		if c.StatusIsActive(foreignActiveKey) {
			return
		}
		if slices.Contains(c.dawnBreeze, atk.Info.Element) {
			return
		}
		c.dawnBreeze = append(c.dawnBreeze, atk.Info.Element)
		c.foreign.Add(1)
	}, "traveleranemo-foreign-windwrath")
}

// Charged Attack: Whirlwind
//   - Each Charged Attack hit deals increased Anemo DMG. Increase in DMG is equal to 60% of Traveler's
//     ATK.
//   - Every time a Blade of the Dawn Breeze of a certain elemental type is consumed, a Blade Wind
//     matching this elemental type will also be summoned, dealing elemental DMG equal to 50% of
//     Traveler's ATK. This DMG is considered Charged Attack DMG.
//
// Assumed: Blade Winds hit with the last Charged Attack hit, same hitbox; Whirlwind ends then.
func (c *Traveler) foreignCA() func(*info.AttackInfo, *info.AttackPattern) {
	if c.foreign.TryConsume(chargeHitmarks[c.gender][0]) == 0 {
		return nil
	}
	elements := c.dawnBreeze
	c.dawnBreeze = nil

	lastHitmark := chargeHitmarks[c.gender][len(chargeHitmarks[c.gender])-1]
	// +1 so that the hits landing on the last hitmark cannot grant stacks either
	c.AddStatus(foreignActiveKey, lastHitmark+1, true)

	for _, ele := range elements {
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "Blade Wind (" + ele.String() + ")",
			AttackTag:  attacks.AttackTagExtra,
			// ICD and gauge of the Blade Winds are unknown
			ICDTag:     attacks.ICDTagNone,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    ele,
			Durability: 25,
			Mult:       bladeWindMult,
		}
		// snapshot timing is unknown; assumed on landing
		c.Core.QueueAttack(ai, common.ForeignCAPattern(c.Core.Combat.Player()), lastHitmark, lastHitmark)
	}

	return func(ai *info.AttackInfo, ap *info.AttackPattern) {
		common.ForeignCAHit(ai, ap, c.Core.Combat.Player(), foreignName, attributes.Anemo, foreignBonus)
	}
}
