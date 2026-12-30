package characters

import (
	"testing"
	"time"

	_ "github.com/genshinsim/gcsim/internal/characters/dori"
	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// doriSkillCDReduction has Dori (optionally after her Burst) use her skill and
// then trigger Overloaded as the active character. It returns by how many
// frames that reaction reduced the skill's cooldown.
func doriSkillCDReduction(t *testing.T, burst bool) int {
	t.Helper()
	c, _ := core.New(core.Opt{
		Seed:  time.Now().Unix(),
		Debug: true,
	})
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
	trg := enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 0, Y: 0, R: 1},
	})
	c.Combat.AddEnemy(trg)

	idx, err := c.AddChar(testhelper.DefaultProfile(keys.Dori, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg.Key()
	advanceCoreFrame(c)

	dori := c.Player.ByIndex(idx)
	exec := func(a action.Action) {
		p := make(map[string]int)
		for range 1000 {
			if c.Player.ReadyCheck(a, keys.Dori, p) == nil {
				if err := c.Player.Exec(a, keys.Dori, p); err != nil {
					t.Fatalf("error executing %v: %v", a, err)
				}
				return
			}
			advanceCoreFrame(c)
		}
		t.Fatalf("%v never became ready", a)
	}

	if burst {
		dori.AddEnergy("test", 1000)
		exec(action.ActionBurst)
		for range 60 {
			advanceCoreFrame(c)
		}
	}
	exec(action.ActionSkill)
	for range 30 {
		advanceCoreFrame(c)
	}

	before := dori.Cooldown(action.ActionSkill)
	c.Events.Emit(event.OnOverload, trg, &info.AttackEvent{
		Info: info.AttackInfo{
			ActorIndex: idx,
			Abil:       "overload",
		},
	})
	return before - dori.Cooldown(action.ActionSkill)
}

// The reaction only reduces the skill CD while the Jinni (Burst) is out.
func TestDoriA1NeedsJinni(t *testing.T) {
	if got := doriSkillCDReduction(t, false); got != 0 {
		t.Errorf("expected no skill CD reduction from a reaction without the Jinni, got %v frames", got)
	}
}

func TestDoriA1ReducesSkillCDWithJinni(t *testing.T) {
	if got := doriSkillCDReduction(t, true); got != 60 {
		t.Errorf("expected a reaction of the character connected to the Jinni to reduce the skill CD by 60 frames, got %v", got)
	}
}
