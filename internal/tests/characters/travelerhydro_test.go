package characters

import (
	"fmt"
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/traveler/hydro/aether"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// A4: the Torrent Surge gets 45% of the HP consumed by Suffusion in this skill use (max 5000).
func TestTravelerHydroA4BonusOnSameSkillUse(t *testing.T) {
	// hold_ticks 1, 5, 9 and 21 end on a draining Dewdrop (ICD 0.9s); 22 is a full hold
	cases := []map[string]int{
		{"hold_ticks": 1},
		{"hold_ticks": 2},
		{"hold_ticks": 5},
		{"hold_ticks": 9},
		{"hold_ticks": 21},
		{"hold": 1},
	}
	for _, p := range cases {
		t.Run(fmt.Sprint(p), func(t *testing.T) {
			testTravelerHydroA4Hold(t, p)
		})
	}
}

func testTravelerHydroA4Hold(t *testing.T, holdParams map[string]int) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.AetherHydro, testhelper.TestWeaponKey)
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	char := c.Player.ByIndex(idx)
	if char.Base.Ascension < 4 {
		t.Fatalf("expected ascension >= 4, got %v", char.Base.Ascension)
	}

	var surges []float64
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.Abil == "Torrent Surge" {
			surges = append(surges, atk.Info.FlatDmg)
		}
	}, "surge-check")
	drained := 0.0
	c.Events.Subscribe(event.OnPlayerHPDrain, func(args ...any) {
		di := args[0].(*info.DrainInfo)
		if di.Abil == "Suffusion" {
			drained += di.Amount
		}
	}, "drain-check")
	advanceCoreFrame(c)

	// hold E
	c.Player.Exec(action.ActionSkill, keys.AetherHydro, holdParams)
	for range 600 {
		advanceCoreFrame(c)
	}
	if drained == 0 {
		t.Fatalf("expected Suffusion to consume HP during hold E")
	}
	// tap E afterwards
	char.ResetActionCooldown(action.ActionSkill)
	c.Player.Exec(action.ActionSkill, keys.AetherHydro, map[string]int{})
	for range 200 {
		advanceCoreFrame(c)
	}

	if len(surges) != 2 {
		t.Fatalf("expected 2 Torrent Surge hits, got %v", len(surges))
	}
	want := math.Min(drained*0.45, 5000)
	if math.Abs(surges[0]-want) > 1e-6 {
		t.Errorf("hold E Torrent Surge bonus %v, want %v (45%% of HP consumed in this skill use)", surges[0], want)
	}
	if surges[1] != 0 {
		t.Errorf("tap E Torrent Surge bonus %v, want 0 (no HP consumed in this skill use)", surges[1])
	}
}

// Suffusion HP Cost: 4% of Max HP at every level.
func TestTravelerHydroSuffusionCostIsFixedShareOfMaxHP(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.AetherHydro, testhelper.TestWeaponKey)
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	char := c.Player.ByIndex(idx)

	var drains []float64
	c.Events.Subscribe(event.OnPlayerHPDrain, func(args ...any) {
		di := args[0].(*info.DrainInfo)
		if di.Abil == "Suffusion" {
			drains = append(drains, di.Amount)
		}
	}, "drain-check")
	advanceCoreFrame(c)

	// full hold E
	c.Player.Exec(action.ActionSkill, keys.AetherHydro, map[string]int{"hold": 1})
	for range 600 {
		advanceCoreFrame(c)
	}
	if len(drains) < 2 {
		t.Fatalf("expected at least 2 Suffusion HP losses during a full hold, got %v", len(drains))
	}
	want := 0.04 * char.MaxHP()
	for i, got := range drains {
		if math.Abs(got-want) > 1e-6 {
			t.Errorf("Suffusion HP loss %v: got %v, want %v (4%% of Max HP %v)", i+1, got, want, char.MaxHP())
		}
	}
}
