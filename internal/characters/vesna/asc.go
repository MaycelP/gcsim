package vesna

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/core/stacks"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

// A1: each Windborne Sword and burst gives a Disciplinary Action stack (20 s
// each, max 6). Spirit Blades deal (100% + 10% x stacks) of their damage.
// Stacks clear on the tap skill and on leaving the field.
func (c *char) a1Gain(src string) {
	if c.Base.Ascension < 1 {
		return
	}
	c.a1.Add(a1Duration * 60)
	c.Core.Log.NewEvent("vesna a1 stack gained", glog.LogCharacterEvent, c.Index()).
		Write("source", src).
		Write("stacks", c.a1.Count())
}

func (c *char) a1Mult() float64 {
	return 1 + a1PerStack*float64(c.a1.Count())
}

func (c *char) a1Clear(src string) {
	prev := c.a1.Count()
	c.a1 = stacks.NewMultipleRefreshNoRemove(a1MaxStacks, c.QueueCharTask, &c.Core.F)
	if prev > 0 {
		c.Core.Log.NewEvent("vesna a1 stacks cleared", glog.LogCharacterEvent, c.Index()).
			Write("source", src).
			Write("cleared", prev)
	}
}

const (
	a4AtkKey   = "vesna-a4-atk"
	a4EMKey    = "vesna-a4-em"
	a4CountCap = 5
)

// A4: in Radiance: Stellar Swirl, +6% ATK per Cryo or Anemo party member and
// +25 EM per member of any other element (each count max 5); x3 at C4.
// Vesna counts herself as Anemo (not confirmed).
func (c *char) a4Init() {
	if c.Base.Ascension < 4 {
		return
	}

	nIceWind, nOther := 0, 0
	for _, char := range c.Core.Player.Chars() {
		switch char.Base.Element {
		case attributes.Cryo, attributes.Anemo:
			nIceWind++
		default:
			nOther++
		}
	}
	nIceWind = min(nIceWind, a4CountCap)
	nOther = min(nOther, a4CountCap)

	mult := 1.0
	if c.Base.Cons >= 4 {
		mult += c4A4Multiplier
	}

	if nIceWind > 0 {
		atk := make([]float64, attributes.EndStatType)
		atk[attributes.ATKP] = a4AtkPerCryoAnemo * float64(nIceWind) * mult
		c.AddStatMod(character.StatMod{
			Base:         modifier.NewBase(a4AtkKey, -1),
			AffectedStat: attributes.ATKP,
			Amount: func() []float64 {
				if !c.radiant() {
					return nil
				}
				return atk
			},
		})
	}
	if nOther > 0 {
		em := make([]float64, attributes.EndStatType)
		em[attributes.EM] = a4EMPerOther * float64(nOther) * mult
		c.AddStatMod(character.StatMod{
			Base:         modifier.NewBase(a4EMKey, -1),
			AffectedStat: attributes.EM,
			Amount: func() []float64 {
				if !c.radiant() {
					return nil
				}
				return em
			},
		})
	}
}
