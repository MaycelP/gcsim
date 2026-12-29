package anastasya

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
	"github.com/genshinsim/gcsim/pkg/reactable"
)

const (
	accoladeCD   = 0.12
	accoladeDur  = 20 * 60
	a1ShareDelay = 8 * 60
	a4SwirlBase  = 0.10

	a1Key           = "anastasya-accolades"
	a4Key           = "anastasya-a4"
	stellarBonusKey = "anastasya-stellar-bonus"
)

type radianceState int

const (
	radianceNone radianceState = iota
	radianceStellarConduct
	radianceStellarSwirl
)

// Anastasya will be in the Radiance: Stellar-Conduct state while within a Polestar Field, and in the
// Radiance: Stellar Swirl state for 8s after a party member triggers a Stellar Swirl reaction
// nearby. Stellar-Conduct is checked first.
func (c *char) getRadiance() radianceState {
	if c.StatusIsActive(reactable.PolestarFieldKey) {
		return radianceStellarConduct
	}
	if c.StatusIsActive(reactable.RadianceSwirlKey) {
		return radianceStellarSwirl
	}
	return radianceNone
}

func (c *char) stellarBaseBonus() float64 {
	return min(c.TotalAtk()/100*0.007, 0.14)
}

// Party Superconduct/Cryo Swirl become Stellar-Conduct/Stellar Swirl, and their base DMG rises
// by 0.7% per 100 ATK she has, up to 14%.
// TODO: stacking with Odette's, Sandrone's or the Cryo Traveler's bonus unknown; it adds.
func (c *char) stellarInit() {
	c.Core.Flags.Custom[reactable.StellarConductEnableKey] = 1
	c.Core.Flags.Custom[reactable.StellarSwirlEnableKey] = 1

	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if !atk.Info.AttackTag.IsStellarDirect() {
			return
		}
		bonus := c.stellarBaseBonus()
		if c.Core.Flags.LogDebug {
			c.Core.Log.NewEvent("anastasya adding stellar base damage", glog.LogCharacterEvent, c.Index()).
				Write("bonus", bonus)
		}
		atk.Info.BaseDmgBonus += bonus
	}, stellarBonusKey)

	c.Core.Events.Subscribe(event.OnSpecialReactionContrib, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if !atk.Info.AttackTag.IsStellarReact() {
			return
		}
		bonus := c.stellarBaseBonus()
		if c.Core.Flags.LogDebug {
			c.Core.Log.NewEvent("anastasya adding stellar base damage", glog.LogCharacterEvent, c.Index()).
				Write("bonus", bonus)
		}
		atk.Info.BaseDmgBonus += bonus
	}, stellarBonusKey+"-reaction")
}

// A1: All party members gain Accolades for 20s after Anastasya uses her Elemental Skill, increasing
// their CRIT DMG by 12%. When a party member is Sealed, their Accolades are temporarily divided
// equally among party members who are not Sealed until 8s after that character's Sealed state ends.
func (c *char) a1OnSkill() {
	if c.Base.Ascension < 1 {
		return
	}
	c.accoladeUntil = c.Core.F + accoladeDur
}

// accolades is how many Accolades member idx holds now, counting sharing and C1.
func (c *char) accolades(idx int) float64 {
	if c.Base.Ascension < 1 || c.Core.F >= c.accoladeUntil {
		return 0
	}
	n := len(c.Core.Player.Chars())
	selfOut := c.selfSealed() || c.Core.F < c.selfShareUntil
	othersOut := c.othersSealed() || c.Core.F < c.othersShareUntil
	c1 := c.Base.Cons >= 1
	switch {
	case othersOut:
		if idx == c.Index() {
			return float64(n)
		}
		if c1 {
			return 1 // C1: sharing does not dispel the sharer's own
		}
		return 0
	case selfOut:
		if idx == c.Index() {
			if c1 {
				return 1
			}
			return 0
		}
		share := 1.0 / float64(n-1)
		if c1 && c.selfSealed() {
			// C1: while she is Sealed, her share counts 300%
			return 1 + 3*share
		}
		return 1 + share
	default:
		return 1
	}
}

func (c *char) a1Init() {
	if c.Base.Ascension < 1 {
		return
	}
	for _, char := range c.Core.Player.Chars() {
		idx := char.Index()
		m := make([]float64, attributes.EndStatType)
		char.AddStatMod(character.StatMod{
			Base:         modifier.NewBase(a1Key+"-cd", -1),
			AffectedStat: attributes.CD,
			Amount: func() []float64 {
				n := c.accolades(idx)
				if n <= 0 {
					return nil
				}
				m[attributes.CD] = accoladeCD * n * c.c4Mult()
				return m
			},
		})
		if c.Base.Cons >= 1 {
			c.c1Init(char)
		}
	}
}

// A4: While Anastasya is in the party, Stellar Glimmer reactions triggered by any party member gain
// the following effects:
//   - Stellar-Conduct: The Polestar Field will be further enhanced each time it grants a buff, and
//     creating a Starlight Prism will cause the Field to generate a buff instantly;
//   - Stellar Swirl: Newly created Stellar Vortices and Drifting Vortices are also immediately
//     raised to Level 2. This level increase can trigger once every 1s. Stellar Swirl's base
//     reaction multiplier is increased by 10%.
func (c *char) a4Init() {
	if c.Base.Ascension < 4 {
		return
	}
	// The instant buff is already granted when a Field is created.
	// TODO: in game that grant is 1 stack; here it is the recorded stacks + 1
	c.Core.Flags.Custom[reactable.PolestarFieldExtraStacksKey] = 1
	c.Core.Flags.Custom[reactable.StellarVortexLevel2Key] = 1

	// TODO: "base reaction multiplier +10%" is added to the base DMG bonus, direct hits too
	c.Core.Events.Subscribe(event.OnSpecialReactionContrib, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.AttackTag != attacks.AttackTagReactionStellarSwirl {
			return
		}
		atk.Info.BaseDmgBonus += a4SwirlBase
	}, a4Key+"-reaction")
	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.AttackTag != attacks.AttackTagDirectStellarSwirl {
			return
		}
		atk.Info.BaseDmgBonus += a4SwirlBase
	}, a4Key)
}
