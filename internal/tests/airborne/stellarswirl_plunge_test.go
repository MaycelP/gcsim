package airborne

import (
	"errors"
	"testing"
	"time"

	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/enemy"

	// we import simulation like this so that every character is registered
	_ "github.com/genshinsim/gcsim/pkg/simulation"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

type airborneSetup func(c *core.Core)

// Every character that can plunge from a Xianyun-boosted jump must also plunge from a
// Stellar Swirl-boosted one (player.AirborneStellarSwirl), where only plunges are allowed.
func TestStellarSwirlJumpAllowsPlunge(t *testing.T) {
	xianyun := func(c *core.Core) {
		c.Player.ActiveChar().AddStatus(player.XianyunAirborneBuff, 5*60, false)
	}
	stellarSwirl := func(c *core.Core) {
		c.Status.Add(player.StellarSwirlAirborneBuff, 5*60)
	}

	for k := range core.NewCharFuncMap {
		for _, plunge := range []action.Action{action.ActionLowPlunge, action.ActionHighPlunge} {
			if err := jumpThenPlunge(t, k, plunge, xianyun); err != nil {
				// this character cannot plunge from a boosted jump at all
				continue
			}
			if err := jumpThenPlunge(t, k, plunge, stellarSwirl); err != nil {
				t.Errorf("%v: %v after a Stellar Swirl boosted jump failed: %v", k, plunge, err)
			}
		}
	}
}

func jumpThenPlunge(t *testing.T, k keys.Char, plunge action.Action, setup airborneSetup) error {
	t.Helper()
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(k, keys.DullBlade)
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("%v: error adding char: %v", k, err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("%v: error initializing core: %v", k, err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	advanceCoreFrame(c)

	setup(c)

	p := make(map[string]int)
	if err := execWhenReady(c, action.ActionJump, k, p); err != nil {
		return err
	}
	for !c.Player.CanQueueNextAction() {
		advanceCoreFrame(c)
		if c.F > 1000 {
			t.Fatalf("%v: jump did not finish", k)
		}
	}
	return execWhenReady(c, plunge, k, p)
}

func execWhenReady(c *core.Core, a action.Action, k keys.Char, p map[string]int) error {
	for range 1000 {
		err := c.Player.Exec(a, k, p)
		switch {
		case errors.Is(err, player.ErrActionNotReady), errors.Is(err, player.ErrPlayerNotReady), errors.Is(err, player.ErrActionNoOp):
			advanceCoreFrame(c)
		default:
			return err
		}
	}
	return errors.New("action never became ready")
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
