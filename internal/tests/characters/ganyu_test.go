package characters

import (
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/ganyu"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// C1: "Charge Level 2 Frostflake Arrows or Frostflake Arrow Blooms decrease
// opponents' Cryo RES by 15% for 6s upon hit."
func TestGanyuC1CryoResShredLasts6s(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Ganyu, testhelper.TestWeaponKey)
	prof.Base.Cons = 1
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

	bloomFrame := -1
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		atk, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if atk.Info.Abil == "Frostflake Arrow Bloom" {
			bloomFrame = c.F
		}
	}, "ganyu-bloom")

	execWhenReady(t, c, action.ActionAim, keys.Ganyu, map[string]int{})
	for bloomFrame < 0 && c.F < 600 {
		advanceCoreFrame(c)
	}
	if bloomFrame < 0 {
		t.Fatalf("expecting Frostflake Arrow Bloom to hit")
	}
	// let the bloom's callbacks run
	advanceCoreFrame(c)
	if !trg[0].ResistModIsActive("ganyu-c1") {
		t.Fatalf("expecting ganyu-c1 cryo res shred after the bloom hit")
	}

	// 5.5s after the bloom hit the 6s shred must still be active
	for c.F < bloomFrame+330 {
		advanceCoreFrame(c)
	}
	if !trg[0].ResistModIsActive("ganyu-c1") {
		t.Errorf("expecting ganyu-c1 to still be active 5.5s after the bloom hit")
	}

	// and gone a little after 6s
	for c.F < bloomFrame+400 {
		advanceCoreFrame(c)
	}
	if trg[0].ResistModIsActive("ganyu-c1") {
		t.Errorf("expecting ganyu-c1 to have expired 6.67s after the bloom hit")
	}
}
