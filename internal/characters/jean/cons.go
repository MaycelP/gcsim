package jean

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

// C1:
// Increases the pulling speed of Gale Blade after holding for more than 1s, and increases the DMG dealt by 40%.
func (c *char) c1(snap *info.Snapshot) {
	// add 40% dmg
	snap.Stats[attributes.DmgP] += .4
	c.Core.Log.NewEvent("jean c1 adding 40% dmg", glog.LogCharacterEvent, c.Index()).
		Write("final dmg%", snap.Stats[attributes.DmgP])
}

// C2:
// When Jean picks up an Elemental Orb/Particle, all party members have their Movement SPD and ATK SPD increased by 15% for 15s.
func (c *char) c2() {
	c.c2buff = make([]float64, attributes.EndStatType)
	c.c2buff[attributes.AtkSpd] = 0.15
	c.Core.Events.Subscribe(event.OnParticleReceived, func(args ...any) {
		// only trigger if Jean catches the particle
		if c.Core.Player.Active() != c.Index() {
			return
		}
		// apply C2 to all characters
		for _, this := range c.Core.Player.Chars() {
			this.AddStatMod(character.StatMod{
				Base:         modifier.NewBaseWithHitlag("jean-c2", 900),
				AffectedStat: attributes.AtkSpd,
				Amount: func() []float64 {
					return c.c2buff
				},
			})
		}
	}, "jean-c2")
}

// C4:
// Within the Field created by Dandelion Breeze, all opponents have their Anemo RES decreased by 40%.
func (c *char) c4() {
	// gets called once right before burst start and then at the same time as heal ticks (every 1s)
	// add debuff to all targets for 1.2 s
	enemies := c.Core.Combat.EnemiesWithinArea(c.burstArea, nil)
	for _, e := range enemies {
		e.AddResistMod(info.ResistMod{
			Base:  modifier.NewBaseWithHitlag("jean-c4", 72), // 1.2s
			Ele:   attributes.Anemo,
			Value: -0.4,
		})
	}
}

const (
	c6Key = "jean-c6"
	// status on a character that has left the field and still has the reduction
	c6LingerKey = "jean-c6-linger"
	// incoming DMG reduction
	c6Reduction = 0.35
	// after leaving the field the reduction lasts for 3 attacks or 10s (assumed: whichever comes first)
	c6LingerDuration = 10 * 60
	c6LingerHits     = 3
)

// C6:
// Incoming DMG is decreased by 35% within the Field created by Dandelion Breeze.
// Upon leaving the Dandelion Field, this effect lasts for 3 attacks or 10s.
//
// Only the active character has a position, so only it is tracked; walking out is noticed up to
// 1s late. Assumed, untested: swapping out and the field expiring both count as leaving; the
// window is per character, restarts on each exit and is hitlag-extended; every OnPlayerHit
// counts, also reaction self-damage, shielded hits and Dehya's Redmane's Blood ticks (the
// ticks themselves are not reduced).
func (c *char) c6() {
	chars := c.Core.Player.Chars()
	c.c6InFieldChar = -1
	c.c6LingerHitCount = make([]int, len(chars))

	for i, char := range chars {
		idx := i
		char.AddDamageReductionMod(character.DamageReductionMod{
			Base: modifier.NewBase(c6Key, -1),
			Amount: func() float64 {
				if c.c6Applies(idx) {
					return c6Reduction
				}
				return 0
			},
		})
	}

	c.Core.Events.Subscribe(event.OnCharacterSwap, func(args ...any) {
		c.c6Update()
	}, "jean-c6-swap")

	// OnPlayerHit is emitted before the damage of the hit is calculated
	c.Core.Events.Subscribe(event.OnPlayerHit, func(args ...any) {
		hit, ok := args[0].(int)
		if !ok || hit != c.Core.Player.Active() {
			return
		}
		c.c6Update()
		if c.c6InFieldChar == hit {
			return
		}
		if c.Core.Player.ByIndex(hit).StatusIsActive(c6LingerKey) {
			c.c6LingerHitCount[hit]++
		}
	}, "jean-c6-hit")
}

func (c *char) c6FieldActive() bool {
	return c.Core.F >= c.c6FieldStart && c.Core.F < c.c6FieldEnd
}

func (c *char) c6InField() bool {
	return c.c6FieldActive() && c.Core.Combat.Player().IsWithinArea(c.burstArea)
}

// c6Update tracks which character is standing in the field and starts the lingering effect
// for a character that has just left it.
func (c *char) c6Update() {
	if c.Base.Cons < 6 {
		return
	}
	active := c.Core.Player.Active()
	in := c.c6InField()
	prev := c.c6InFieldChar
	if prev >= 0 && (!in || prev != active) {
		c.c6InFieldChar = -1
		leaving := c.Core.Player.ByIndex(prev)
		leaving.AddStatus(c6LingerKey, c6LingerDuration, true)
		c.c6LingerHitCount[prev] = 0
		c.Core.Log.NewEvent("jean c6 left field", glog.LogCharacterEvent, c.Index()).
			Write("char", prev).
			Write("expiry", leaving.StatusExpiry(c6LingerKey))
	}
	if in {
		c.c6InFieldChar = active
	}
}

func (c *char) c6Applies(idx int) bool {
	if c.c6InFieldChar == idx && c.c6InField() {
		return true
	}
	return c.c6LingerHitCount[idx] <= c6LingerHits && c.Core.Player.ByIndex(idx).StatusIsActive(c6LingerKey)
}
