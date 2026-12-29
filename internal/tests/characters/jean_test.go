package characters

import (
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/jean"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// setupJean returns a core with Jean (at the given constellation) in slot 0 and, when
// withPartner is set, a second character in slot 1. Jean has used her burst at frame
// cast; the field appears 40f later and lasts 600f.
func setupJean(t *testing.T, cons int, withPartner bool) (*core.Core, int, *[]float64) {
	t.Helper()
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Jean, testhelper.TestWeaponKey)
	prof.Base.Cons = cons
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	if withPartner {
		if _, err := c.AddChar(testhelper.DefaultProfile(keys.Beidou, testhelper.TestWeaponKey)); err != nil {
			t.Fatalf("error adding char: %v", err)
		}
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	c.QueueParticle("system", 1000, attributes.NoElement, 0)
	advanceCoreFrame(c)
	taken := recordHPLoss(c)

	// execAction advances frames until the burst is ready; the cast frame is the one it ends on
	execAction(t, c, action.ActionBurst, keys.Jean)
	cast := c.F
	return c, cast, taken
}

// C6: Incoming DMG is decreased by 35% within the Field created by Dandelion Breeze.
// Upon leaving the Dandelion Field, this effect lasts for 3 attacks or 10s.
func TestJeanC6InFieldAndThreeHitsAfter(t *testing.T) {
	c, cast, taken := setupJean(t, 6, false)

	// before the field appears: no reduction
	advanceTo(c, cast+20)
	hitPlayer(c)
	// inside the field: 1000 * (1 - 0.35)
	advanceTo(c, cast+100)
	hitPlayer(c)
	advanceTo(c, cast+600)
	hitPlayer(c)
	// field is gone after 40 + 600 frames: the next 3 hits are still reduced, the 4th is not
	advanceTo(c, cast+700)
	hitPlayer(c)
	hitPlayer(c)
	advanceTo(c, cast+800)
	hitPlayer(c)
	hitPlayer(c)

	checkTakenAll(t, taken, []float64{1000, 650, 650, 650, 650, 650, 1000})
}

func TestJeanC6LingerEndsAfter10s(t *testing.T) {
	c, cast, taken := setupJean(t, 6, false)

	fieldEnd := cast + 40 + 600
	// the window is a 600 frame character status. A character status is still active on its
	// expiry frame, so fieldEnd+600 is the last frame inside it and fieldEnd+601 the first after
	advanceTo(c, fieldEnd+600)
	hitPlayer(c)
	advanceTo(c, fieldEnd+601)
	hitPlayer(c)

	checkTakenAll(t, taken, []float64{650, 1000})
}

// Sim assumption (not settled by the game text): swapping out counts as leaving the field, so
// the swapped-out character's 3 attacks / 10s window starts at the swap, not when the field ends.
func TestJeanC6SwappedOutCharacter(t *testing.T) {
	c, cast, taken := setupJean(t, 6, true)

	advanceTo(c, cast+100)
	execAction(t, c, action.ActionSwap, keys.Beidou)
	for c.Player.Active() != 1 {
		advanceCoreFrame(c)
	}
	swapped := c.F
	fieldEnd := cast + 40 + 600
	if swapped >= fieldEnd-100 {
		t.Fatalf("swap finished too late: %v", swapped)
	}
	// Jean comes back after the field has ended
	advanceTo(c, fieldEnd+10)
	execAction(t, c, action.ActionSwap, keys.Jean)
	for c.Player.Active() != 0 {
		advanceCoreFrame(c)
	}
	if c.F >= swapped+600 {
		t.Fatalf("swap back finished too late: %v", c.F)
	}
	// last frame of the 10s that started when Jean swapped out: reduced
	advanceTo(c, swapped+600)
	hitPlayer(c)
	// one frame later the window is over, although the field ended less than 10s ago
	advanceTo(c, swapped+601)
	hitPlayer(c)
	if c.F >= fieldEnd+600 {
		t.Fatalf("last hit is not within 10s of the field ending")
	}

	checkTakenAll(t, taken, []float64{650, 1000})
}

func TestJeanC6LeavingFieldByMoving(t *testing.T) {
	c, cast, taken := setupJean(t, 6, false)

	advanceTo(c, cast+100)
	// field radius is 6 around the cast position
	c.Combat.Player().SetPos(info.Point{X: 0, Y: 20})
	for range 4 {
		hitPlayer(c)
	}
	// back inside the field: reduced again
	c.Combat.Player().SetPos(info.Point{X: 0, Y: 0})
	hitPlayer(c)

	checkTakenAll(t, taken, []float64{650, 650, 650, 1000, 650})
}

func TestJeanC6SwappedInCharacter(t *testing.T) {
	c, cast, taken := setupJean(t, 6, true)

	advanceTo(c, cast+100)
	execAction(t, c, action.ActionSwap, keys.Beidou)
	for c.Player.Active() != 1 {
		advanceCoreFrame(c)
	}
	if c.F >= cast+40+600 {
		t.Fatalf("swap finished after the field ended")
	}
	// the swapped-in character stands in the field
	hitPlayer(c)
	// after the field ends they keep the reduction for 3 hits
	advanceTo(c, cast+700)
	for range 4 {
		hitPlayer(c)
	}

	checkTakenAll(t, taken, []float64{650, 650, 650, 650, 1000})
}

// Below C6 incoming damage is unchanged
func TestJeanBelowC6NoReduction(t *testing.T) {
	c, cast, taken := setupJean(t, 5, false)

	advanceTo(c, cast+100)
	hitPlayer(c)
	advanceTo(c, cast+700)
	hitPlayer(c)

	checkTakenAll(t, taken, []float64{1000, 1000})
}

// The 10s window after leaving the field is a character status, so hitlag on that character
// extends it like other character buffs
func TestJeanC6LingerExtendedByHitlag(t *testing.T) {
	c, cast, taken := setupJean(t, 6, false)

	fieldEnd := cast + 40 + 600
	advanceTo(c, fieldEnd+10)
	// freezes Jean for ceil(60 * (1 - 0.01)) = 60 frames
	c.Player.ByIndex(0).ApplyHitlag(0.01, 60)
	// without hitlag the window would end at fieldEnd+600
	advanceTo(c, fieldEnd+620)
	hitPlayer(c)
	advanceTo(c, fieldEnd+680)
	hitPlayer(c)

	checkTakenAll(t, taken, []float64{650, 1000})
}

// Dehya's Redmane's Blood emits OnPlayerHit directly, without going through the player's damage
// calculation. It counts as one of the 3 attacks after leaving the field.
func TestJeanC6RedmanesBloodCountsAsAttack(t *testing.T) {
	c, cast, taken := setupJean(t, 6, false)

	advanceTo(c, cast+700)
	ae := &info.AttackEvent{
		Info: info.AttackInfo{
			ActorIndex: c.Player.Active(),
			Abil:       "Redmane's Blood",
			FlatDmg:    100,
		},
		Pattern: combat.NewSingleTargetHit(c.Combat.Player().Key()),
	}
	c.Combat.Events.Emit(event.OnPlayerHit, c.Player.Active(), ae)
	for range 3 {
		hitPlayer(c)
	}

	checkTakenAll(t, taken, []float64{650, 650, 1000})
}
