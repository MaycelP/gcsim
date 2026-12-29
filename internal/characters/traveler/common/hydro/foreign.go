package hydro

import (
	"math"

	"github.com/genshinsim/gcsim/internal/characters/traveler/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const (
	foreignCDKey    = "travelerhydro-tidebound-cd"
	foreignStackICD = "travelerhydro-many-waters-icd"
	foreignName     = "Tidebound"
	foreignMax      = 3
	foreignBonus    = 1.5
	foreignStackNm  = "travelerhydro blade of many waters"

	manyWatersHPChange = 0.05
	tideboundHPCutoff  = 0.5
	tideboundHPCost    = 0.1
	tideboundCostBonus = 1.0
	tideboundHeal      = 0.25
)

// Foreign Aqualis:
// Additionally, when nearby party members' current HP increases or decreases by 5%, Traveler will
// receive 1 stack of Blade of Many Waters. You can gain 1 stack of Blade of Many Waters this way once
// every 4s, max 3 stacks. After obtaining 3 stacks of Blade of Many Waters, performing a Charged
// Attack will consume all stacks of Blade of Many Waters and transform into the special Charged
// Attack: Tidebound.
// Assumed: one change of at least 5% Max HP counts; smaller changes are not added up.
func (c *Traveler) foreignInit() {
	if !c.foreign.Enabled() {
		return
	}
	// The HP actually lost counts (a drain can exceed the HP left, and OnPlayerPreHPDrain hooks
	// reduce di.Amount), so the HP before the drain is recorded when it starts.
	drainPrevHP := -1.0
	c.Core.Events.Subscribe(event.OnPlayerPreHPDrain, func(args ...any) {
		di := args[0].(*info.DrainInfo)
		drainPrevHP = c.Core.Player.ByIndex(di.ActorIndex).CurrentHP()
	}, "travelerhydro-foreign-aqualis-pre-drain")
	c.Core.Events.Subscribe(event.OnPlayerHPDrain, func(args ...any) {
		di := args[0].(*info.DrainInfo)
		prev := drainPrevHP
		drainPrevHP = -1
		if di.Amount <= 0 {
			return
		}
		char := c.Core.Player.ByIndex(di.ActorIndex)
		lost := di.Amount
		if prev >= 0 {
			lost = min(lost, prev)
		}
		if lost < manyWatersHPChange*char.MaxHP() {
			return
		}
		c.foreign.AddWithICD(foreignStackICD, 4*60)
	}, "travelerhydro-foreign-aqualis-drain")

	c.Core.Events.Subscribe(event.OnHeal, func(args ...any) {
		target := args[1].(int)
		amount := args[2].(float64)
		overheal := args[3].(float64)
		if amount <= 0 || math.Abs(amount-overheal) <= 1e-9 {
			return
		}
		char := c.Core.Player.ByIndex(target)
		if amount-overheal < manyWatersHPChange*char.MaxHP() {
			return
		}
		c.foreign.AddWithICD(foreignStackICD, 4*60)
	}, "travelerhydro-foreign-aqualis-heal")
}

// Charged Attack: Tidebound
//   - Each Charged Attack hit deals increased Hydro DMG. Increase in DMG is equal to 150% of
//     Traveler's ATK,
//   - When Traveler's HP is no less than 50%, 10% of Traveler's Max HP will be consumed to increase
//     DMG inflicted by each Charged Attack hit by 100% of Traveler's ATK.
//   - When Traveler's HP is lower than 50%, one instance of healing equal to 25% of Traveler's Max HP
//     will be restored upon hitting an enemy.
func (c *Traveler) foreignCA() (func(*info.AttackInfo, *info.AttackPattern), info.AttackCBFunc) {
	if c.foreign.TryConsume(chargeHitmarks[c.gender][0]) == 0 {
		return nil, nil
	}

	bonus := foreignBonus
	var cb info.AttackCBFunc
	// Assumed: HP is checked and consumed now; this cost and the heal below (with Healing Bonus)
	// can each grant a Blade of Many Waters.
	if c.CurrentHPRatio() >= tideboundHPCutoff {
		c.Core.Player.Drain(info.DrainInfo{
			ActorIndex: c.Index(),
			Abil:       foreignName,
			Amount:     tideboundHPCost * c.MaxHP(),
		})
		bonus += tideboundCostBonus
	} else {
		done := false
		cb = func(a info.AttackCB) {
			if done {
				return
			}
			if a.Target.Type() != info.TargettableEnemy {
				return
			}
			done = true
			c.Core.Player.Heal(info.HealInfo{
				Caller:  c.Index(),
				Target:  c.Index(),
				Message: foreignName,
				Type:    info.HealTypePercent,
				Src:     tideboundHeal,
				Bonus:   c.Stat(attributes.Heal),
			})
		}
	}

	mod := func(ai *info.AttackInfo, ap *info.AttackPattern) {
		common.ForeignCAHit(ai, ap, c.Core.Combat.Player(), foreignName, attributes.Hydro, bonus)
	}
	return mod, cb
}
