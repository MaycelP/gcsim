package characters

import (
	"math"
	"strings"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/varesa"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// varesaKicks casts Guardian Vent! from neutral, then in Fiery Passion, and returns
// each Flying Kick's damage and ability name.
func varesaKicks(t *testing.T, cons int) ([]float64, []string) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Varesa, testhelper.TestWeaponKey)
	prof.Base.Cons = cons
	prof.Stats[attributes.CR] = -1 // no crits
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()

	var dmg []float64
	var abils []string
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if strings.HasSuffix(atk.Info.Abil, "Flying Kick") {
			dmg = append(dmg, args[2].(float64))
			abils = append(abils, atk.Info.Abil)
		}
	}, "kick-check")
	advanceCoreFrame(c)

	c.Player.Exec(action.ActionBurst, keys.Varesa, make(map[string]int))
	for range 150 {
		advanceCoreFrame(c)
	}
	c.Player.ByIndex(idx).ResetActionCooldown(action.ActionBurst)
	c.Player.Exec(action.ActionBurst, keys.Varesa, make(map[string]int))
	for range 150 {
		advanceCoreFrame(c)
	}
	if len(dmg) != 2 {
		t.Fatalf("cons %v: expected 2 Flying Kick hits, got %v (%v)", cons, len(dmg), abils)
	}
	return dmg, abils
}

// C4: +100% Burst DMG only when cast with Fiery Passion or Apex Drive active.
func TestVaresaC4BurstDmgOnlyWhenCastInFieryPassion(t *testing.T) {
	c3, abils := varesaKicks(t, 3)
	c4, _ := varesaKicks(t, 4)
	if abils[0] != "Flying Kick" || abils[1] != "Fiery Passion Flying Kick" {
		t.Fatalf("unexpected kick sequence %v", abils)
	}
	// burst from neutral: no +100% DMG at C4
	if math.Abs(c4[0]-c3[0]) > 1e-6*c3[0] {
		t.Errorf("Flying Kick cast from neutral: C4 dmg %v, want C3 dmg %v (no +100%% DMG)", c4[0], c3[0])
	}
	// burst cast in Fiery Passion: +100% DMG at C4
	if math.Abs(c4[1]-2*c3[1]) > 1e-6*c3[1] {
		t.Errorf("Fiery Passion Flying Kick: C4 dmg %v, want 2x C3 dmg %v", c4[1], c3[1])
	}
}
