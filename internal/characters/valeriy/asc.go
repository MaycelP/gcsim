package valeriy

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const (
	a1Gain = 5
	a1Max  = 80 // per Burst, before C4's +30%
)

// a1Init: while the shells fall, each enemy hit by another active party
// member's Electro attack gives 5 Impact Momentum, up to 80 per Burst.
func (c *char) a1Init() {
	if c.Base.Ascension < 1 {
		return
	}
	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if c.Core.F < c.a1From || c.Core.F >= c.a1Until {
			return
		}
		if atk.Info.Element != attributes.Electro {
			return
		}
		if atk.Info.ActorIndex != c.Core.Player.Active() || atk.Info.ActorIndex == c.Index() {
			return
		}
		// reaction damage is not an attack
		if atk.Info.AttackTag.IsReaction() && !atk.Info.AttackTag.IsDirect() {
			return
		}
		if c.a1Gained >= a1Max {
			return
		}
		c.a1Gained += a1Gain
		c.addMomentum(a1Gain)
	}, "valeriy-a1")
}
