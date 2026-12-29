package beidou

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	c4Key          = "beidou-c4"
	c6Key          = "beidouc6"
	c6CryoKey      = "beidou-c6-cryo"
	c6EMKey        = "beidou-c6-em"
	c6ActiveKey    = "beidou-c6-active"
	c6TickInterval = 30
	c6ShredDur     = 90
)

// Upon being attacked, Beidou's Normal Attacks gain an additional instance of 20% Electro DMG for 10s.
func (c *char) c4Init() {
	c.Core.Events.Subscribe(event.OnPlayerHPDrain, func(args ...any) {
		di := args[0].(*info.DrainInfo)
		if !di.External {
			return
		}
		if c.Core.Player.Active() != c.Index() {
			return
		}
		c.AddStatus(c4Key, 10*60, true)
		c.Core.Log.NewEvent("c4 triggered on damage", glog.LogCharacterEvent, c.Index()).
			Write("expiry", c.StatusExpiry(c4Key))
	}, c4Key)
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

// Radiance: Stellar-Conduct: The Elemental Mastery of the current active character is increased by
// 200 while Stormbreaker is active.
//
// Assumption: the EM starts with the first C6 tick, like the RES reductions, so the initial
// cast does not benefit.
func (c *char) c6Init() {
	if c.Base.Cons < 6 {
		return
	}

	if !c.revelation {
		return
	}

	m := make([]float64, attributes.EndStatType)
	m[attributes.EM] = 200
	for _, char := range c.Core.Player.Chars() {
		char.AddStatMod(character.StatMod{
			Base:         modifier.NewBase(c6EMKey, -1),
			AffectedStat: attributes.EM,
			Amount: func() []float64 {
				if c.Core.Player.Active() != char.Index() {
					return nil
				}
				if !c.StatusIsActive(c6ActiveKey) {
					return nil
				}
				if !c.isStellarRadiance() {
					return nil
				}
				return m
			},
		})
	}
}

// While Stormbreaker is active, nearby opponents' Electro RES is reduced by 15%.
// Radiance: Stellar-Conduct: The Cryo RES of nearby opponents is decreased by 15% while Stormbreaker
// is active.
func (c *char) c6OnBurst(dur int) {
	if c.Base.Cons < 6 {
		return
	}

	// C6 starts with its first tick, after the initial hit, and ends with Stormbreaker
	if c.revelation {
		c.Core.Tasks.Add(func() {
			c.AddStatus(c6ActiveKey, dur-c6TickInterval, false)
		}, c6TickInterval)
	}

	// apply after hitmark
	for i := c6TickInterval; i <= dur; i += c6TickInterval {
		c.Core.Tasks.Add(func() {
			radiance := c.isStellarRadiance()
			enemies := c.Core.Combat.EnemiesWithinArea(combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 5), nil)
			for _, v := range enemies {
				v.AddResistMod(info.ResistMod{
					Base:  modifier.NewBaseWithHitlag(c6Key, c6ShredDur),
					Ele:   attributes.Electro,
					Value: -0.15,
				})
				if !radiance {
					continue
				}
				// assumed to have the same area and linger as the Electro RES reduction
				v.AddResistMod(info.ResistMod{
					Base:  modifier.NewBaseWithHitlag(c6CryoKey, c6ShredDur),
					Ele:   attributes.Cryo,
					Value: -0.15,
				})
			}
		}, i)
	}
}
