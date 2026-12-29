package kachina

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

// A4 (20% of her DEF added to Turbo Twirly's slams) is in slamInfo
// (twirly.go).

const a1Key = "kachina-a1"

// A1: after a party member triggers a Nightsoul Burst, Kachina's own Geo DMG
// Bonus +20% for 12 s.
func (c *char) a1Init() {
	if c.Base.Ascension < 1 {
		return
	}
	c.a1Buff = make([]float64, attributes.EndStatType)
	c.a1Buff[attributes.GeoP] = a1Geo
	c.Core.Events.Subscribe(event.OnNightsoulBurst, func(args ...any) {
		c.AddStatMod(character.StatMod{
			Base:         modifier.NewBaseWithHitlag(a1Key, a1Dur*60),
			AffectedStat: attributes.GeoP,
			Amount: func() []float64 {
				return c.a1Buff
			},
		})
	}, a1Key)
}
