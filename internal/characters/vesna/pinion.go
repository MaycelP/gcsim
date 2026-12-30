package vesna

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// Pinions per attack are counted, as the game data does not give them. N5 1 /
// N6 3 could be 2 / 2, and the Plunge count (2) is less certain.
var pinionsNA = [][]int{{1}, {1}, {1, 1}, {1}, {1}, {3}}

const (
	pinionsCharge = 2
	pinionsPlunge = 2

	// Summoning hit -> pinion hit, counted (varies by up to 9 frames). Plunge
	// and Transpose pinions use pinionTravel (estimate).
	pinionTravel   = 49
	pinionTravelCA = 54
)

// summonPinions summons n Wind Pinions in Armed for Action, each giving +5
// Sword Essence even on a miss. Pinions track the target, are never Stellar and
// get no A1 bonus.
func (c *char) summonPinions(n, travel int) {
	for range n {
		if !c.inMode() {
			return
		}
		c.addEssence("wind-pinion", essencePinion)

		ai := info.AttackInfo{
			ActorIndex:   c.Index(),
			Abil:         "Wind Pinion",
			AttackTag:    attacks.AttackTagElementalArt,
			ICDTag:       attacks.ICDTagVesnaElementalArt,
			ICDGroup:     attacks.ICDGroupVesnaMagicSword,
			StrikeType:   attacks.StrikeTypeDefault,
			Element:      attributes.Anemo,
			Durability:   25,
			Mult:         pinion[c.TalentLvlSkill()],
			IsDeployable: true,
		}
		c.Core.QueueAttack(
			ai,
			combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, 0.6),
			travel,
			travel,
			c.particleCB,
		)
	}
}
