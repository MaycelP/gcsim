package characters

import (
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/furina"
	_ "github.com/genshinsim/gcsim/internal/characters/heizou"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// A1: a party-wide heal that overflows only on an off-field character must not
// trigger it.
func TestFurinaA1NeedsActiveCharacterOverflow(t *testing.T) {
	c, trg := makeCore(1)
	active, err := c.AddChar(testhelper.DefaultProfile(keys.ShikanoinHeizou, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	furinaIdx, err := c.AddChar(testhelper.DefaultProfile(keys.Furina, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(active)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	advanceCoreFrame(c)

	activeChar := c.Player.ByIndex(active)
	furina := c.Player.ByIndex(furinaIdx)
	if furina.CurrentHPRatio() < 1 {
		t.Fatalf("expecting Furina to start at full HP, got ratio %v", furina.CurrentHPRatio())
	}

	// party-wide heal: overflows on Furina (off-field, full HP), not on the
	// active character (30% HP)
	activeChar.SetHPByRatio(0.3)
	c.Player.Heal(info.HealInfo{
		Caller:  active,
		Target:  -1,
		Message: "party heal",
		Type:    info.HealTypeAbsolute,
		Src:     100,
	})
	advanceCoreFrame(c)
	if activeChar.CurrentHPRatio() >= 1 {
		t.Fatalf("expecting the active character to stay below full HP, got ratio %v", activeChar.CurrentHPRatio())
	}
	if furina.StatusIsActive("furina-a1") {
		t.Errorf("expecting no Endless Waltz when only an off-field character's healing overflows")
	}

	// party-wide heal that overflows on the active character triggers it
	activeChar.SetHPByRatio(1)
	c.Player.Heal(info.HealInfo{
		Caller:  active,
		Target:  -1,
		Message: "party heal",
		Type:    info.HealTypeAbsolute,
		Src:     100,
	})
	advanceCoreFrame(c)
	if !furina.StatusIsActive("furina-a1") {
		t.Errorf("expecting Endless Waltz when the active character's healing overflows")
	}
}
