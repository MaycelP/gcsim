package mitya

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	a1EMPerBeacon = 30
	a4CR          = 0.05
	a4StackDur    = 15 * 60
	a4MaxStacks   = 4
	a4Key         = "mitya-a4-cr"
)

// Steady State: All nearby party members gain 30 Elemental Mastery for each Gradient Beacon
// Mitya has.
// Overloaded: After nearby party members trigger Stellar-Conduct reactions, instead obtain 1
// Gradient Beacon every 1.5s for 6s (stellarTrigger).
func (c *char) a1Init() {
	if c.Base.Ascension < 1 {
		return
	}
	for _, ch := range c.Core.Player.Chars() {
		m := make([]float64, attributes.EndStatType)
		ch.AddStatMod(character.StatMod{
			Base:         modifier.NewBase("mitya-a1-em", -1),
			AffectedStat: attributes.EM,
			Amount: func() []float64 {
				if c.coreNow() != coreSteady {
					return nil
				}
				n := c.beaconCount()
				if n == 0 {
					return nil
				}
				m[attributes.EM] = float64(a1EMPerBeacon * n)
				return m
			},
		})
	}
}

// The duration of Gradient Beacons is increased to 10s. Additionally, Mitya's CRIT Rate
// increases by 5% for 15s after creating a Gradient Beacon. This effect can stack up to 4
// times.
//
// The stacks share one duration, which every new stack restarts.
func (c *char) a4Stack() {
	if !c.StatModIsActive(a4Key) {
		c.a4Stacks = 0
	}
	c.a4Stacks = min(c.a4Stacks+1, a4MaxStacks)
	c.a4Buff[attributes.CR] = a4CR * float64(c.a4Stacks)
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBaseWithHitlag(a4Key, a4StackDur),
		AffectedStat: attributes.CR,
		Amount: func() []float64 {
			return c.a4Buff
		},
	})
}

// onBeaconCreated runs for every Beacon created, also one at the cap.
func (c *char) onBeaconCreated() {
	if c.Base.Ascension >= 4 {
		c.a4Stack()
	}
	c.c1Energy()
}
