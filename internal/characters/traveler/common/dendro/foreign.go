package dendro

import (
	"github.com/genshinsim/gcsim/internal/characters/traveler/common"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const (
	foreignCDKey       = "travelerdendro-verdessence-cd"
	foreignCoreICDKey  = "travelerdendro-viridis-core-icd"
	foreignDewICDKey   = "travelerdendro-viridis-dew-icd"
	foreignName        = "Verdessence"
	foreignMax         = 3
	foreignBonus       = 0.8
	foreignStackNm     = "travelerdendro blade of verdant viridis"
	foreignStackICD    = 4 * 60
	vinecoreMult       = 1.2
	vinecoreFirstDelay = 4 * 60
	vinecoreLastDelay  = 8 * 60
	// estimate: a circle where the Vinecores were created
	vinecoreRadius = 3
)

// Foreign Verdalume:
// Additionally, when Dendro Cores (including Bountiful Cores, Seeds of Deceit) appear nearby on the
// field, or when the party obtains Verdant Dew, Traveler will receive 1 stack of Blade of Verdant
// Viridis. These two methods can each grant the Traveler up to 1 stack of Blade of Verdant Viridis
// every 4s, max 3 stacks. After obtaining 3 stacks of Blade of Verdant Viridis, performing a Charged
// Attack will consume all stacks of Blade of Verdant Viridis and transform into the special Charged
// Attack: Verdessence.
func (c *Traveler) foreignInit() {
	if !c.foreign.Enabled() {
		return
	}
	// Bountiful Cores replace a Dendro Core already announced by OnDendroCore. Nothing in gcsim
	// creates Seeds of Deceit yet.
	c.Core.Events.Subscribe(event.OnDendroCore, func(args ...any) {
		c.foreign.AddWithICD(foreignCoreICDKey, foreignStackICD)
	}, "travelerdendro-foreign-verdalume-core")
	// Assumed: only Verdant Dew counts, not Columbina's Moonridge Dew.
	c.Core.Events.Subscribe(event.OnVerdantDew, func(args ...any) {
		c.foreign.AddWithICD(foreignDewICDKey, foreignStackICD)
	}, "travelerdendro-foreign-verdalume-dew")
}

// Charged Attack: Verdessence
//   - Each Charged Attack hit deals increased Dendro DMG. The increase in DMG is equal to 80% of
//     Traveler's ATK. Two Vinecores will also be created on the spot, which will explode after 4/8s
//     respectively, inflicting Dendro DMG equal to 120% of Traveler's ATK. This DMG is considered
//     Charged Attack DMG.
//
// The Vinecores are assumed to be created at the first hitmark, on the Traveler's position.
func (c *Traveler) foreignCA() func(*info.AttackInfo, *info.AttackPattern) {
	firstHitmark := chargeHitmarks[c.gender][0]
	if c.foreign.TryConsume(firstHitmark) == 0 {
		return nil
	}

	c.Core.Tasks.Add(func() {
		spot := c.Core.Combat.Player().Pos()
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "Vinecore",
			AttackTag:  attacks.AttackTagExtra,
			// ICD and gauge of the Vinecore explosions are unknown
			ICDTag:     attacks.ICDTagNone,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Dendro,
			Durability: 25,
			Mult:       vinecoreMult,
		}
		// snapshot timing is unknown; assumed on landing
		for _, delay := range []int{vinecoreFirstDelay, vinecoreLastDelay} {
			c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(spot, nil, vinecoreRadius), delay, delay)
		}
	}, firstHitmark)

	return func(ai *info.AttackInfo, ap *info.AttackPattern) {
		common.ForeignCAHit(ai, ap, c.Core.Combat.Player(), foreignName, attributes.Dendro, foreignBonus)
	}
}
