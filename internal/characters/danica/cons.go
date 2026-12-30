package danica

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	c1Energy = 20.0
	c1ICD    = 14 * 60
	c1ICDKey = "danica-c1-icd"

	chorusStacks = 10
	chorusATK    = 0.8
	chorusSelf   = 5.0
	chorusSelfN  = 2
	edictDur     = 6 * 60
	edictMult    = 1.5

	c4Energy = 3.0
	c4ICD    = 3.5 * 60
	c4ICDKey = "danica-c4-icd"

	c6Elevation  = 0.15
	c6GuardPer   = 1000.0
	c6GuardBonus = 0.10
	c6GuardCap   = 0.40
	c6CombatPer  = 500.0
	c6CombatCR   = 0.025
	c6CombatCD   = 0.25
	c6CombatCRCp = 0.10
	c6CombatCDCp = 1.0
	c6GuardKey   = "danica-c6-guardian"
)

// C1: Danica regenerates 20 Elemental Energy when she uses the special Elemental Skill Will to
// Purge or Will to Protect. This effect can be triggered once every 14s.
func (c *char) c1OnE2() {
	if c.Base.Cons < 1 {
		return
	}
	if c.StatusIsActive(c1ICDKey) {
		return
	}
	c.AddStatus(c1ICDKey, c1ICD, false)
	c.AddEnergy("danica-c1", c1Energy)
}

// C2: Danica also grants 10 stacks of Raise a Chorus to all nearby party members when she summons
// Storm Anchor. Resetting Storm Anchor's duration or using Will to Purge by holding the Normal
// Attack button resets the number of stacks held by all nearby party members.
func (c *char) resetChorus() {
	if c.Base.Cons < 2 {
		return
	}
	for i := range c.chorus {
		c.chorus[i] = chorusStacks
	}
}

// C2: Characters with Raise a Chorus consume 1 stack when dealing Stellar-Conduct reaction DMG,
// increasing that DMG by 80% of Danica's ATK. Danica can consume up to 2 stacks when she deals
// Stellar-Conduct reaction DMG in Maid: Cleaner form, increasing that DMG by 500% of her ATK.
// 500% is read as the total for 2 stacks; with 1 left in Cleaner form nothing is added. A stack is
// spent per enemy hit.
func (c *char) c2Init() {
	if c.Base.Cons < 2 {
		return
	}
	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.AttackTag != attacks.AttackTagDirectStellarConduct {
			return
		}
		idx := atk.Info.ActorIndex
		if idx < 0 || idx >= len(c.chorus) || c.chorus[idx] == 0 {
			return
		}
		used := 1
		add := chorusATK * c.TotalAtk()
		if idx == c.Index() && c.form == formCombat {
			if c.chorus[idx] < chorusSelfN {
				return
			}
			used = chorusSelfN
			add = chorusSelf * c.TotalAtk()
		}
		c.chorus[idx] -= used
		atk.Info.FlatDmg += add
		if c.Core.Flags.LogDebug {
			c.Core.Log.NewEvent("danica raise a chorus", glog.LogCharacterEvent, c.Index()).
				Write("actor", idx).
				Write("used", used).
				Write("add", add)
		}
	}, "danica-c2-chorus")
}

// C2: Danica can immediately use Will to Protect when she enters combat. Here: on the first switch
// to her in the fight, even with the Anchor already out.
func (c *char) c2EntryArmed() bool {
	return c.Base.Cons >= 2 && !c.c2EntryUsed
}

// C2: Danica gains Cleansing Edict for 6s after using Will to Protect in this way. Cleansing Edict
// is removed when Danica leaves the field.
func (c *char) edictLive() bool {
	return c.Base.Cons >= 2 && c.Core.F < c.edictUntil && c.Core.Player.Active() == c.Index()
}

// C2: holding Normal Attack during Cleansing Edict uses Will to Purge at 150% of its DMG.
// It is a Skill use, but the player package sees an attack action, so OnSkill and the Normal Attack
// reset are done here.
func (c *char) edictPurge() action.Info {
	c.edictUntil = 0
	c.ResetNormalCounter()
	c.Core.Log.NewEvent("danica will to purge by cleansing edict (c2)", glog.LogCharacterEvent, c.Index())
	c.Core.Events.Emit(event.OnSkill)
	c.resetChorus()
	return c.onFieldE2(edictMult)
}

// C4: Other nearby party members regenerate 3 Elemental Energy when the active character
// protected by Royal Aegis deals Stellar-Conduct reaction DMG to an opponent. This effect can be
// triggered once every 3.5s.
func (c *char) c4Init() {
	if c.Base.Cons < 4 {
		return
	}
	c.Core.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.AttackTag != attacks.AttackTagDirectStellarConduct {
			return
		}
		active := c.Core.Player.Active()
		if atk.Info.ActorIndex != active || !c.shieldProtectsActive() || c.StatusIsActive(c4ICDKey) {
			return
		}
		c.AddStatus(c4ICDKey, c4ICD, false)
		for _, ch := range c.Core.Player.Chars() {
			if ch.Index() != active {
				ch.AddEnergy("danica-c4", c4Energy)
			}
		}
	}, "danica-c4-energy")
}

// C4: Danica also creates a Royal Aegis when she enters Maid: Cleaner form. This shield lasts until
// she leaves this form or leaves the field.
func (c *char) c4OnCombatEntry() {
	if c.Base.Cons < 4 {
		return
	}
	c.endShield()
	c.genShield(0)
	c.c4Aegis = true
}

// C6: Stellar-Conduct DMG is elevated by 15% while the Storm Anchor is present. Royal Guard: the
// active character's Stellar-Conduct DMG +10% per 1000 of Danica's ATK, up to 40%. Cleaner: Will to
// Purge +2.5% CRIT Rate and +25% CRIT DMG per 500 of her ATK, up to 10% and 100%.
// ATK is read continuously, not in whole steps (unverified).
func (c *char) c6Init() {
	if c.Base.Cons < 6 {
		return
	}
	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.AttackTag != attacks.AttackTagDirectStellarConduct || !c.anchorLive() {
			return
		}
		atk.Info.Elevation += c6Elevation
		if atk.Info.ActorIndex == c.Index() && atk.Info.Abil == onFieldAbil+stellarText && c.form == formCombat {
			steps := c.TotalAtk() / c6CombatPer
			atk.Snapshot.Stats[attributes.CR] += min(steps*c6CombatCR, c6CombatCRCp)
			atk.Snapshot.Stats[attributes.CD] += min(steps*c6CombatCD, c6CombatCDCp)
		}
	}, "danica-c6-elevation")

	for _, ch := range c.Core.Player.Chars() {
		idx := ch.Index()
		ch.AddReactBonusMod(character.ReactBonusMod{
			Base: modifier.NewBase(c6GuardKey, -1),
			Amount: func(ai info.AttackInfo) float64 {
				if ai.AttackTag != attacks.AttackTagDirectStellarConduct {
					return 0
				}
				if c.form != formGuardian || c.Core.Player.Active() != idx {
					return 0
				}
				return min(c.TotalAtk()/c6GuardPer*c6GuardBonus, c6GuardCap)
			},
		})
	}
}
