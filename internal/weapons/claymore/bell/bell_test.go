package bell

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func init() {
	testhelper.RegisterTestCharacter()
	testhelper.RegisterTestWeapon()
}

// Only DMG taken by the wearer may generate the shield and start its 45s cooldown.
func TestBellShieldOnlyWhenWearerTakesDamage(t *testing.T) {
	c, err := core.New(core.Opt{Seed: 1, Debug: true})
	if err != nil {
		t.Fatalf("error creating core: %v", err)
	}
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))

	other, err := c.AddChar(testhelper.DefaultProfile(testhelper.TestCharKey, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	prof := testhelper.DefaultProfile(testhelper.TestCharKey, keys.TheBell)
	prof.Weapon.Refine = 1
	wearer, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding bell wearer: %v", err)
	}
	c.Player.SetActive(other)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.F++
	c.Tick()

	// another party member takes DMG: the wearer took none, so no shield
	c.Events.Emit(event.OnPlayerHPDrain, &info.DrainInfo{
		ActorIndex: other,
		Abil:       "hurt",
		Amount:     100,
		External:   true,
	})
	if c.Player.Shields.Get(shield.Bell) != nil {
		t.Errorf("bell shield generated when another party member (index %v) took dmg; wearer is index %v", other, wearer)
	}
	if c.Player.Shields.CharacterIsShielded(wearer, c.Player.Active()) {
		t.Errorf("bell wearer is shielded after another party member took dmg")
	}

	// the wearer takes DMG: shield, with the cooldown not used up by the other's hit
	c.Events.Emit(event.OnPlayerHPDrain, &info.DrainInfo{
		ActorIndex: wearer,
		Abil:       "hurt",
		Amount:     100,
		External:   true,
	})
	if c.Player.Shields.Get(shield.Bell) == nil {
		t.Errorf("bell shield not generated when the wearer took dmg")
	}
}
