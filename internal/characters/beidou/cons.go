package beidou

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const c4Key = "beidou-c4"

// Upon being attacked, Beidou's Normal Attacks gain an additional instance of 20% Electro DMG for 10s.
func (c *char) c4Init() {
	// she only has to be attacked: a hit that her shield absorbs completely counts too
	c.Core.Events.Subscribe(event.OnPlayerHit, func(args ...any) {
		if args[0].(int) != c.Index() {
			return
		}
		c.c4Trigger("c4 triggered on hit")
	}, c4Key+"-hit")
	// sources that model a hit on the active character as an external HP drain
	c.Core.Events.Subscribe(event.OnPlayerHPDrain, func(args ...any) {
		di := args[0].(*info.DrainInfo)
		if !di.External {
			return
		}
		if c.Core.Player.Active() != c.Index() {
			return
		}
		c.c4Trigger("c4 triggered on damage")
	}, c4Key)
}

func (c *char) c4Trigger(msg string) {
	c.AddStatus(c4Key, 10*60, true)
	c.Core.Log.NewEvent(msg, glog.LogCharacterEvent, c.Index()).
		Write("expiry", c.StatusExpiry(c4Key))
}

// TODO: this should also be added to her CA
// Beidou's Normal Attacks gain an additional instance of 20% Electro DMG for 10s.
func (c *char) makeC4Callback() info.AttackCBFunc {
	if c.Base.Cons < 4 {
		return nil
	}
	return func(a info.AttackCB) {
		trg := a.Target
		if trg.Type() != info.TargettableEnemy {
			return
		}
		if !c.StatusIsActive(c4Key) {
			return
		}

		c.Core.Log.NewEvent("c4 proc'd on attack", glog.LogCharacterEvent, c.Index()).
			Write("char", c.Index())
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "Stunning Revenge (C4)",
			AttackTag:  attacks.AttackTagNone,
			ICDTag:     attacks.ICDTagElementalBurst,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Electro,
			Durability: 25,
			Mult:       0.2,
		}
		c.Core.QueueAttack(ai, combat.NewSingleTargetHit(trg.Key()), 0, 1)
	}
}
