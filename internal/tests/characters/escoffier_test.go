package characters

import (
	"errors"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/escoffier"
	_ "github.com/genshinsim/gcsim/internal/characters/kaeya"
	_ "github.com/genshinsim/gcsim/internal/characters/mona"
	_ "github.com/genshinsim/gcsim/internal/characters/xingqiu"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// C1 needs 4 Hydro or Cryo members: a party of fewer than 4 never qualifies.
func TestEscoffierC1NeedsFourHydroCryo(t *testing.T) {
	for _, tc := range []struct {
		name  string
		party []keys.Char
		want  bool
	}{
		{"solo", []keys.Char{keys.Escoffier}, false},
		{"3 members, all Cryo or Hydro", []keys.Char{keys.Escoffier, keys.Kaeya, keys.Xingqiu}, false},
		{"4 members, all Cryo or Hydro", []keys.Char{keys.Escoffier, keys.Kaeya, keys.Xingqiu, keys.Mona}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, trg := makeCore(1)
			for _, k := range tc.party {
				prof := testhelper.DefaultProfile(k, testhelper.TestWeaponKey)
				if k == keys.Escoffier {
					prof.Base.Cons = 1
				}
				if _, err := c.AddChar(prof); err != nil {
					t.Fatalf("error adding char: %v", err)
				}
			}
			c.Player.SetActive(0)
			if err := c.Init(); err != nil {
				t.Fatalf("error initializing core: %v", err)
			}
			c.Combat.DefaultTarget = trg[0].Key()
			c.QueueParticle("system", 1000, attributes.NoElement, 0)
			advanceCoreFrame(c)

			for {
				err := c.Player.Exec(action.ActionSkill, keys.Escoffier, nil)
				if errors.Is(err, player.ErrActionNotReady) || errors.Is(err, player.ErrPlayerNotReady) || errors.Is(err, player.ErrActionNoOp) {
					advanceCoreFrame(c)
					continue
				}
				if err != nil {
					t.Fatalf("encountered unexpected error: %v", err)
				}
				break
			}
			for range 120 {
				advanceCoreFrame(c)
			}

			if got := c.Player.ByIndex(0).StatModIsActive("escoffier-c1"); got != tc.want {
				t.Errorf("expecting C1 CRIT DMG buff active = %v, got %v", tc.want, got)
			}
		})
	}
}
