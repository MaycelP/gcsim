package characters

import (
	"strings"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/freminet"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// The level 4 replacement of the Normal Attack only lasts as long as Pers Timer.
func TestFreminetNoLv4ShatteringPressureAfterPersTimer(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Freminet, testhelper.TestWeaponKey)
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

	var abils []string
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		atk, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		abils = append(abils, atk.Info.Abil)
	}, "freminet-abils")

	char := c.Player.ByIndex(idx)
	p := map[string]int{}
	execWhenReady(t, c, action.ActionSkill, keys.Freminet, p)
	// 4 normal attacks raise Pers to Pressure Level 4
	for range 4 {
		execWhenReady(t, c, action.ActionAttack, keys.Freminet, p)
	}
	// let Pers Timer (10s) run out without using Shattering Pressure
	for range 700 {
		advanceCoreFrame(c)
	}
	if char.StatusIsActive("freminet-pers-time") {
		t.Fatalf("expecting Pers Timer to be over")
	}

	abils = nil
	execWhenReady(t, c, action.ActionAttack, keys.Freminet, p)
	for range 120 {
		advanceCoreFrame(c)
	}

	if len(abils) != 1 || abils[0] != "Normal 0" {
		t.Errorf("expecting a single Normal 0 hit after Pers Timer ended, got %v", abils)
	}
	for _, a := range abils {
		if strings.Contains(a, "Shattering Pressure") {
			t.Errorf("expecting no Shattering Pressure after Pers Timer ended, got %q", a)
		}
	}
}
