package vesna

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/reactable"
)

const (
	// Stellar Jubilee has no talent row, so its values are written here.
	jubileePer100Atk = 0.007
	jubileeMax       = 0.14

	stellarBonusKey = "vesna-stellar-bonus"
)

func (c *char) radiant() bool {
	return c.StatusIsActive(reactable.RadianceSwirlKey)
}

func (c *char) jubileeBonus() float64 {
	return min(c.TotalAtk()/100.0*jubileePer100Atk, jubileeMax)
}

// When party members trigger Cryo Swirl, it becomes a Stellar Swirl, and its
// Base DMG is increased by 0.7% per 100 of Vesna's ATK, up to 14%. Unknown
// whether it stacks with Odette's identical passive (here it adds). Unlike
// Odette, Vesna does not enable Stellar-Conduct.
func (c *char) stellarInit() {
	c.Core.Flags.Custom[reactable.StellarSwirlEnableKey] = 1

	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.AttackTag != attacks.AttackTagDirectStellarSwirl {
			return
		}
		bonus := c.jubileeBonus()
		if c.Core.Flags.LogDebug {
			c.Core.Log.NewEvent("vesna adding stellar base damage", glog.LogCharacterEvent, c.Index()).Write("bonus", bonus)
		}
		atk.Info.BaseDmgBonus += bonus
	}, stellarBonusKey)

	c.Core.Events.Subscribe(event.OnSpecialReactionContrib, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.AttackTag != attacks.AttackTagReactionStellarSwirl {
			return
		}
		bonus := c.jubileeBonus()
		if c.Core.Flags.LogDebug {
			c.Core.Log.NewEvent("vesna adding stellar base damage", glog.LogCharacterEvent, c.Index()).Write("bonus", bonus)
		}
		atk.Info.BaseDmgBonus += bonus
	}, stellarBonusKey+"-reaction")
}
