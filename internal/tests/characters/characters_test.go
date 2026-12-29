package characters

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func init() {
	testhelper.RegisterTestCharacter()
	testhelper.RegisterTestWeapon()
}

func makeCore(trgCount int) (*core.Core, []*enemy.Enemy) {
	c, _ := core.New(core.Opt{
		Seed:  time.Now().Unix(),
		Debug: true,
	})
	a := avatar.New(c, info.Point{X: 0, Y: 0}, 1)
	c.Combat.SetPlayer(a)
	var trgs []*enemy.Enemy

	for range trgCount {
		e := enemy.New(c, info.EnemyProfile{
			Level:  100,
			Resist: make(map[attributes.Element]float64),
			Pos: info.Coord{
				X: 0,
				Y: 0,
				R: 1,
			},
		})
		trgs = append(trgs, e)
		c.Combat.AddEnemy(e)
	}

	c.Player.SetActive(0)

	return c, trgs
}

func advanceCoreFrame(c *core.Core) {
	c.F++
	c.Tick()
}

// advanceTo advances the core until frame f
func advanceTo(c *core.Core, f int) {
	for c.F < f {
		advanceCoreFrame(c)
	}
}

// execAction executes an action for a character, advancing frames until it is ready
func execAction(t *testing.T, c *core.Core, a action.Action, k keys.Char) {
	t.Helper()
	for range 1000 {
		err := c.Player.Exec(a, k, map[string]int{})
		switch {
		case errors.Is(err, player.ErrActionNotReady) || errors.Is(err, player.ErrPlayerNotReady) || errors.Is(err, player.ErrActionNoOp):
			advanceCoreFrame(c)
		case err == nil:
			return
		default:
			t.Fatalf("encountered unexpected error: %v", err)
		}
	}
	t.Fatalf("action %v for %v never became ready", a, k)
}

const testHitAbil = "test-incoming-hit"

// hitPlayer deals a flat 1000, def-ignoring hit to the active character, the same way the
// "hurt" config option does
func hitPlayer(c *core.Core) {
	ai := info.AttackInfo{
		ActorIndex:       c.Player.Active(),
		Abil:             testHitAbil,
		AttackTag:        attacks.AttackTagNone,
		ICDTag:           attacks.ICDTagNone,
		ICDGroup:         attacks.ICDGroupDefault,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          attributes.Physical,
		FlatDmg:          1000,
		IgnoreDefPercent: 1,
	}
	ap := combat.NewSingleTargetHit(c.Combat.Player().Key())
	ap.SkipTargets[info.TargettablePlayer] = false
	ap.SkipTargets[info.TargettableEnemy] = true
	ap.SkipTargets[info.TargettableGadget] = true
	c.QueueAttack(ai, ap, -1, 0)
}

// recordHPLoss records the HP each hitPlayer hit takes from a character (after shields)
func recordHPLoss(c *core.Core) *[]float64 {
	var taken []float64
	c.Events.Subscribe(event.OnPlayerPreHPDrain, func(args ...any) {
		di, ok := args[0].(*info.DrainInfo)
		if !ok || di.Abil != testHitAbil {
			return
		}
		taken = append(taken, di.Amount)
	}, "test-record-hp-loss")
	return &taken
}

// checkTakenAll checks the HP lost by each recorded hit
func checkTakenAll(t *testing.T, taken *[]float64, want []float64) {
	t.Helper()
	if len(*taken) != len(want) {
		t.Fatalf("expected %v hits to drain HP, got %v (%v)", len(want), len(*taken), *taken)
	}
	for i, w := range want {
		if math.Abs((*taken)[i]-w) > 1e-6 {
			t.Errorf("hit %v: expected %v HP lost, got %v", i, w, (*taken)[i])
		}
	}
}
