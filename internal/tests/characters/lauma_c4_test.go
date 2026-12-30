package characters

import (
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/lauma"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// Lauma C4: Frostgrove Sanctuary hits restore 4 Energy, once every 5s.
func TestLaumaC4RestoresFourEnergy(t *testing.T) {
	c, _ := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Lauma, testhelper.TestWeaponKey)
	prof.Base.Cons = 4
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	advanceCoreFrame(c)

	var gains []float64
	c.Events.Subscribe(event.OnEnergyChange, func(args ...any) {
		src, ok := args[3].(string)
		if !ok || src != "lauma-c4" {
			return
		}
		gains = append(gains, args[2].(float64))
	}, "test-lauma-c4-energy")

	if err := c.Player.Exec(action.ActionSkill, keys.Lauma, make(map[string]int)); err != nil {
		t.Fatalf("error using skill: %v", err)
	}
	// the Frostgrove Sanctuary lasts 15s
	for range 16 * 60 {
		advanceCoreFrame(c)
	}

	if len(gains) == 0 {
		t.Fatalf("expected C4 to restore energy at least once during the Frostgrove Sanctuary")
	}
	for i, g := range gains {
		if g != 4 {
			t.Errorf("C4 proc %v: expected 4 energy, got %v", i+1, g)
		}
	}
}
