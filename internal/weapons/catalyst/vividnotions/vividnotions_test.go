package vividnotions

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func init() {
	testhelper.RegisterTestCharacter()
	testhelper.RegisterTestWeapon()
}

// Only the wielder's own actions grant the effects; OnSkill, OnBurst and OnStateChange
// fire for whichever character is on field.
func TestEffectsOnlyFromWielderActions(t *testing.T) {
	emitters := []struct {
		name   string
		status string
		emit   func(c *core.Core)
	}{
		{"skill", skillBurstBuff, func(c *core.Core) { c.Events.Emit(event.OnSkill) }},
		{"burst", skillBurstBuff, func(c *core.Core) { c.Events.Emit(event.OnBurst) }},
		{"plunge", plungeBuff, func(c *core.Core) {
			c.Events.Emit(event.OnStateChange, action.Idle, action.PlungeAttackState, false)
		}},
	}
	for _, e := range emitters {
		c, err := core.New(core.Opt{Seed: 1})
		if err != nil {
			t.Fatalf("error creating core: %v", err)
		}
		wielder, err := c.AddChar(testhelper.DefaultProfile(testhelper.TestCharKey, testhelper.TestWeaponKey))
		if err != nil {
			t.Fatalf("error adding char: %v", err)
		}
		other, err := c.AddChar(testhelper.DefaultProfile(testhelper.TestCharKey, testhelper.TestWeaponKey))
		if err != nil {
			t.Fatalf("error adding char: %v", err)
		}
		char := c.Player.ByIndex(wielder)
		if _, err := NewWeapon(c, char, info.WeaponProfile{Refine: 1, Params: make(map[string]int)}); err != nil {
			t.Fatalf("error creating weapon: %v", err)
		}

		// a teammate is on field and acts: the wielder gains nothing
		c.Player.SetActive(other)
		e.emit(c)
		if char.StatusIsActive(e.status) {
			t.Errorf("%v by a teammate: off-field wielder gained %v", e.name, e.status)
		}

		// the wielder is on field and acts: the wielder gains the effect
		c.Player.SetActive(wielder)
		e.emit(c)
		if !char.StatusIsActive(e.status) {
			t.Errorf("%v by the wielder: wielder did not gain %v", e.name, e.status)
		}
	}
}
