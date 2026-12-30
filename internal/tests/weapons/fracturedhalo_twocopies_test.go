package weapons

import (
	"testing"

	"github.com/genshinsim/gcsim/internal/weapons/spear/fracturedhalo"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// A second copy whose wearer has no Electrifying Edict must not remove the bonus of the
// wearer who has it, in any slot.
func TestFracturedHaloSecondCopyKeepsActiveEdict(t *testing.T) {
	const size = 3
	for active := range size {
		for inactive := range size {
			if active == inactive {
				continue
			}
			c, _ := makeCore()
			for i := range size {
				w := testhelper.TestWeaponKey
				if i == active || i == inactive {
					w = keys.FracturedHalo
				}
				prof := testhelper.DefaultProfile(testhelper.TestCharKey, w)
				prof.Weapon.Refine = 1
				if _, err := c.AddChar(prof); err != nil {
					t.Fatalf("error adding char: %v", err)
				}
			}
			if err := c.Init(); err != nil {
				t.Fatalf("error initializing core: %v", err)
			}

			c.Player.ByIndex(active).AddStatus(fracturedhalo.LcBuff, 20*60, true)

			for _, tag := range []attacks.AttackTag{
				attacks.AttackTagDirectLunarCharged,
				attacks.AttackTagReactionLunarCharge,
			} {
				for _, ch := range c.Player.Chars() {
					got := ch.ReactBonus(info.AttackInfo{ActorIndex: ch.Index(), AttackTag: tag})
					if got != 0.4 {
						t.Errorf(
							"edict wearer in slot %v, other wearer in slot %v: char %v tag %v: react bonus = %v, want 0.4",
							active, inactive, ch.Index(), tag, got,
						)
					}
				}
			}
		}
	}
}
