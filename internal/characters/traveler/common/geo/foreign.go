package geo

import (
	"github.com/genshinsim/gcsim/internal/characters/traveler/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const (
	foreignCDKey    = "travelergeo-rockfell-cd"
	foreignStackICD = "travelergeo-archaic-petra-icd"
	foreignName     = "Rockfell"
	foreignMax      = 3
	foreignBonus    = 1.2
	foreignStackNm  = "travelergeo blade of archaic petra"

	rockfellShieldKey = "travelergeo-rockfell-shield"
	rockfellShield    = 0.2
	rockfellShieldDur = 15 * 60
)

// Foreign Adamantine:
// Additionally, when nearby party members become protected by a shield, when the shield is replaced
// for any reason, or when Geo Constructs are created, the Traveler will receive 1 stack of Blade of
// Archaic Petra, max 3 stacks. Up to 1 stack may be obtained every second in this way. After obtaining
// 3 stacks of Blade of Archaic Petra, performing a Charged Attack will consume all stacks of Blade of
// Archaic Petra and transform into the special Charged Attack: Rockfell.
func (c *Traveler) foreignInit() {
	if !c.foreign.Enabled() {
		return
	}
	gain := func(args ...any) {
		c.foreign.AddWithICD(foreignStackICD, 60)
	}
	// a shield being added and a shield being replaced both emit OnShielded
	c.Core.Events.Subscribe(event.OnShielded, gain, "travelergeo-foreign-adamantine-shield")
	// Assumed: every construct counts as a Geo Construct, Lunar-Crystallize's Moondrifts included
	// (the text does not settle it).
	c.Core.Events.Subscribe(event.OnConstructSpawned, gain, "travelergeo-foreign-adamantine-construct")
}

// Charged Attack: Rockfell
//   - Each Charged Attack hit deals increased Geo DMG. Increase in DMG is equal to 120% of Traveler's
//     ATK.
//   - For 15s after hitting an opponent, nearby party members will have their shield strength
//     temporarily increased by 20%.
func (c *Traveler) foreignCA() (func(*info.AttackInfo, *info.AttackPattern), info.AttackCBFunc) {
	if c.foreign.TryConsume(chargeHitmarks[c.gender][0]) == 0 {
		return nil, nil
	}
	mod := func(ai *info.AttackInfo, ap *info.AttackPattern) {
		common.ForeignCAHit(ai, ap, c.Core.Combat.Player(), foreignName, attributes.Geo, foreignBonus)
	}
	cb := func(a info.AttackCB) {
		if a.Target.Type() != info.TargettableEnemy {
			return
		}
		c.Core.Player.Shields.AddShieldBonusMod(rockfellShieldKey, rockfellShieldDur, func() (float64, bool) {
			return rockfellShield, false
		})
	}
	return mod, cb
}
