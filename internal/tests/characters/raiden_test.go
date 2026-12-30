package characters

import (
	"errors"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/beidou"
	_ "github.com/genshinsim/gcsim/internal/characters/raiden"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// raidenMakeCore: Raiden in slot 0 (active), Beidou in slot 1, both at full Energy.
func raidenMakeCore(t *testing.T, cons int) (*core.Core, *character.CharWrapper, *character.CharWrapper) {
	t.Helper()
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.RaidenShogun, testhelper.TestWeaponKey)
	prof.Base.Cons = cons
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding raiden: %v", err)
	}
	bidx, err := c.AddChar(testhelper.DefaultProfile(keys.Beidou, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding beidou: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	c.QueueParticle("system", 1000, attributes.NoElement, 0)
	advanceCoreFrame(c)
	return c, c.Player.ByIndex(idx), c.Player.ByIndex(bidx)
}

func raidenExec(t *testing.T, c *core.Core, a action.Action, p map[string]int) {
	t.Helper()
	for range 2000 {
		err := c.Player.ReadyCheck(a, keys.RaidenShogun, p)
		if err == nil {
			err = c.Player.Exec(a, keys.RaidenShogun, p)
		}
		if err == nil {
			return
		}
		if errors.Is(err, player.ErrActionNotReady) || errors.Is(err, player.ErrPlayerNotReady) || errors.Is(err, player.ErrActionNoOp) {
			advanceCoreFrame(c)
			continue
		}
		t.Fatalf("encountered unexpected error: %v", err)
	}
	t.Fatalf("action %v never became ready", a)
}

// Musou Isshin plunge hits restore Energy, and at C6 reduce other members' Burst CD.
func TestRaidenMusouIsshinPlungeRestoresEnergyAndTriggersC6(t *testing.T) {
	for _, tc := range []struct {
		name string
		act  action.Action
		p    map[string]int
		// frames to advance after the action starts before checking
		wait int
	}{
		{name: "low plunge", act: action.ActionLowPlunge, wait: 70},
		{name: "high plunge", act: action.ActionHighPlunge, wait: 70},
		// the collision hit lands at frame 43, the low plunge hit at 49
		{name: "plunge collision", act: action.ActionLowPlunge, p: map[string]int{"collision": 1}, wait: 45},
	} {
		c, _, beidou := raidenMakeCore(t, 6)
		raidenExec(t, c, action.ActionBurst, nil)
		// wait out the Musou no Hitotachi slash
		for range 115 {
			advanceCoreFrame(c)
		}

		// only a hit in the Musou Isshin state can move these two from here
		beidou.Energy = 0
		beidou.SetCD(action.ActionBurst, 1200)

		if err := c.Player.SetAirborne(player.AirborneXianyun); err != nil {
			t.Fatalf("%v: %v", tc.name, err)
		}
		raidenExec(t, c, tc.act, tc.p)
		cd := beidou.Cooldown(action.ActionBurst)
		for range tc.wait {
			advanceCoreFrame(c)
		}

		if beidou.Energy <= 0 {
			t.Errorf("%v: expected the Musou Isshin hit to restore Energy to the party, got %v", tc.name, beidou.Energy)
		}
		if got, want := beidou.Cooldown(action.ActionBurst), cd-tc.wait-60; got != want {
			t.Errorf("%v: expected C6 to cut Beidou's burst CD by 1s (%v frames left), got %v", tc.name, want, got)
		}
	}
}

// Resolve excludes only Raiden's own burst, not Energy drained while she is active.
func TestRaidenResolveFromBurstDrainedWhileSheIsActive(t *testing.T) {
	// Returns each Musou no Hitotachi multiplier; the first cast uses up the Resolve
	// from the test setup.
	run := func(beidouBurst bool) []float64 {
		c, raiden, beidou := raidenMakeCore(t, 0)
		var mults []float64
		c.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
			ae := args[1].(*info.AttackEvent)
			if ae.Info.Abil == "Musou Shinsetsu" {
				mults = append(mults, ae.Info.Mult)
			}
		}, "test-musou-mult")

		for i := range 3 {
			if beidouBurst && i == 2 {
				// Beidou's burst Energy is drained while Raiden is on the field
				beidou.ConsumeEnergy(1)
				for range 5 {
					advanceCoreFrame(c)
				}
			}
			raiden.Energy = raiden.EnergyMax
			raidenExec(t, c, action.ActionBurst, nil)
			for range 120 {
				advanceCoreFrame(c)
			}
		}
		if len(mults) != 3 {
			t.Fatalf("expected 3 Musou no Hitotachi hits, got %v", len(mults))
		}
		return mults
	}

	base := run(false)
	if base[2] != base[1] {
		t.Errorf("expected no Resolve from the Raiden Shogun's own burst, multiplier went from %v to %v", base[1], base[2])
	}
	with := run(true)
	if with[2] <= base[2] {
		t.Errorf("expected Resolve from Beidou's burst to raise the Musou no Hitotachi multiplier above %v, got %v", base[2], with[2])
	}
}
