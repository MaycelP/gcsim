package characters

import (
	"errors"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/ineffa"
	_ "github.com/genshinsim/gcsim/internal/characters/jahoda"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// The robots deal 100% of their DMG without A1's Pyro enhancement, which raises
// it to 130%.
func TestJahodaRobotDealsDamageWithoutPyroA1(t *testing.T) {
	// max level 20 is Ascension 0 (no A1), max level 90 is Ascension 6
	for _, maxLvl := range []int{20, 90} {
		c, trg := makeCore(1)
		prof := testhelper.DefaultProfile(keys.Jahoda, testhelper.TestWeaponKey)
		prof.Base.Level = maxLvl
		prof.Base.MaxLevel = maxLvl
		prof.Stats[attributes.ATK] = 1000
		idx, err := c.AddChar(prof)
		if err != nil {
			t.Fatalf("error adding char: %v", err)
		}
		// a second Moonsign character (Electro, not Pyro) so the robots attack
		if _, err := c.AddChar(testhelper.DefaultProfile(keys.Ineffa, testhelper.TestWeaponKey)); err != nil {
			t.Fatalf("error adding char: %v", err)
		}
		c.Player.SetActive(idx)
		if err := c.Init(); err != nil {
			t.Fatalf("error initializing core: %v", err)
		}
		c.Combat.DefaultTarget = trg[0].Key()
		c.QueueParticle("system", 1000, attributes.NoElement, 0)
		advanceCoreFrame(c)

		hydro := &info.AttackEvent{Info: info.AttackInfo{Element: attributes.Hydro, Durability: 25}}
		robotHits := 0
		robotDmg := 0.0
		c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
			ae, ok := args[1].(*info.AttackEvent)
			if !ok {
				return
			}
			if ae.Info.Abil == "Purrsonal Coordinated Assistance Robot DMG" {
				robotHits++
				robotDmg += args[2].(float64)
			}
		}, "jahoda-robot-dmg")

		for f := 0; ; f++ {
			if f > 2000 {
				t.Fatalf("burst never executed")
			}
			trg[0].AttachOrRefill(hydro)
			err := c.Player.Exec(action.ActionBurst, keys.Jahoda, map[string]int{})
			if err == nil {
				break
			}
			if errors.Is(err, player.ErrActionNotReady) || errors.Is(err, player.ErrPlayerNotReady) || errors.Is(err, player.ErrActionNoOp) {
				advanceCoreFrame(c)
				continue
			}
			t.Fatalf("encountered unexpected error: %v", err)
		}
		for range 600 {
			trg[0].AttachOrRefill(hydro)
			advanceCoreFrame(c)
		}

		if robotHits == 0 {
			t.Fatalf("max level %v: expected robot hits, got none", maxLvl)
		}
		if robotDmg <= 0 {
			t.Errorf("max level %v: expected robots to deal damage without the Pyro A1 enhancement, got %v over %v hits", maxLvl, robotDmg, robotHits)
		}
	}
}
