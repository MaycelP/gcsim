package mitya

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
	c1EnergyICDKey = "mitya-c1-energy-icd"
	c1EnergyICD    = 8 * 60
	c1Energy       = 10
	c1CritDmg      = 0.4
	c2Shred        = 0.2
	c2Debuff       = 2 * 60
	c2Tick         = 60
	c2SteadyEM     = 123.0
	c2OverloadEM   = 234.0
	c4Every        = 5
	c4Mult         = 3.0
	c6Chance       = 0.34
	c6Elevation    = 0.2
	c6SteadyDmg    = 1.15
)

// While the Detection Core is present, your own active character's CRIT DMG is increased by
// 40%.
func (c *char) c1Init() {
	if c.Base.Cons < 1 {
		return
	}
	for _, ch := range c.Core.Player.Chars() {
		idx := ch.Index()
		m := make([]float64, attributes.EndStatType)
		ch.AddStatMod(character.StatMod{
			Base:         modifier.NewBase("mitya-c1-cd", -1),
			AffectedStat: attributes.CD,
			Amount: func() []float64 {
				if c.coreNow() == coreNone || c.Core.Player.Active() != idx {
					return nil
				}
				m[attributes.CD] = c1CritDmg
				return m
			},
		})
	}
}

// Using the Elemental Skill additionally creates 1 Gradient Beacon (not a state change).
func (c *char) c1OnSkill() {
	if c.Base.Cons < 1 {
		return
	}
	c.createBeacon("c1")
}

// Mitya regenerates 10 Elemental Energy when a Gradient Beacon is created. This effect can be
// triggered once every 8s.
func (c *char) c1Energy() {
	if c.Base.Cons < 1 || c.StatusIsActive(c1EnergyICDKey) {
		return
	}
	c.AddStatus(c1EnergyICDKey, c1EnergyICD, true)
	c.AddEnergy("mitya-c1", c1Energy)
}

// While the Detection Core is present, all opponents within the Polestar Field have their
// Cryo RES and Electro RES decreased by 20%.
// Steady State: All nearby party members gain 123 Elemental Mastery.
// Overloaded: Your own active character gains 234 Elemental Mastery.
func (c *char) c2Init() {
	if c.Base.Cons < 2 {
		return
	}
	for _, ch := range c.Core.Player.Chars() {
		idx := ch.Index()
		m := make([]float64, attributes.EndStatType)
		ch.AddStatMod(character.StatMod{
			Base:         modifier.NewBase("mitya-c2-em", -1),
			AffectedStat: attributes.EM,
			Amount: func() []float64 {
				switch c.coreNow() {
				case coreSteady:
					m[attributes.EM] = c2SteadyEM
				case coreOverloaded:
					if c.Core.Player.Active() != idx {
						return nil
					}
					m[attributes.EM] = c2OverloadEM
				default:
					return nil
				}
				return m
			},
		})
	}
}

// c2Ticks re-applies the shred every 1s while the Core created with this gen is out.
func (c *char) c2Ticks(gen int) {
	if c.Base.Cons < 2 {
		return
	}
	var tick func()
	tick = func() {
		if gen != c.coreGen || c.coreNow() == coreNone {
			return
		}
		c.c2Shred()
		c.Core.Tasks.Add(tick, c2Tick)
	}
	c.Core.Tasks.Add(tick, c2Tick)
}

// c2Shred applies a 2s RES debuff to every opponent in the Beacon field while a Core is out.
func (c *char) c2Shred() {
	if c.Base.Cons < 2 || c.coreNow() == coreNone || !c.fieldLive() {
		return
	}
	for _, t := range c.Core.Combat.EnemiesWithinArea(c.field.FieldArea(), nil) {
		for _, ele := range []attributes.Element{attributes.Cryo, attributes.Electro} {
			t.AddResistMod(info.ResistMod{
				Base:  modifier.NewBaseWithHitlag("mitya-c2-"+ele.String(), c2Debuff),
				Ele:   ele,
				Value: -c2Shred,
			})
		}
	}
}

// For every 5 Gradient Beacons consumed, deals 1 instance of AoE Electro DMG equal to 300% of
// Mitya's Elemental Mastery, considered Stellar-Conduct reaction DMG.
//
// The count is kept for the whole fight, and a detonation's Beacons count one per 0.1s, so
// the hit can land after that Core has ended (the text says "while it is on the field").
func (c *char) c4Count(detonating bool) {
	if c.Base.Cons < 4 {
		return
	}
	c.c4Consumed++
	if c.c4Consumed < c4Every {
		return
	}
	c.c4Consumed -= c4Every
	mult := c4Mult
	if detonating || c.coreNow() == coreSteady {
		mult *= c.c6Up()
	}
	c.Core.Log.NewEvent("mitya c4 hit", glog.LogCharacterEvent, c.Index())
	c.Core.QueueAttack(
		c.stellarHit("The Isotopes Born of Decay (C4)", mult),
		combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, c4Radius),
		0,
		0,
	)
}

// Overloaded: There is a 34% chance to create 1 new Gradient Beacon whenever Mitya consumes a
// Gradient Beacon with the Detection Core.
//
// Beacons from a Steady Core's detonation can be refunded if a hold Skill replaced it.
func (c *char) c6Consume() {
	if c.Base.Cons < 6 || c.coreNow() != coreOverloaded {
		return
	}
	if c.Core.Rand.Float64() < c6Chance {
		c.createBeacon("c6")
	}
}

// Stellar-Conduct reaction DMG dealt by all nearby party members is Elevated by 20%.
func (c *char) c6Init() {
	if c.Base.Cons < 6 {
		return
	}
	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.AttackTag != attacks.AttackTagDirectStellarConduct {
			return
		}
		atk.Info.Elevation += c6Elevation
	}, "mitya-c6-elevation")
}
