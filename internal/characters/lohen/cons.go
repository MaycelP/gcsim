package lohen

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	evilsbaneKey  = "lohen-evilsbane-blade"
	evilsbaneAbil = "Evilsbane Blade"
	c2CDKey       = "lohen-c2-icd"
	c2EMKey       = "lohen-c2-em"
	c4Key         = "lohen-c4"
	c6CDKey       = "lohen-c6-icd"
)

// C1 is in NewChar; C3 and C5 use SkillCon and BurstCon.

// c2Arm: an Etched's 4th hit or the burst state's end, in Masterstroke, gives
// Evilsbane Blade.
func (c *char) c2Arm() {
	if c.Base.Cons < 2 || !c.inMode() || c.StatusIsActive(c2CDKey) {
		return
	}
	c.AddStatus(c2CDKey, c2CD*60, true)
	c.AddStatus(evilsbaneKey, c2CD*60, true)
	c.Core.Log.NewEvent("lohen c2 evilsbane blade gained", glog.LogCharacterEvent, c.Index())
}

// c2CB spends Evilsbane Blade on a Masterstroke Normal / Charged Attack hit: a
// Cryo hit and EM for every OTHER party member.
func (c *char) c2CB(a info.AttackCB) {
	if a.Target.Type() != info.TargettableEnemy || !c.inMode() {
		return
	}
	if !c.StatusIsActive(evilsbaneKey) {
		return
	}
	c.DeleteStatus(evilsbaneKey)

	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       evilsbaneAbil,
		AttackTag:  attacks.AttackTagNone,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       c2Mult,
	}
	ap := combat.NewBoxHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 1.3}, 5.5, 5.5)
	c.Core.QueueAttack(ai, ap, 0, 0)

	m := make([]float64, attributes.EndStatType)
	m[attributes.EM] = c2EM
	for _, ch := range c.Core.Player.Chars() {
		if ch.Index() == c.Index() {
			continue
		}
		ch.AddStatMod(character.StatMod{
			Base:         modifier.NewBase(c2EMKey, c2Dur*60),
			AffectedStat: attributes.EM,
			Amount:       func() []float64 { return m },
		})
	}
}

// c4OnModeEnter restores Energy on entering Masterstroke or, at full Energy, at
// the gadget spawn of a burst within the window. So a burst pressed very late in
// the window gives nothing (estimated burst length; see config.yml).
func (c *char) c4OnModeEnter() {
	if c.Base.Cons < 4 {
		return
	}
	if c.Energy < c.EnergyMax {
		c.AddEnergy("lohen-c4", c4Energy)
		return
	}
	c.AddStatus(c4Key, c4Dur*60, true)
}

func (c *char) c4OnBurstGadget() {
	if c.Base.Cons < 4 || !c.StatusIsActive(c4Key) {
		return
	}
	c.DeleteStatus(c4Key)
	c.AddEnergy("lohen-c4", c4Energy)
}

// c6FreeWill: with C6 off CD in Masterstroke, Will to Win is not consumed.
func (c *char) c6FreeWill() bool {
	return c.Base.Cons >= 6 && !c.StatusIsActive(c6CDKey) && c.inMode()
}

// c6Refill: with Etched uses left, maxes Joy, marks the next Etched and starts
// the CD.
func (c *char) c6Refill() {
	if !c.c6FreeWill() || c.etchedUsed >= c.etchedMax {
		return
	}
	c.joy = joyMax
	c.c6Mark = true
	c.AddStatus(c6CDKey, c6CD*60, true)
	c.Core.Log.NewEvent("lohen c6 joy maxed", glog.LogCharacterEvent, c.Index())
}

// c6OnRaidStart: the marked Etched extends Masterstroke.
func (c *char) c6OnRaidStart() {
	if !c.c6Mark {
		return
	}
	c.c6Mark = false
	c.extendMode(c6Extend, "c6")
}

// c6Crit reports whether C6's CRIT DMG applies. It is decided at the press and
// kept for every hit, even if Masterstroke ends first. Unknown whether the game
// clears it when Masterstroke ends mid-Etched (see config.yml).
func (c *char) c6Crit() bool {
	return c.Base.Cons >= 6 && c.inMode()
}

// addC6CritDmg adds C6's CRIT DMG to a hit's snapshot.
func addC6CritDmg(snap *info.Snapshot, c6 bool) {
	if !c6 {
		return
	}
	snap.Stats[attributes.CD] += c6CritDmg
}
