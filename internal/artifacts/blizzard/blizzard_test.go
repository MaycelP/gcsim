package blizzard

import (
	"testing"
	"time"

	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func init() {
	testhelper.RegisterTestCharacter()
	testhelper.RegisterTestWeapon()
}

func makeCore(t *testing.T, charCount int) (*core.Core, *enemy.Enemy) {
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
		Pos:    info.Coord{X: 0, Y: 0, R: 1},
	})
	c.Combat.AddEnemy(e)

	for range charCount {
		prof := testhelper.DefaultProfile(testhelper.TestCharKey, testhelper.TestWeaponKey)
		if _, err := c.AddChar(prof); err != nil {
			t.Fatalf("error adding char: %v", err)
		}
	}
	c.Player.SetActive(0)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	return c, e
}

func contribCR(c *core.Core, e *enemy.Enemy, actor int) float64 {
	ae := info.AttackEvent{
		Info: info.AttackInfo{
			ActorIndex: actor,
			Element:    attributes.Electro,
		},
		Snapshot: info.Snapshot{},
	}
	c.Events.Emit(event.OnSpecialReactionContrib, e, &ae)
	return ae.Snapshot.Stats[attributes.CR]
}

// 4pc: only the wearer's own Lunar/Stellar contributions gain the CRIT Rate.
func TestBlizzard4pcContribOnlyBuffsWearer(t *testing.T) {
	c, e := makeCore(t, 2)
	wearer := c.Player.ByIndex(0)
	if _, err := NewSet(c, wearer, 4, nil); err != nil {
		t.Fatalf("error creating set: %v", err)
	}

	e.AttachOrRefill(&info.AttackEvent{
		Info: info.AttackInfo{
			ActorIndex: 0,
			Element:    attributes.Cryo,
			Durability: 25,
		},
	})
	if !e.AuraContains(attributes.Cryo) {
		t.Fatalf("expected enemy to be affected by Cryo")
	}

	if cr := contribCR(c, e, 0); cr != 0.2 {
		t.Errorf("wearer contribution CR: expected 0.2, got %v", cr)
	}
	if cr := contribCR(c, e, 1); cr != 0 {
		t.Errorf("non-wearer contribution CR: expected 0, got %v", cr)
	}
}
