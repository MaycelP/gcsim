package characters

import (
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/bennett"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// Fearnaught's CD reduction has no HP condition: it applies also at or below
// 70% HP at C0, where the field heals and gives no ATK Bonus.
func TestBennettA4AppliesInFieldAtLowHP(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Bennett, testhelper.TestWeaponKey)
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	c.QueueParticle("system", 1000, attributes.NoElement, 0)
	advanceCoreFrame(c)

	bennett := c.Player.ByIndex(idx)
	bennett.SetHPByRatio(0.5)

	p := make(map[string]int)
	execWhenReady(t, c, action.ActionBurst, keys.Bennett, p)
	execWhenReady(t, c, action.ActionSkill, keys.Bennett, p)
	if r := bennett.CurrentHPRatio(); r > 0.7 {
		t.Fatalf("test setup: expected Bennett at or below 70%% HP when using the skill, got %v", r)
	}
	// the press cooldown starts 14 frames into the skill
	for range 20 {
		advanceCoreFrame(c)
	}

	// 5s base, -20% and -50% from passives = 2s; 6 frames have passed
	cd := bennett.Cooldown(action.ActionSkill)
	if cd != 120-6 {
		t.Errorf("expected Passion Overload cooldown of %v frames inside the field, got %v", 120-6, cd)
	}
}

// Inspiration Field heals a character at exactly 70% HP.
func TestBennettFieldHealsAtExactly70PercentHP(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Bennett, testhelper.TestWeaponKey)
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	c.QueueParticle("system", 1000, attributes.NoElement, 0)
	advanceCoreFrame(c)

	bennett := c.Player.ByIndex(idx)
	bennett.SetHPByRatio(0.7)

	heals := 0
	c.Events.Subscribe(event.OnHeal, func(args ...any) {
		hi, ok := args[0].(*info.HealInfo)
		if ok && hi.Message == "Inspiration Field" {
			heals++
		}
	}, "bennett-field-heal")

	execWhenReady(t, c, action.ActionBurst, keys.Bennett, make(map[string]int))
	// the first healing tick is 60 frames after the field starts (34 frames into the burst)
	for range 100 {
		advanceCoreFrame(c)
	}

	if heals == 0 {
		t.Errorf("expected the Inspiration Field to heal a character at exactly 70%% HP, got no heal")
	}
	if r := bennett.CurrentHPRatio(); r <= 0.7 {
		t.Errorf("expected HP above 70%% after the heal, got %v", r)
	}
}
