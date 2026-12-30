package characters

import (
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/noelle"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// A1 triggers only while Noelle is off the field.
func TestNoelleA1OnlyOffField(t *testing.T) {
	setup := func(t *testing.T, noelleActive bool) (*core.Core, int, int) {
		t.Helper()
		c, trg := makeCore(1)
		other, err := c.AddChar(testhelper.DefaultProfile(testhelper.TestCharKey, testhelper.TestWeaponKey))
		if err != nil {
			t.Fatalf("error adding char: %v", err)
		}
		prof := testhelper.DefaultProfile(keys.Noelle, testhelper.TestWeaponKey)
		prof.Base.Ascension = 6
		noelle, err := c.AddChar(prof)
		if err != nil {
			t.Fatalf("error adding char: %v", err)
		}
		if noelleActive {
			c.Player.SetActive(noelle)
		} else {
			c.Player.SetActive(other)
		}
		if err := c.Init(); err != nil {
			t.Fatalf("error initializing core: %v", err)
		}
		c.Combat.DefaultTarget = trg[0].Key()
		advanceCoreFrame(c)
		return c, noelle, other
	}

	t.Run("noelle on field", func(t *testing.T) {
		c, noelle, _ := setup(t, true)
		c.Player.ByIndex(noelle).SetHPByRatio(0.32)
		c.Player.Drain(info.DrainInfo{
			ActorIndex: noelle,
			Abil:       "test",
			Amount:     0.1 * c.Player.ByIndex(noelle).MaxHP(),
			External:   true,
		})
		if r := c.Player.ByIndex(noelle).CurrentHPRatio(); r >= 0.3 {
			t.Fatalf("test setup: expected Noelle below 30%% HP, got %v", r)
		}
		advanceCoreFrame(c)
		if shd := c.Player.Shields.Get(shield.NoelleA1); shd != nil {
			t.Errorf("expected no Devotion shield while Noelle is on the field, got %v with %v HP", shd.Desc(), shd.CurrentHP())
		}
	})

	t.Run("noelle off field", func(t *testing.T) {
		c, _, other := setup(t, false)
		// the test character always reports 0% HP
		c.Events.Emit(event.OnPlayerHPDrain, &info.DrainInfo{ActorIndex: other, Abil: "test", Amount: 100, External: true})
		advanceCoreFrame(c)
		shd := c.Player.Shields.Get(shield.NoelleA1)
		if shd == nil {
			t.Fatalf("expected a Devotion shield on the active character while Noelle is off the field")
		}
		if shd.ShieldTarget() != other {
			t.Errorf("expected the Devotion shield on the active character %v, got %v", other, shd.ShieldTarget())
		}
	})
}

// A1: a Geo shield, 150% against everything, with no 250% bonus against Cryo.
func TestNoelleA1ShieldAbsorption(t *testing.T) {
	c, trg := makeCore(1)
	other, err := c.AddChar(testhelper.DefaultProfile(testhelper.TestCharKey, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	prof := testhelper.DefaultProfile(keys.Noelle, testhelper.TestWeaponKey)
	prof.Base.Ascension = 6
	if _, err := c.AddChar(prof); err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(other)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	advanceCoreFrame(c)

	// the test character always reports 0% HP
	c.Events.Emit(event.OnPlayerHPDrain, &info.DrainInfo{ActorIndex: other, Abil: "test", Amount: 100, External: true})
	advanceCoreFrame(c)
	shd := c.Player.Shields.Get(shield.NoelleA1)
	if shd == nil {
		t.Fatalf("expected a Devotion shield on the active character")
	}
	hp := shd.CurrentHP()
	for _, ele := range []attributes.Element{
		attributes.Physical,
		attributes.Pyro,
		attributes.Hydro,
		attributes.Electro,
		attributes.Cryo,
		attributes.Anemo,
		attributes.Geo,
		attributes.Dendro,
	} {
		if got := shd.ShieldStrength(ele, 0) / hp; math.Abs(got-1.5) > 1e-9 {
			t.Errorf("expected 150%% absorption effectiveness against %v, got %v%%", ele, got*100)
		}
	}

	// a 300 damage Geo hit costs a 150% shield 200 HP
	c.Player.Shields.OnDamage(other, other, 300, attributes.Geo)
	if got := hp - shd.CurrentHP(); math.Abs(got-200) > 1e-6 {
		t.Errorf("expected a 300 Geo hit to cost the Devotion shield 200 HP, it cost %v", got)
	}
}
