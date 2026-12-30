package characters

import (
	"errors"
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/barbara"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// C2: only the active character gains the Hydro DMG Bonus, Barbara included.
func TestBarbaraC2OnlyActiveCharacter(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Barbara, testhelper.TestWeaponKey)
	prof.Base.Cons = 2
	barb, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	other, err := c.AddChar(testhelper.DefaultProfile(keys.Beidou, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(barb)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	advanceCoreFrame(c)

	barbChar := c.Player.ByIndex(barb)
	otherChar := c.Player.ByIndex(other)
	barbBase := barbChar.Stat(attributes.HydroP)
	otherBase := otherChar.Stat(attributes.HydroP)

	p := make(map[string]int)
	for {
		err := c.Player.Exec(action.ActionSkill, keys.Barbara, p)
		if err == nil {
			break
		}
		if errors.Is(err, player.ErrActionNotReady) || errors.Is(err, player.ErrPlayerNotReady) || errors.Is(err, player.ErrActionNoOp) {
			advanceCoreFrame(c)
			continue
		}
		t.Fatalf("encountered unexpected error: %v", err)
	}
	// well inside the 15s Melody Loop
	for range 120 {
		advanceCoreFrame(c)
	}

	check := func(when string, wantBarb, wantOther float64) {
		t.Helper()
		if got := barbChar.Stat(attributes.HydroP) - barbBase; math.Abs(got-wantBarb) > 1e-9 {
			t.Errorf("%v: expecting Barbara C2 Hydro DMG Bonus %v, got %v", when, wantBarb, got)
		}
		if got := otherChar.Stat(attributes.HydroP) - otherBase; math.Abs(got-wantOther) > 1e-9 {
			t.Errorf("%v: expecting other character C2 Hydro DMG Bonus %v, got %v", when, wantOther, got)
		}
	}

	check("Barbara on field", 0.15, 0)

	c.Player.SetActive(other)
	advanceCoreFrame(c)
	check("other character on field", 0, 0.15)

	// after the Melody Loop ends nobody keeps the bonus
	for range 16 * 60 {
		advanceCoreFrame(c)
	}
	check("Melody Loop over", 0, 0)
}

// C4: 1 Energy per opponent hit by a Charged Attack, max 5. No Melody Loop is
// needed, so the Skill is never used here.
func TestBarbaraC4EnergyWithoutSkill(t *testing.T) {
	for _, tc := range []struct {
		enemies int
		want    float64
	}{
		{enemies: 1, want: 1},
		{enemies: 6, want: 5},
	} {
		c, trg := makeCore(tc.enemies)
		// the Charged Attack lands 5m in front of Barbara
		for _, e := range trg {
			e.SetPos(info.Point{X: 0, Y: 5})
		}
		prof := testhelper.DefaultProfile(keys.Barbara, testhelper.TestWeaponKey)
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

		// count only C4's energy, not the random energy on hit
		c4Energy := 0.0
		c.Events.Subscribe(event.OnEnergyChange, func(args ...any) {
			if args[3].(string) == "barbara-c4" {
				c4Energy += args[2].(float64)
			}
		}, "barbara-c4-energy")

		c.Player.ByIndex(idx).Energy = 0
		execWhenReady(t, c, action.ActionCharge, keys.Barbara, nil)
		// hitmark is 55f
		for range 120 {
			advanceCoreFrame(c)
		}
		if math.Abs(c4Energy-tc.want) > 1e-9 {
			t.Errorf("%v enemies hit by one Charged Attack: expecting %v Energy from C4, got %v", tc.enemies, tc.want, c4Energy)
		}
	}
}
