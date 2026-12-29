package pyro

import (
	"github.com/genshinsim/gcsim/internal/characters/traveler/common"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const (
	foreignCDKey   = "travelerpyro-inferno-cd"
	foreignName    = "Inferno"
	foreignMax     = 2
	foreignBonus   = 2.0
	foreignStackNm = "travelerpyro blade of the sacred flame"
)

// Foreign Starfire:
// Additionally, when nearby party members trigger Nightsoul Burst, Traveler will receive 1 stack of
// Blade of the Sacred Flame, max 2 stacks. After obtaining 2 stacks of Blade of the Sacred Flame,
// performing a Charged Attack will consume all stacks of Blade of the Sacred Flame and transform into
// a special Charged Attack: Inferno.
func (c *Traveler) foreignInit() {
	if !c.foreign.Enabled() {
		return
	}
	c.Core.Events.Subscribe(event.OnNightsoulBurst, func(args ...any) {
		c.foreign.Add(1)
	}, "travelerpyro-foreign-starfire")
}

// Charged Attack: Inferno
//   - Each Charged Attack hit deals increased, Nightsoul-aligned Pyro DMG. Increase in DMG is equal to
//     200% of Traveler's ATK.
func (c *Traveler) foreignCA() func(*info.AttackInfo, *info.AttackPattern) {
	if c.foreign.TryConsume(chargeHitmarks[c.gender][0]) == 0 {
		return nil
	}
	return func(ai *info.AttackInfo, ap *info.AttackPattern) {
		common.ForeignCAHit(ai, ap, c.Core.Combat.Player(), foreignName, attributes.Pyro, foreignBonus)
		ai.AdditionalTags = []attacks.AttackTag{attacks.AttackTagNightsoul}
	}
}
