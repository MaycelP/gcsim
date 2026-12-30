package characters

import (
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/gaming"
	_ "github.com/genshinsim/gcsim/internal/characters/heizou"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// C2: a party-wide heal (Target -1) that overflows on Gaming must trigger it.
func TestGamingC2PartyHealOverflow(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Gaming, testhelper.TestWeaponKey)
	prof.Base.Cons = 2
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	advanceCoreFrame(c)

	char := c.Player.ByIndex(idx)
	if char.CurrentHPRatio() < 1 {
		t.Fatalf("expecting Gaming to start at full HP, got ratio %v", char.CurrentHPRatio())
	}

	c.Player.Heal(info.HealInfo{
		Caller:  idx,
		Target:  -1,
		Message: "party heal",
		Type:    info.HealTypeAbsolute,
		Src:     1000,
	})
	advanceCoreFrame(c)

	if !char.StatModIsActive("gaming-c2") {
		t.Errorf("expecting gaming-c2 ATK bonus after an overflowing party-wide heal")
	}
}

// A4 is an Incoming Healing Bonus below 50% HP; his Healing Bonus stat must not
// change.
func TestGamingA4IncomingHealingBonus(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Gaming, testhelper.TestWeaponKey)
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	healer, err := c.AddChar(testhelper.DefaultProfile(keys.ShikanoinHeizou, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	advanceCoreFrame(c)

	var healed []float64
	c.Events.Subscribe(event.OnHeal, func(args ...any) {
		if args[1].(int) != idx {
			return
		}
		healed = append(healed, args[4].(float64))
	}, "gaming-heal-amount")

	char := c.Player.ByIndex(idx)
	heal := info.HealInfo{
		Caller:  healer,
		Target:  idx,
		Message: "teammate heal",
		Type:    info.HealTypeAbsolute,
		Src:     1000,
	}

	// below 50% HP: 20% Incoming Healing Bonus
	char.SetHPByRatio(0.3)
	c.Player.Heal(heal)
	// at 50% HP or more: no bonus
	char.SetHPByRatio(0.6)
	c.Player.Heal(heal)

	if len(healed) != 2 {
		t.Fatalf("expecting 2 heals on Gaming, got %v", len(healed))
	}
	if healed[0] < 1199.999 || healed[0] > 1200.001 {
		t.Errorf("expecting a 1000 heal from a teammate to be 1200 below 50%% HP, got %v", healed[0])
	}
	if healed[1] < 999.999 || healed[1] > 1000.001 {
		t.Errorf("expecting a 1000 heal from a teammate to be 1000 at 60%% HP, got %v", healed[1])
	}
}
