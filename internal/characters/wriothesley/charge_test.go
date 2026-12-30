package wriothesley

import (
	"testing"
	"time"

	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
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

func advance(c *core.Core, frames int) {
	for range frames {
		c.F++
		c.Tick()
	}
}

// makeWrioWith builds a one-enemy core with Wriothesley, with a hook to edit the profile.
func makeWrioWith(t *testing.T, edit func(p *info.CharacterProfile)) (*core.Core, *char) {
	t.Helper()
	c, _ := core.New(core.Opt{
		Seed:  time.Now().Unix(),
		Debug: true,
	})
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
	e := enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 0, Y: 0, R: 1},
	})
	c.Combat.AddEnemy(e)
	prof := testhelper.DefaultProfile(keys.Wriothesley, testhelper.TestWeaponKey)
	edit(&prof)
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = e.Key()
	return c, c.Player.ByIndex(idx).Character.(*char)
}

// recordHits returns a pointer to the list of ability names that damaged an enemy.
func recordHits(c *core.Core) *[]string {
	hits := &[]string{}
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		*hits = append(*hits, atk.Info.Abil)
	}, "test-record-hits")
	return hits
}

// The Charged Attack is part of the Normal Attack talent and does not need the first
// Ascension Talent.
func TestChargeAttackBeforeFirstAscension(t *testing.T) {
	c, wrio := makeWrioWith(t, func(p *info.CharacterProfile) {
		p.Base.Level = 20
		p.Base.MaxLevel = 20
	})
	if wrio.Base.Ascension != 0 {
		t.Fatalf("expected ascension 0 at 20/20, got %v", wrio.Base.Ascension)
	}
	hits := recordHits(c)

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("charged attack at ascension 0 panicked: %v", r)
		}
	}()

	if _, err := wrio.ChargeAttack(nil); err != nil {
		t.Fatalf("charge: %v", err)
	}
	advance(c, chargeHitmark+5)

	if len(*hits) != 1 || (*hits)[0] != "Charge Attack" {
		t.Errorf("expected exactly one plain Charge Attack hit at ascension 0, got %v", *hits)
	}
}
