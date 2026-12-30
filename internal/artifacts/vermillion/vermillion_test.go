package vermillion

import (
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/xiangling"
	_ "github.com/genshinsim/gcsim/internal/characters/xiao"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func init() {
	testhelper.RegisterTestWeapon()
}

// makeTwoWearers builds a core with Xiangling (index 0) and Xiao (index 1),
// both wearing Vermillion Hereafter 4pc, with Xiangling on field.
func makeTwoWearers(t *testing.T) (*core.Core, []*Set) {
	t.Helper()
	c, err := core.New(core.Opt{Seed: 1, Debug: true})
	if err != nil {
		t.Fatalf("error creating core: %v", err)
	}
	var sets []*Set
	for _, k := range []keys.Char{keys.Xiangling, keys.Xiao} {
		if _, err := c.AddChar(testhelper.DefaultProfile(k, testhelper.TestWeaponKey)); err != nil {
			t.Fatalf("error adding char %v: %v", k, err)
		}
	}
	c.Player.SetActive(0)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	for _, char := range c.Player.Chars() {
		s, err := NewSet(c, char, 4, nil)
		if err != nil {
			t.Fatalf("error creating set: %v", err)
		}
		sets = append(sets, s.(*Set))
	}
	return c, sets
}

// Both hooks apply per wearer: a second wearer must not take over the first one's.
func TestVermillionTwoWearersEachKeepTheirOwnNascentLight(t *testing.T) {
	c, sets := makeTwoWearers(t)
	xl := c.Player.ByIndex(0)

	c.Events.Emit(event.OnBurst)
	if !xl.StatModIsActive(verm4pckey) {
		t.Fatalf("expected Nascent Light on Xiangling after her burst")
	}

	c.Player.Drain(info.DrainInfo{ActorIndex: 0, Abil: "test", Amount: 100})
	if sets[0].stacks != 1 {
		t.Errorf("expected Xiangling to gain 1 stack from her own HP loss, got %v", sets[0].stacks)
	}

	c.Player.SetActive(1)
	c.Events.Emit(event.OnCharacterSwap, 0, 1)
	if xl.StatModIsActive(verm4pckey) {
		t.Errorf("expected Xiangling's Nascent Light to be dispelled when she leaves the field")
	}
}

// another party member's HP loss adds no stack
func TestVermillionOtherCharacterHPLossDoesNotStack(t *testing.T) {
	c, sets := makeTwoWearers(t)
	xiao := c.Player.ByIndex(1)

	// Xiao (the last wearer built) bursts on field.
	c.Player.SetActive(1)
	c.Events.Emit(event.OnBurst)
	if !xiao.StatModIsActive(verm4pckey) {
		t.Fatalf("expected Nascent Light on Xiao after his burst")
	}

	// Xiangling, off field, loses HP: no stack for Xiao.
	c.Player.Drain(info.DrainInfo{ActorIndex: 0, Abil: "test", Amount: 100})
	if sets[1].stacks != 0 {
		t.Errorf("expected Xiao to gain no stack from Xiangling's HP loss, got %v", sets[1].stacks)
	}

	// Xiao's own HP loss adds a stack.
	c.Player.Drain(info.DrainInfo{ActorIndex: 1, Abil: "test", Amount: 100})
	if sets[1].stacks != 1 {
		t.Errorf("expected Xiao to gain 1 stack from his own HP loss, got %v", sets[1].stacks)
	}
}
