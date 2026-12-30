package mitya

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/reactable"
)

// The Beacons turn the area around Mitya into a Polestar Field of radius 30 (the Starlight
// Prism's is 15), which lives as long as the Beacon timer.

const (
	beaconLife        = 6 * 60
	beaconLifeA4      = 10 * 60
	beaconCap         = 4
	beaconCapC1       = 5
	beaconFieldRadius = 30

	chargeThink    = 6  // 0.1s
	chargeBeacon   = 15 // steps of progress per Beacon (1.5s)
	windowP3       = 30 // steps (3s)
	windowA1       = 60 // steps (6s)
	overShardDelay = 27 // 0.45s
	prolongBelow   = 2 * 60
	prolongBy      = 60

	stellarConductText = " (Stellar-Conduct)"
	p3Key              = "mitya-p3"
)

func (c *char) maxBeacons() int {
	if c.Base.Cons >= 1 {
		return beaconCapC1
	}
	return beaconCap
}

func (c *char) beaconDuration() int {
	if c.Base.Ascension >= 4 {
		return beaconLifeA4
	}
	return beaconLife
}

// beaconCount returns the Beacons Mitya holds now.
func (c *char) beaconCount() int {
	if c.Core.F >= c.lifeUntil {
		return 0
	}
	return c.beacons
}

// fieldLive reports whether the Beacon field is still alive.
func (c *char) fieldLive() bool {
	if c.field == nil {
		return false
	}
	for _, g := range c.Core.Combat.Gadgets() {
		if g == c.field {
			return true
		}
	}
	c.field = nil
	return false
}

// setLife (re)starts the Beacon timer, creating the field if there is none.
func (c *char) setLife(frames int) {
	c.lifeUntil = c.Core.F + frames
	if !c.fieldLive() {
		c.field = reactable.NewPolestarField(c.Core, beaconFieldRadius)
		c.c2Shred()
	}
	c.field.Duration = frames
	c.lifeGen++
	gen := c.lifeGen
	c.Core.Tasks.Add(func() {
		if gen != c.lifeGen {
			return
		}
		if c.beacons > 0 {
			c.Core.Log.NewEvent("mitya beacons expired", glog.LogCharacterEvent, c.Index()).
				Write("beacons", c.beacons)
		}
		c.beacons = 0
	}, frames)
}

// prolong: below 2s left, the Beacon timer and the Core's duration each gain 1s.
func (c *char) prolong() {
	if left := c.lifeUntil - c.Core.F; left > 0 && left <= prolongBelow {
		c.setLife(left + prolongBy)
	}
	if left := c.coreExpiry - c.Core.F; c.coreNow() != coreNone && left <= prolongBelow {
		c.coreExpiry += prolongBy
	}
}

func (c *char) createBeacon(src string) {
	n := c.beaconCount()
	c.beacons = n
	c.setLife(c.beaconDuration())
	switch {
	case n >= c.maxBeacons():
		if c.coreNow() != coreNone {
			c.Core.Log.NewEvent("mitya beacon at the cap", glog.LogCharacterEvent, c.Index()).
				Write("src", src)
			c.Core.Tasks.Add(c.overShard, overShardDelay)
		}
	default:
		c.beacons = n + 1
		c.Core.Log.NewEvent("mitya beacon created", glog.LogCharacterEvent, c.Index()).
			Write("src", src).
			Write("beacons", c.beacons)
	}
	c.onBeaconCreated()
}

// takeBeacon consumes one Beacon; false when none is left.
func (c *char) takeBeacon() bool {
	n := c.beaconCount()
	if n == 0 {
		return false
	}
	c.beacons = n - 1
	return true
}

// Stellar Jubilee: Top-Secret Protocol
func (c *char) p3Init() {
	c.Core.Flags.Custom[reactable.StellarConductEnableKey] = 1
	c.Core.Flags.Custom[reactable.NoStarlightPrismKey] = 1

	c.Core.Events.Subscribe(event.OnStellarConduct, func(args ...any) {
		if _, ok := args[0].(*enemy.Enemy); !ok {
			return
		}
		c.stellarTrigger()
	}, p3Key+"-beacons")

	// Assumed: a direct Stellar-Conduct hit by any party member (Mitya's Beacon hits included)
	// also starts or refreshes the window. Unconfirmed in game.
	c.Core.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		if _, ok := args[0].(*enemy.Enemy); !ok {
			return
		}
		atk, ok := args[1].(*info.AttackEvent)
		if !ok || atk.Info.AttackTag != attacks.AttackTagDirectStellarConduct {
			return
		}
		c.stellarTrigger()
	}, p3Key+"-beacons-direct")

	// Base Stellar-Conduct DMG +0.028% per EM, max 14%
	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.AttackTag != attacks.AttackTagDirectStellarConduct {
			return
		}
		bonus := min(c.Stat(attributes.EM)*0.00028, 0.14)
		if c.Core.Flags.LogDebug {
			c.Core.Log.NewEvent("mitya adding stellar base damage", glog.LogCharacterEvent, c.Index()).
				Write("bonus", bonus)
		}
		atk.Info.BaseDmgBonus += bonus
	}, p3Key+"-stellar-bonus")
}

// stellarTrigger sets the Beacon window to 3s (6s with A1 under an Overloaded Core) and
// starts the timer. Progress carries over between windows.
func (c *char) stellarTrigger() {
	c.toCreate = windowP3
	if c.Base.Ascension >= 1 && c.coreNow() == coreOverloaded {
		c.toCreate = windowA1
	}
	if c.chargeOn {
		return
	}
	c.chargeOn = true
	c.Core.Tasks.Add(c.chargeTick, chargeThink)
}

func (c *char) chargeTick() {
	c.progress++
	if c.progress >= chargeBeacon {
		c.progress -= chargeBeacon
		c.createBeacon("stellar-conduct")
	}
	c.toCreate--
	if c.toCreate <= 0 {
		c.chargeOn = false
		return
	}
	c.Core.Tasks.Add(c.chargeTick, chargeThink)
}

// stellarHit is an EM-scaled hit that is considered Stellar-Conduct reaction DMG.
func (c *char) stellarHit(abil string, mult float64) info.AttackInfo {
	return info.AttackInfo{
		ActorIndex:       c.Index(),
		Abil:             abil + stellarConductText,
		AttackTag:        attacks.AttackTagDirectStellarConduct,
		ICDTag:           attacks.ICDTagNone,
		ICDGroup:         attacks.ICDGroupDefault,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          attributes.Electro,
		Durability:       0,
		UseEM:            true,
		IgnoreDefPercent: 1,
		Mult:             mult,
	}
}
