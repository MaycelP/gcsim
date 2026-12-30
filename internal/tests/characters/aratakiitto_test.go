package characters

import (
	"errors"
	"slices"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/itto"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

const ittoStrStackKey = "strStack"

type ittoStackTest struct {
	*core.Core
	t       *testing.T
	charged []string // charged attack hits so far
}

func newIttoStackTest(t *testing.T) *ittoStackTest {
	t.Helper()
	c, trg := makeCore(1)
	idx, err := c.AddChar(testhelper.DefaultProfile(keys.AratakiItto, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	advanceCoreFrame(c)

	s := &ittoStackTest{Core: c, t: t}
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if ok && ae.Info.AttackTag == attacks.AttackTagExtra {
			s.charged = append(s.charged, ae.Info.Abil)
		}
	}, "itto-charged-hits")
	return s
}

// do executes the action as soon as it is ready
func (s *ittoStackTest) do(a action.Action) {
	s.t.Helper()
	for range 1000 {
		if s.Player.CanQueueNextAction() {
			err := s.Player.Exec(a, keys.AratakiItto, map[string]int{})
			if err == nil {
				return
			}
			if !errors.Is(err, player.ErrActionNotReady) && !errors.Is(err, player.ErrPlayerNotReady) {
				s.t.Fatalf("unexpected error on %v: %v", a, err)
			}
		}
		advanceCoreFrame(s.Core)
	}
	s.t.Fatalf("%v never became ready", a)
}

func (s *ittoStackTest) wait(f int) {
	for range f {
		advanceCoreFrame(s.Core)
	}
}

func (s *ittoStackTest) expectStacks(want int, when string) {
	s.t.Helper()
	if got := s.Player.ActiveChar().Tag(ittoStrStackKey); got != want {
		s.t.Fatalf("expected %v Superlative Superstrength stacks %v, got %v", want, when, got)
	}
}

// "Superlative Superstrength Duration: 60.0s"
func TestIttoSuperlativeSuperstrengthExpires(t *testing.T) {
	s := newIttoStackTest(t)
	for range 4 {
		s.do(action.ActionAttack)
	}
	s.expectStacks(3, "after N4")
	s.wait(59 * 60)
	s.expectStacks(3, "59s after N4")
	s.wait(2 * 60)
	s.expectStacks(0, "61s after N4")

	// "If no stacks of Superlative Superstrength are available, Itto will perform a single
	// Saichimonji Slash."
	s.do(action.ActionCharge)
	s.wait(200)
	if want := []string{"Saichimonji Slash"}; !slices.Equal(s.charged, want) {
		t.Errorf("expected charged attack hits %v, got %v", want, s.charged)
	}
}

// "Max 5 stacks. Triggering this effect will refresh the current duration of any existing stacks."
func TestIttoSuperlativeSuperstrengthRefresh(t *testing.T) {
	s := newIttoStackTest(t)
	for range 8 {
		s.do(action.ActionAttack)
	}
	s.expectStacks(5, "after the second N4")
	s.wait(40 * 60)
	// already at 5 stacks: N2 can only refresh the duration
	s.do(action.ActionAttack)
	s.do(action.ActionAttack)
	s.expectStacks(5, "after N2 at max stacks")
	s.wait(59 * 60)
	s.expectStacks(5, "59s after N2 at max stacks")
	s.wait(2 * 60)
	s.expectStacks(0, "61s after N2 at max stacks")
}

// The stacks run out between two Arataki Kesagiri slashes: the next charged attack has no stacks
// available, so it has to be a Saichimonji Slash.
func TestIttoSuperlativeSuperstrengthExpiresDuringKesagiri(t *testing.T) {
	s := newIttoStackTest(t)
	for range 4 {
		s.do(action.ActionAttack)
	}
	s.wait(60*60 - 10)
	s.expectStacks(3, "right before they expire")
	s.do(action.ActionCharge)
	s.expectStacks(2, "after the first slash")
	s.do(action.ActionCharge)
	s.expectStacks(0, "at the second charged attack")
	s.wait(200)
	want := []string{"Arataki Kesagiri Combo Slash", "Saichimonji Slash"}
	if !slices.Equal(s.charged, want) {
		t.Errorf("expected charged attack hits %v, got %v", want, s.charged)
	}
}
