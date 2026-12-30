package yunjin

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	c2Key = "yunjin-c2"
	c6Key = "yunjin-c6"
)

// After Cliffbreaker's Banner is unleashed, all nearby party members' Normal Attack DMG is increased by 15% for 12s.
func (c *char) c2() {
	if c.Base.Cons < 2 {
		return
	}
	m := make([]float64, attributes.EndStatType)
	m[attributes.DmgP] = .15
	for _, char := range c.Core.Player.Chars() {
		char.AddAttackMod(character.AttackMod{
			Base: modifier.NewBaseWithHitlag(c2Key, 12*60),
			Amount: func(ae *info.AttackEvent, _ info.Target) []float64 {
				if ae.Info.AttackTag == attacks.AttackTagNormal {
					return m
				}
				return nil
			},
		})
	}
}

func (c *char) deleteC2() {
	if c.Base.Cons < 2 {
		return
	}
	for _, char := range c.Core.Player.Chars() {
		char.DeleteStatus(c2Key)
	}
}

// When Yun Jin triggers Crystallize or Lunar-Crystallize reactions, her DEF is increased by 20% for 12s.
func (c *char) c4() {
	if c.Base.Cons < 4 {
		return
	}
	c.c4bonus = make([]float64, attributes.EndStatType)
	c.c4bonus[attributes.DEFP] = .2
	charModFunc := func(args ...any) {
		if _, ok := args[0].(*enemy.Enemy); !ok {
			return
		}

		ae := args[1].(*info.AttackEvent)
		if ae.Info.ActorIndex != c.Index() {
			return
		}

		c.AddStatMod(character.StatMod{
			Base:         modifier.NewBaseWithHitlag("yunjin-c4", 12*60),
			AffectedStat: attributes.DEFP,
			Amount: func() []float64 {
				return c.c4bonus
			},
		})
	}
	c.Core.Events.Subscribe(event.OnCrystallizeCryo, charModFunc, "yunjin-c4")
	c.Core.Events.Subscribe(event.OnCrystallizeElectro, charModFunc, "yunjin-c4")
	c.Core.Events.Subscribe(event.OnCrystallizePyro, charModFunc, "yunjin-c4")
	c.Core.Events.Subscribe(event.OnCrystallizeHydro, charModFunc, "yunjin-c4")
	c.Core.Events.Subscribe(event.OnLunarCrystallize, charModFunc, "yunjin-c4")
}

// c6Init tracks whether the action is a Normal Attack. Characters read ATK SPD while the player
// state is still the previous action's; the action events are emitted right before that.
func (c *char) c6Init() {
	if c.Base.Cons < 6 {
		return
	}
	c.c6bonus = make([]float64, attributes.EndStatType)
	c.c6bonus[attributes.AtkSpd] = .12

	c.Core.Events.Subscribe(event.OnAttack, func(...any) {
		c.c6NormalAttack = true
	}, "yunjin-c6-on-attack")
	notNormal := func(...any) {
		c.c6NormalAttack = false
	}
	c.Core.Events.Subscribe(event.OnChargeAttack, notNormal, "yunjin-c6-on-charge")
	c.Core.Events.Subscribe(event.OnAimShoot, notNormal, "yunjin-c6-on-aim")
	c.Core.Events.Subscribe(event.OnPlunge, notNormal, "yunjin-c6-on-plunge")
	c.Core.Events.Subscribe(event.OnSkill, notNormal, "yunjin-c6-on-skill")
	c.Core.Events.Subscribe(event.OnBurst, notNormal, "yunjin-c6-on-burst")
	c.Core.Events.Subscribe(event.OnDash, notNormal, "yunjin-c6-on-dash")
}

// Characters under the effects of the Flying Cloud Flag Formation have their Normal ATK SPD increased by 12%.
func (c *char) c6() {
	if c.Base.Cons < 6 {
		return
	}
	for _, char := range c.Core.Player.Chars() {
		this := char
		this.AddStatMod(character.StatMod{
			Base:         modifier.NewBaseWithHitlag(c6Key, 12*60),
			AffectedStat: attributes.AtkSpd,
			Amount: func() []float64 {
				// TODO: i assume this buff should go away if stacks are gone?
				if this.Tags[burstBuffKey] == 0 {
					return nil
				}
				// Normal ATK SPD only
				if !c.c6NormalAttack {
					return nil
				}
				return c.c6bonus
			},
		})
	}
}

func (c *char) deleteC6() {
	if c.Base.Cons < 6 {
		return
	}
	for _, char := range c.Core.Player.Chars() {
		char.DeleteStatus(c6Key)
	}
}
