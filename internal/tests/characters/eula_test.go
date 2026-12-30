package characters

import (
	"testing"
	"time"

	_ "github.com/genshinsim/gcsim/internal/characters/eula"
	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// C4: the bonus is on the Lightfall Sword hit, not the burst's initial hit.
func TestEulaC4LightfallBonus(t *testing.T) {
	c, _ := core.New(core.Opt{
		Seed:       time.Now().Unix(),
		Debug:      true,
		DamageMode: true,
	})
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
	trg := enemy.New(c, info.EnemyProfile{
		Level:  100,
		HP:     1e9,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 0, Y: 0, R: 1},
	})
	c.Combat.AddEnemy(trg)

	prof := testhelper.DefaultProfile(keys.Eula, testhelper.TestWeaponKey)
	prof.Base.Cons = 4
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg.Key()
	advanceCoreFrame(c)

	// bring the target below 50% hp with sim-sourced flat damage (no attack mods involved)
	for i := 0; trg.HP()/trg.MaxHP() >= 0.5; i++ {
		if i > 1000 {
			t.Fatalf("could not bring target below 50%% hp, at %v", trg.HP()/trg.MaxHP())
		}
		c.QueueAttackEvent(&info.AttackEvent{
			Info: info.AttackInfo{
				ActorIndex:  idx,
				Abil:        "test hp drop",
				AttackTag:   attacks.AttackTagNone,
				Element:     attributes.Physical,
				FlatDmg:     1e8,
				SourceIsSim: true,
			},
			Pattern:     combat.NewSingleTargetHit(trg.Key()),
			Snapshot:    info.Snapshot{CharLvl: 90},
			SourceFrame: c.F,
		}, 0)
		advanceCoreFrame(c)
	}

	eula := c.Player.ByIndex(idx)
	bonus := func(abil string) float64 {
		atk := &info.AttackEvent{
			Info: info.AttackInfo{
				ActorIndex: idx,
				Abil:       abil,
				AttackTag:  attacks.AttackTagElementalBurst,
				Element:    attributes.Physical,
			},
		}
		eula.ApplyAttackMods(atk, trg)
		return atk.Snapshot.Stats[attributes.DmgP]
	}

	if got := bonus("Glacial Illumination (Lightfall)"); got != 0.25 {
		t.Errorf("expecting Lightfall Sword to get 25%% dmg bonus below 50%% hp, got %v", got)
	}
	if got := bonus("Glacial Illumination (Initial)"); got != 0 {
		t.Errorf("expecting burst initial hit to get no C4 dmg bonus, got %v", got)
	}
}
