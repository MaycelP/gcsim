package valeriy

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/enemy"
)

// C1: charge.go, skill.go. C2: skill.go. C4: addMomentum, A1 cap. C6: Mortar and
// shells +100% DMG; enemies hit take +10% Electro CRIT Rate for 7s, and Electro
// Stellar-Conduct reaction DMG gets +40% CRIT DMG.

const (
	c6MarkKey = "valeriy-c6-mark"
	c6MarkDur = 7 * 60
	c6CR      = 0.10
	c6CD      = 0.40
)

func (c *char) c6CB(a info.AttackCB) {
	if c.Base.Cons < 6 {
		return
	}
	e, ok := a.Target.(*enemy.Enemy)
	if !ok {
		return
	}
	e.AddStatus(c6MarkKey, c6MarkDur, true)
}

func (c *char) c6Init() {
	if c.Base.Cons < 6 {
		return
	}
	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		e, ok := args[0].(*enemy.Enemy)
		if !ok || !e.StatusIsActive(c6MarkKey) {
			return
		}
		atk := args[1].(*info.AttackEvent)
		if atk.Info.Element != attributes.Electro {
			return
		}
		atk.Snapshot.Stats[attributes.CR] += c6CR
		if atk.Info.AttackTag == attacks.AttackTagDirectStellarConduct {
			atk.Snapshot.Stats[attributes.CD] += c6CD
		}
	}, "valeriy-c6-crit")
}
