package characters

import (
	"errors"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/emilie"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func makeEmilieCore(t *testing.T, cons int) (*core.Core, *enemy.Enemy, int) {
	t.Helper()
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Emilie, testhelper.TestWeaponKey)
	prof.Base.Cons = cons
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	advanceCoreFrame(c)
	return c, trg[0], idx
}

func execEmilie(t *testing.T, c *core.Core, a action.Action) {
	t.Helper()
	for {
		err := c.Player.Exec(a, keys.Emilie, nil)
		switch {
		case errors.Is(err, player.ErrActionNotReady) || errors.Is(err, player.ErrPlayerNotReady) || errors.Is(err, player.ErrActionNoOp):
			advanceCoreFrame(c)
		case err == nil:
			return
		default:
			t.Fatalf("encountered unexpected error: %v", err)
		}
	}
}

// C2: the Lumidouce Case hits are Fragrance Extraction hits, so they must keep the
// Dendro RES decrease up.
func TestEmilieC2LumidouceCaseHits(t *testing.T) {
	c, trg, _ := makeEmilieCore(t, 2)

	caseHits := 0
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if ae.Info.Abil == "Lumidouce Case (Level 1)" {
			caseHits++
		}
	}, "emilie-case-hits")

	execEmilie(t, c, action.ActionSkill)
	// summon hit and Spiritbreath Thorn land within ~62 frames; their 10s end before frame 700
	for c.F < 800 {
		advanceCoreFrame(c)
	}

	if caseHits < 5 {
		t.Fatalf("expecting the Lumidouce Case to keep attacking, got %v hits", caseHits)
	}
	if !trg.ResistModIsActive("emilie-c2") {
		t.Errorf("expecting the C2 Dendro RES decrease to be kept up by Lumidouce Case hits at frame %v", c.F)
	}
}

// Every Scent, C6's included, restarts the Case's 8s: a Scent ~4s after creation
// keeps it at Level 2 at ~11.5s.
func TestEmilieScentRestartsLevelResetTimer(t *testing.T) {
	c, _, idx := makeEmilieCore(t, 6)
	char := c.Player.ByIndex(idx)

	execEmilie(t, c, action.ActionSkill)
	// 2 Scents from Abiding Fragrance: the Case goes to Level 2
	for range 2 {
		for range 40 {
			advanceCoreFrame(c)
		}
		execEmilie(t, c, action.ActionAttack)
	}
	for c.F < 250 {
		advanceCoreFrame(c)
	}
	if lvl := char.Tag("lumidouce-level"); lvl != 2 {
		t.Fatalf("expecting a Level 2 Lumidouce Case at frame %v, got level %v", c.F, lvl)
	}
	// a third Scent, ~4s after the Case was created
	before := char.Tag("lumidouce-scent")
	execEmilie(t, c, action.ActionAttack)
	for range 45 {
		advanceCoreFrame(c)
	}
	if got := char.Tag("lumidouce-scent"); got != before+1 {
		t.Fatalf("expecting 1 more Scent from Abiding Fragrance at frame %v, got %v -> %v", c.F, before, got)
	}

	for c.F < 690 {
		advanceCoreFrame(c)
	}
	if lvl := char.Tag("lumidouce-level"); lvl != 2 {
		t.Errorf("expecting the Lumidouce Case to still be Level 2 at frame %v (under 8s after the last Scent), got level %v", c.F, lvl)
	}
}
