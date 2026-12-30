package characters

import (
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/ineffa"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// Ineffa C4: "When your own party members trigger Lunar-Charged reactions,
// recover 5 Elemental Energy. This effect can occur once every 4s."
func TestIneffaC4EnergyICD(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Ineffa, testhelper.TestWeaponKey)
	prof.Base.Cons = 4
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
	char.Energy = 0

	emitLC := func() {
		c.Events.Emit(event.OnLunarCharged, trg[0], &info.AttackEvent{})
	}

	// three Lunar-Charged reactions inside one 4s window: only the first recovers energy
	emitLC()
	advanceCoreFrame(c)
	emitLC()
	for range 60 {
		advanceCoreFrame(c)
	}
	emitLC()
	if char.Energy != 5 {
		t.Errorf("expected 5 energy after 3 Lunar-Charged reactions within 4s, got %v", char.Energy)
	}

	// after the 4s cooldown, the next reaction recovers energy again
	for range 4 * 60 {
		advanceCoreFrame(c)
	}
	emitLC()
	if char.Energy != 10 {
		t.Errorf("expected 10 energy after the 4s cooldown, got %v", char.Energy)
	}
}
