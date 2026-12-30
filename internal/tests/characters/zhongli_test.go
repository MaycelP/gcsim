package characters

import (
	"errors"
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/zhongli"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// Each hit the Jade Shield takes adds a Fortify stack (5% Shield Strength, up to 5) that
// lasts until the shield disappears.
func TestZhongliA1FortifyStacksShieldStrength(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Zhongli, testhelper.TestWeaponKey)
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

	// hold skill creates the Jade Shield
	p := map[string]int{"hold": 1}
	done := false
	for range 600 {
		err := c.Player.Exec(action.ActionSkill, keys.Zhongli, p)
		if errors.Is(err, player.ErrActionNotReady) || errors.Is(err, player.ErrPlayerNotReady) {
			advanceCoreFrame(c)
			continue
		}
		if err != nil {
			t.Fatalf("encountered unexpected error: %v", err)
		}
		done = true
		break
	}
	if !done {
		t.Fatalf("hold skill never became ready")
	}
	char := c.Player.ByIndex(idx)
	for range 300 {
		advanceCoreFrame(c)
		if char.Tags["shielded"] == 1 {
			break
		}
	}
	if char.Tags["shielded"] != 1 {
		t.Fatalf("expected a Jade Shield after the hold skill")
	}

	if got := c.Player.Shields.ShieldBonus(); math.Abs(got) > 1e-9 {
		t.Errorf("expected no Shield Strength bonus before the shield takes DMG, got %v", got)
	}

	// small hits: the shield survives all of them
	for i := 1; i <= 7; i++ {
		c.Player.Shields.OnDamage(idx, idx, 10, attributes.Physical)
		if char.Tags["shielded"] != 1 {
			t.Fatalf("Jade Shield broke after hit %v", i)
		}
		want := 0.05 * float64(min(i, 5))
		if got := c.Player.Shields.ShieldBonus(); math.Abs(got-want) > 1e-9 {
			t.Errorf("after %v hits on the Jade Shield: expected Shield Strength bonus %v, got %v", i, want, got)
		}
	}

	// the breaking hit ends Fortify: nothing is left for the next shield
	c.Player.Shields.OnDamage(idx, idx, 1e9, attributes.Physical)
	if char.Tags["shielded"] != 0 {
		t.Fatalf("expected the Jade Shield to break")
	}
	if char.Tags["a1"] != 0 {
		t.Errorf("expected no Fortify stacks after the Jade Shield broke, got %v", char.Tags["a1"])
	}
}
