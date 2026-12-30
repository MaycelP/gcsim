package weapons

import (
	"testing"

	"github.com/genshinsim/gcsim/internal/weapons/spear/fracturedhalo"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
)

// Electrifying Edict (R1): every party member gets it, whichever slot holds the weapon.
func TestFracturedHaloLunarChargedBonusAllSlots(t *testing.T) {
	for holder := range 3 {
		c, _ := makeCore()
		makeTeam(t, c, 3, holder, keys.FracturedHalo)

		c.Player.ByIndex(holder).AddStatus(fracturedhalo.LcBuff, 20*60, true)

		for _, tag := range []attacks.AttackTag{
			attacks.AttackTagDirectLunarCharged,
			attacks.AttackTagReactionLunarCharge,
		} {
			for _, ch := range c.Player.Chars() {
				got := ch.ReactBonus(info.AttackInfo{ActorIndex: ch.Index(), AttackTag: tag})
				if got != 0.4 {
					t.Errorf("holder in slot %v: char %v tag %v: react bonus = %v, want 0.4", holder, ch.Index(), tag, got)
				}
			}
		}
	}
}
