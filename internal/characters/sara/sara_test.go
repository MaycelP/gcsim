package sara

import (
	"testing"
	"time"

	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func init() {
	testhelper.RegisterTestWeapon()
}

// newTestSara makes a core with Sara at (0, 0) and one enemy at enemyPos.
func newTestSara(t *testing.T, level, maxLevel, cons int, enemyPos info.Coord) (*core.Core, *char) {
	t.Helper()
	c, _ := core.New(core.Opt{
		Seed:  time.Now().Unix(),
		Debug: true,
	})
	a := avatar.New(c, info.Point{X: 0, Y: 0}, 1)
	c.Combat.SetPlayer(a)
	e := enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    enemyPos,
	})
	c.Combat.AddEnemy(e)
	c.Combat.DefaultTarget = e.Key()

	prof := testhelper.DefaultProfile(keys.KujouSara, testhelper.TestWeaponKey)
	prof.Base.Level = level
	prof.Base.MaxLevel = maxLevel
	prof.Base.Cons = cons
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	s, ok := c.Player.ByIndex(idx).Character.(*char)
	if !ok {
		t.Fatalf("character is not sara")
	}
	return c, s
}

func advanceFrame(c *core.Core) {
	c.F++
	c.Tick()
}

// hitFrames records the frame of the first enemy hit of every ability name.
func hitFrames(c *core.Core) map[string]int {
	hits := make(map[string]int)
	c.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if _, seen := hits[ae.Info.Abil]; !seen {
			hits[ae.Info.Abil] = c.F
		}
	}, "sara-test-hits")
	return hits
}

// The Crowfeather does not need the 1st Ascension Passive.
func TestCrowfeatherWithoutA1(t *testing.T) {
	c, s := newTestSara(t, 20, 20, 0, info.Coord{X: 0, Y: 3, R: 1})
	if s.Base.Ascension != 0 {
		t.Fatalf("expected ascension 0, got %v", s.Base.Ascension)
	}
	hits := hitFrames(c)

	if _, err := s.Skill(map[string]int{}); err != nil {
		t.Fatalf("skill failed: %v", err)
	}
	if _, err := s.Aimed(map[string]int{"hold": attacks.AimParamLv1}); err != nil {
		t.Fatalf("aimed shot failed: %v", err)
	}
	for range 300 {
		advanceFrame(c)
	}

	// without the passive the shot keeps its full charge time
	if got, want := hits["Fully-Charged Aimed Shot"], aimedHitmarks[1]+10; got != want {
		t.Errorf("expected the full-length aimed shot to hit at %v, got %v (hits: %v)", want, got, hits)
	}
	if _, ok := hits["Tengu Juurai: Ambush"]; !ok {
		t.Errorf("expected Tengu Juurai: Ambush from the Crowfeather at ascension 0, hits: %v", hits)
	}
	if c.Status.Duration(coverKey) > 0 {
		t.Errorf("expected Crowfeather Cover to be consumed by the fully-charged shot")
	}
}
