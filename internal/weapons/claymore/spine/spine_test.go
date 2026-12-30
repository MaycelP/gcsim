package spine

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// teammateKey is a second party member built on the test character.
const teammateKey = keys.Noelle

func init() {
	testhelper.RegisterTestCharacter()
	testhelper.RegisterTestWeapon()
	core.RegisterCharFunc(teammateKey, testhelper.NewChar)
}

// Only DMG taken by the wielder may remove a stack, not DMG another party member takes.
func TestStackOnlyLostWhenWielderTakesDamage(t *testing.T) {
	c, err := core.New(core.Opt{Seed: 1})
	if err != nil {
		t.Fatalf("error creating core: %v", err)
	}
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))

	wielderProf := testhelper.DefaultProfile(testhelper.TestCharKey, keys.SerpentSpine)
	wielderProf.Weapon.Refine = 1
	wielderProf.Weapon.Params["stacks"] = 5
	wielder, err := c.AddChar(wielderProf)
	if err != nil {
		t.Fatalf("error adding wielder: %v", err)
	}
	teammate, err := c.AddChar(testhelper.DefaultProfile(teammateKey, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding teammate: %v", err)
	}
	c.Player.SetActive(wielder)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}

	const perStack = 0.06 // R1
	dmgBonus := func() float64 {
		return c.Player.ByIndex(wielder).Stat(attributes.DmgP)
	}
	if got := dmgBonus(); math.Abs(got-5*perStack) > 1e-9 {
		t.Fatalf("expecting %.2f DMG%% at 5 stacks, got %v", 5*perStack, got)
	}

	// an off-field teammate takes DMG while the wielder is on the field
	c.Events.Emit(event.OnPlayerHPDrain, &info.DrainInfo{
		ActorIndex: teammate,
		Abil:       "teammate takes dmg",
		Amount:     1000,
		External:   true,
	})
	if got := dmgBonus(); math.Abs(got-5*perStack) > 1e-9 {
		t.Errorf("teammate took DMG: expecting wielder to keep 5 stacks (%.2f DMG%%), got %v", 5*perStack, got)
	}

	c.Events.Emit(event.OnPlayerHPDrain, &info.DrainInfo{
		ActorIndex: wielder,
		Abil:       "wielder takes dmg",
		Amount:     1000,
		External:   true,
	})
	if got := dmgBonus(); math.Abs(got-4*perStack) > 1e-9 {
		t.Errorf("wielder took DMG: expecting 4 stacks (%.2f DMG%%), got %v", 4*perStack, got)
	}
}
