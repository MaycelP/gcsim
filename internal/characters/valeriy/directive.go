package valeriy

import (
	"slices"

	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/reactable"
)

// Offensive Directive: 15 stacks for 18s after the Mortar. Each enemy hit by the
// active character's Electro attack (Valeriy included) takes 1 stack and adds
// Valeriy's ATK x (talent + A4 per point consumed). Counts Normal, Charged,
// Plunging, Skill and Burst hits; in Radiance, every direct Stellar-Conduct hit.
// Unknown: where the bonus enters a Stellar-Conduct hit. Here it is unscaled
// FlatDmg; if the game scales it like base damage, this is too low.
// TODO: direct Lunar-Charged hits out of Radiance never consume a stack
// (unknown whether they should).

var directTypes = []attacks.AttackTag{
	attacks.AttackTagNormal,
	attacks.AttackTagExtra,
	attacks.AttackTagPlunge,
	attacks.AttackTagElementalArt,
	attacks.AttackTagElementalArtHold,
	attacks.AttackTagElementalBurst,
}

const (
	a4Radiance = 0.009
	a4Plain    = 0.003
)

func (c *char) odLive() int {
	if c.Core.F >= c.odExpiry {
		return 0
	}
	return c.odStacks
}

func (c *char) grantDirective() {
	c.odStacks = odStacksMax
	c.odExpiry = c.Core.F + odDuration
	c.Core.Log.NewEvent("valeriy offensive directive", glog.LogCharacterEvent, c.Index()).
		Write("stacks", c.odStacks).
		Write("spent", c.odSpent).
		Write("expiry", c.odExpiry)
}

// radiance reports whether Valeriy is in Radiance: Stellar-Conduct.
func (c *char) radiance() bool {
	return c.StatusIsActive(reactable.PolestarFieldKey)
}

func (c *char) odQualifies(atk *info.AttackEvent, radiance bool) bool {
	if atk.Info.ActorIndex != c.Core.Player.Active() {
		return false
	}
	if atk.Info.Element != attributes.Electro {
		return false
	}
	if radiance {
		return atk.Info.AttackTag == attacks.AttackTagDirectStellarConduct
	}
	return slices.Contains(directTypes, atk.Info.AttackTag)
}

// odValue is the damage one stack adds.
func (c *char) odValue(radiance bool) float64 {
	lvl := c.TalentLvlAttack()
	row, perPoint := odElectro[lvl], a4Plain
	if radiance {
		row, perPoint = odSC[lvl], a4Radiance
	}
	if c.Base.Ascension < 4 {
		perPoint = 0
	}
	return c.TotalAtk() * (row + perPoint*c.odSpent)
}

func (c *char) directiveInit() {
	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if c.odLive() == 0 {
			return
		}
		radiance := c.radiance()
		if !c.odQualifies(atk, radiance) {
			return
		}
		amt := c.odValue(radiance)
		c.odStacks--
		atk.Info.FlatDmg += amt

		c.Core.Log.NewEvent("valeriy offensive directive adds damage", glog.LogPreDamageMod, atk.Info.ActorIndex).
			Write("amount", amt).
			Write("radiance", radiance).
			Write("stacks_left", c.odStacks)
	}, "valeriy-offensive-directive")
}
