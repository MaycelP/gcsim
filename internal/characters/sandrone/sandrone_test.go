package sandrone

import (
	"testing"
	"time"

	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/reactable"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func init() {
	testhelper.RegisterTestWeapon()
}

func newTestSandrone(t *testing.T) (*core.Core, *char) {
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
	c.Combat.DefaultTarget = e.Key()

	prof := testhelper.DefaultProfile(keys.Sandrone, testhelper.TestWeaponKey)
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
		t.Fatalf("character is not sandrone")
	}
	return c, s
}

// The 400% second Prism Shot needs Decoding Power above 50. Decode is stored as 10x.
func TestA1SkillBonusNeedsDecodeAbove50(t *testing.T) {
	_, s := newTestSandrone(t)
	s.AddStatus(reactable.PolestarFieldKey, 600, false)

	s.decode = 300 // 30 Decoding Power
	if got := s.a1OnSkillBonusMult(); got != 0 {
		t.Errorf("decode 30: expected no bonus, got %v", got)
	}
	s.decode = 500 // exactly 50 is not "greater than 50"
	if got := s.a1OnSkillBonusMult(); got != 0 {
		t.Errorf("decode 50: expected no bonus, got %v", got)
	}
	s.decode = 510 // 51 Decoding Power
	if got := s.a1OnSkillBonusMult(); got != 3.0 {
		t.Errorf("decode 51: expected bonus 3.0, got %v", got)
	}
}
