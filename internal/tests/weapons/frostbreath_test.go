package weapons

import (
	"testing"

	_ "github.com/genshinsim/gcsim/internal/weapons/spear/frostbreath"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
)

// The wearer gets the ATK buff but no energy; every other party member gets 6 (R1).
func TestFrostbreathEnergyOnlyForOtherMembers(t *testing.T) {
	for holder := range 3 {
		c, trg := makeCore()
		makeTeam(t, c, 3, holder, keys.Frostbreath)
		for _, ch := range c.Player.Chars() {
			ch.EnergyMax = 60
			ch.Energy = 0
		}

		c.Events.Emit(event.OnSuperconduct, trg[0], &info.AttackEvent{
			Info: info.AttackInfo{ActorIndex: holder},
		})

		for _, ch := range c.Player.Chars() {
			want := 6.0
			if ch.Index() == holder {
				want = 0
			}
			if ch.Energy != want {
				t.Errorf("holder in slot %v: char %v energy = %v, want %v", holder, ch.Index(), ch.Energy, want)
			}
		}
		if !c.Player.ByIndex(holder).StatModIsActive("frostbreath-atk") {
			t.Errorf("holder in slot %v: ATK buff not active", holder)
		}
	}
}
