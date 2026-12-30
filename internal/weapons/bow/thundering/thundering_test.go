package thundering

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func init() {
	testhelper.RegisterTestCharacter()
}

func makeChar(t *testing.T, refine int) (*character.CharWrapper, *enemy.Enemy) {
	t.Helper()
	c, err := core.New(core.Opt{Seed: 1, Debug: true})
	if err != nil {
		t.Fatalf("error creating core: %v", err)
	}
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
	e := enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 0, Y: 0, R: 1},
	})
	c.Combat.AddEnemy(e)

	p := testhelper.DefaultProfile(testhelper.TestCharKey, keys.ThunderingPulse)
	p.Weapon.Refine = refine
	p.Weapon.Level = 90
	p.Weapon.MaxLevel = 90
	idx, err := c.AddChar(p)
	if err != nil {
		t.Fatalf("error adding character: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	return c.Player.ByIndex(idx), e
}

// Rule by Thunder's ATK% is unconditional: it must be part of the wearer's own ATK
// (TotalAtk), not only of their hits.
func TestThunderingPulseATKIsACharacterStat(t *testing.T) {
	const eps = 1e-9
	for refine := 1; refine <= 5; refine++ {
		want := 0.15 + 0.05*float64(refine)
		char, trg := makeChar(t, refine)

		stats := char.SelectStat(false, attributes.BaseATK, attributes.ATKP, attributes.ATK)
		if math.Abs(stats[attributes.ATKP]-want) > eps {
			t.Errorf("R%v: expected character ATK%% of %v from Thundering Pulse, got %v", refine, want, stats[attributes.ATKP])
		}
		base := stats[attributes.BaseATK]
		if base <= 0 {
			t.Fatalf("R%v: expected a positive base ATK, got %v", refine, base)
		}
		wantAtk := base*(1+want) + stats[attributes.ATK]
		if got := char.TotalAtk(); math.Abs(got-wantAtk) > 1e-6 {
			t.Errorf("R%v: expected total ATK %v (base %v x %v), got %v", refine, wantAtk, base, 1+want, got)
		}

		// the per-hit modifier carries only the Normal Attack DMG bonus, not the ATK% again
		for _, tag := range []attacks.AttackTag{attacks.AttackTagNormal, attacks.AttackTagExtra} {
			atk := &info.AttackEvent{
				Info: info.AttackInfo{ActorIndex: char.Index(), AttackTag: tag},
			}
			char.ApplyAttackMods(atk, trg)
			if got := atk.Snapshot.Stats[attributes.ATKP]; math.Abs(got) > eps {
				t.Errorf("R%v: expected no ATK%% added on hit (tag %v), got %v", refine, tag, got)
			}
		}
	}
}
