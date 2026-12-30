package characters

import (
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/vodyanitsa"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// The Song of Ages Past DMG Bonus (48% at Lv1) is a damage ratio on the Burst's
// 45.6768% Max HP.
func TestVodyanitsaBurstSongBonusMultiplies(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Vodyanitsa, testhelper.TestWeaponKey)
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

	var mults []float64
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.Abil == "Sink With Thee" {
			mults = append(mults, atk.Info.Mult)
		}
	}, "burst-check")
	advanceCoreFrame(c)

	// burst outside Song of Ages Past
	c.Player.Exec(action.ActionBurst, keys.Vodyanitsa, make(map[string]int))
	for range 200 {
		advanceCoreFrame(c)
	}
	// skill to enter Song of Ages Past, then burst
	c.Player.Exec(action.ActionSkill, keys.Vodyanitsa, make(map[string]int))
	for range 100 {
		advanceCoreFrame(c)
	}
	char.ResetActionCooldown(action.ActionBurst)
	c.Player.Exec(action.ActionBurst, keys.Vodyanitsa, make(map[string]int))
	for range 200 {
		advanceCoreFrame(c)
	}

	if len(mults) != 2 {
		t.Fatalf("expected 2 burst hits, got %v", len(mults))
	}
	if math.Abs(mults[0]-0.456768) > 1e-9 {
		t.Errorf("burst outside Song: mult %v, want 0.456768", mults[0])
	}
	if want := 0.456768 * (1 + 0.48); math.Abs(mults[1]-want) > 1e-9 {
		t.Errorf("burst in Song: mult %v, want %v", mults[1], want)
	}
}
