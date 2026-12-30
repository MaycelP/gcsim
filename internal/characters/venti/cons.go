package venti

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	c1HexICDKey = "venti-c1-hexerei-icd"
	c2BreezeKey = "venti-c2-wherever-a-breeze-blows"
	c4HexKey    = "venti-c4-hexerei"
	c6HexKey    = "venti-c6-hexerei-cd"
)

// C1:
// Fires 2 additional arrows per Aimed Shot, each dealing 33% of the original arrow's DMG.
func (c *char) c1(ai info.AttackInfo, hitmark, travel int) {
	ai.Abil += " (C1)"
	ai.Mult /= 3.0
	for range 2 {
		c.Core.QueueAttack(
			ai,
			combat.NewBoxHit(
				c.Core.Combat.Player(),
				c.Core.Combat.PrimaryTarget(),
				info.Point{Y: -0.5},
				0.1,
				1,
			),
			hitmark,
			hitmark+travel,
		)
	}
}

// C1 (Hexerei):
// Additionally, 2 extra arrows that track opponents will be fired per Windsunder Arrow, each
// dealing 20% of the original arrow's DMG. This effect can be triggered once every 0.25s.
//
// Assumed: the tracking arrows release with the Windsunder Arrow, copy its attack and ICD, hit
// only the primary target, and neither extend the Stormeye nor roll C2; the 0.25s is
// hitlag-affected.
func (c *char) c1Hex(ai info.AttackInfo, travel int) {
	if c.Base.Cons < 1 || !c.IsHexerei {
		return
	}
	if c.StatusIsActive(c1HexICDKey) {
		return
	}
	c.AddStatus(c1HexICDKey, 15, true)

	ai.Abil += " (C1)"
	ai.Mult *= 0.2
	for range 2 {
		c.Core.QueueAttack(
			ai,
			combat.NewSingleTargetHit(c.Core.Combat.PrimaryTarget().Key()),
			0,
			travel,
		)
	}
}

// C2:
// Skyward Sonnet decreases opponents' Anemo RES and Physical RES by 12% for 10s.
// Opponents launched by Skyward Sonnet suffer an additional 12% Anemo RES and Physical RES decrease while airborne.
// TODO: the airborne part isn't implemented
//
// C2 (Hexerei): Skyward Sonnet decreases opponents' Anemo RES and Physical RES by 24% for 10s
// (the upgraded text has no airborne part).
func (c *char) c2(a info.AttackCB) {
	if c.Base.Cons < 2 {
		return
	}
	e, ok := a.Target.(*enemy.Enemy)
	if !ok {
		return
	}

	shred := -0.12
	if c.IsHexerei {
		shred = -0.24
	}
	e.AddResistMod(info.ResistMod{
		Base:  modifier.NewBaseWithHitlag("venti-c2-anemo", 600),
		Ele:   attributes.Anemo,
		Value: shred,
	})
	e.AddResistMod(info.ResistMod{
		Base:  modifier.NewBaseWithHitlag("venti-c2-phys", 600),
		Ele:   attributes.Physical,
		Value: shred,
	})
}

// C2 (Hexerei):
// After unleashing Wind's Grand Ode, Venti gains the Wherever a Breeze Blows effect, and the
// cooldown of Skyward Sonnet is reset.
//
// Estimates: applied on the first frame of the cast; the 15s is hitlag-affected.
func (c *char) c2HexOnBurst() {
	if c.Base.Cons < 2 || !c.IsHexerei {
		return
	}
	c.AddStatus(c2BreezeKey, 15*60, true)
	c.ResetActionCooldown(action.ActionSkill)
}

// C2 (Hexerei):
// After a Windsunder Arrow hits an opponent, there is also a 25% chance for Venti to gain the
// Wherever a Breeze Blows effect.
//
// Assumption: rolled once per arrow, however many opponents it pierces.
func (c *char) c2HexArrowCB() info.AttackCBFunc {
	if c.Base.Cons < 2 || !c.IsHexerei {
		return nil
	}
	done := false
	return func(a info.AttackCB) {
		if a.Target.Type() != info.TargettableEnemy {
			return
		}
		if done {
			return
		}
		done = true
		if c.Core.Rand.Float64() < 0.25 {
			c.AddStatus(c2BreezeKey, 15*60, true)
		}
	}
}

