package characters

import (
	"math"
	"testing"
	"time"

	_ "github.com/genshinsim/gcsim/internal/characters/dehya"
	_ "github.com/genshinsim/gcsim/internal/characters/hutao"
	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// dehyaHPAfterHit puts Dehya (active) in a party with Hu Tao at the given
// constellation, hits Dehya for 70% of her Max HP and returns her HP ratio.
func dehyaHPAfterHit(t *testing.T, hutaoCons int) float64 {
	t.Helper()
	c, _ := core.New(core.Opt{
		Seed:  time.Now().Unix(),
		Debug: true,
	})
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
	trg := enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 100, Y: 100, R: 1},
	})
	c.Combat.AddEnemy(trg)

	if _, err := c.AddChar(testhelper.DefaultProfile(keys.Dehya, testhelper.TestWeaponKey)); err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	hutao := testhelper.DefaultProfile(keys.HuTao, testhelper.TestWeaponKey)
	hutao.Base.Cons = hutaoCons
	if _, err := c.AddChar(hutao); err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(0)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg.Key()
	for range 5 {
		advanceCoreFrame(c)
	}

	dehya := c.Player.ByIndex(0)
	c.Player.Drain(info.DrainInfo{
		ActorIndex: 0,
		Abil:       "test hit",
		Amount:     0.7 * dehya.MaxHP(),
		External:   true,
	})
	return dehya.CurrentHPRatio()
}

// Dehya's A4 heal does not depend on who else is in the party.
func TestDehyaA4HealsWithC6HuTaoInParty(t *testing.T) {
	if r := dehyaHPAfterHit(t, 0); math.Abs(r-0.5) > 0.01 {
		t.Errorf("with C0 Hu Tao: expected Stalwart and True to heal Dehya from 30%% to 50%% HP, got HP ratio %v", r)
	}
	if r := dehyaHPAfterHit(t, 6); math.Abs(r-0.5) > 0.01 {
		t.Errorf("with C6 Hu Tao: expected Stalwart and True to heal Dehya from 30%% to 50%% HP, got HP ratio %v", r)
	}
}