// C2 (Hexerei): Wherever a Breeze Blows
// When pressing to unleash Skyward Sonnet, 300% of the original amount of DMG is dealt. This effect
// lasts for 15s and is removed after Venti presses to use Skyward Sonnet.
func (c *char) c2HexOnPress(ai *info.AttackInfo) {
	if !c.StatusIsActive(c2BreezeKey) {
		return
	}
	c.DeleteStatus(c2BreezeKey)
	ai.Mult *= 3
	c.Core.Log.NewEvent("venti c2: wherever a breeze blows consumed", glog.LogCharacterEvent, c.Index())
}

// C4:
// When Venti picks up an Elemental Orb or Particle, he receives a 25% Anemo DMG Bonus for 10s.
func (c *char) c4() {
	c.c4bonus = make([]float64, attributes.EndStatType)
	c.c4bonus[attributes.AnemoP] = 0.25
	c.Core.Events.Subscribe(event.OnParticleReceived, func(args ...any) {
		// only trigger if Venti catches the particle
		if c.Core.Player.Active() != c.Index() {
			return
		}
		// apply C4 to Venti
		c.AddStatMod(character.StatMod{
			Base:         modifier.NewBaseWithHitlag("venti-c4", 600),
			AffectedStat: attributes.AnemoP,
			Amount: func() []float64 {
				return c.c4bonus
			},
		})
	}, "venti-c4")
}

// C4 (Hexerei):
// After unleashing his Elemental Skill Skyward Sonnet or Elemental Burst Wind's Grand Ode, Venti and
// his own active party members gain a 25% Anemo DMG Bonus for 10s.
//
// Replaces the particle trigger. Venti has the bonus on and off the field. Assumed: on a swap
// it moves to the new active character, and the 10s runs on Venti's hitlag-affected timer.
func (c *char) c4Hex() {
	c.c4bonus = make([]float64, attributes.EndStatType)
	c.c4bonus[attributes.AnemoP] = 0.25
	for _, char := range c.Core.Player.Chars() {
		self := char.Index() == c.Index()
		char.AddStatMod(character.StatMod{
			Base:         modifier.NewBase(c4HexKey+"-buff", -1),
			AffectedStat: attributes.AnemoP,
			Amount: func() []float64 {
				if !c.StatusIsActive(c4HexKey) {
					return nil
				}
				if !self && c.Core.Player.Active() != char.Index() {
					return nil
				}
				return c.c4bonus
			},
		})
	}
}

// c4HexOnCast starts the 10s on the first frame of the cast (assumption), so that skill or
// burst benefits too.
func (c *char) c4HexOnCast() {
	if c.Base.Cons < 4 || !c.IsHexerei {
		return
	}
	c.AddStatus(c4HexKey, 10*60, true)
}

// C6:
// Targets who take DMG from Wind's Grand Ode have their Anemo RES decreased by 20%.
// If an Elemental Absorption occurred, then their RES towards the corresponding Element is also decreased by 20%.
func (c *char) c6(ele attributes.Element) func(a info.AttackCB) {
	return func(a info.AttackCB) {
		e, ok := a.Target.(*enemy.Enemy)
		if !ok {
			return
		}
		e.AddResistMod(info.ResistMod{
			Base:  modifier.NewBaseWithHitlag("venti-c6-"+ele.String(), 600),
			Ele:   ele,
			Value: -0.20,
		})
	}
}

// C6 (Hexerei):
// Additionally, the DMG Venti deals to these opponents (those whose RES Wind's Grand Ode decreased)
// will gain a CRIT DMG Bonus of 100%.
func (c *char) c6Hex() {
	c.c6HexBonus = make([]float64, attributes.EndStatType)
	c.c6HexBonus[attributes.CD] = 1
	resKeys := []string{"venti-c6-" + attributes.Anemo.String()}
	for _, ele := range []attributes.Element{attributes.Pyro, attributes.Hydro, attributes.Electro, attributes.Cryo} {
		resKeys = append(resKeys, "venti-c6-"+ele.String())
	}
	c.AddAttackMod(character.AttackMod{
		Base: modifier.NewBase(c6HexKey, -1),
		Amount: func(_ *info.AttackEvent, t info.Target) []float64 {
			e, ok := t.(*enemy.Enemy)
			if !ok {
				return nil
			}
			for _, k := range resKeys {
				if e.ResistModIsActive(k) {
					return c.c6HexBonus
				}
			}
			return nil
		},
	})
}
