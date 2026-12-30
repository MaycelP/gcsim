package characters

import (
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/beidou"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

const beidouC4Abil = "Stunning Revenge (C4)"

// newBeidouC4Core returns a core with a C4 Beidou on field and a counter of her C4 hits.
func newBeidouC4Core(t *testing.T) (*core.Core, int, *int) {
	t.Helper()
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Beidou, testhelper.TestWeaponKey)
	prof.Base.Cons = 4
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

	c4Hits := 0
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if ae.Info.Abil == beidouC4Abil {
			c4Hits++
		}
	}, "beidou-c4-hits")
	return c, idx, &c4Hits
}

func beidouNormalAttack(t *testing.T, c *core.Core) {
	t.Helper()
	execWhenReady(t, c, action.ActionAttack, keys.Beidou, nil)
	for range 60 {
		advanceCoreFrame(c)
	}
}

// Control: without being attacked, C4 adds nothing to a Normal Attack.
func TestBeidouC4NotAttacked(t *testing.T) {
	c, _, c4Hits := newBeidouC4Core(t)
	execWhenReady(t, c, action.ActionSkill, keys.Beidou, nil)
	beidouNormalAttack(t, c)
	if *c4Hits != 0 {
		t.Errorf("expecting no %v hit when Beidou was not attacked, got %v", beidouC4Abil, *c4Hits)
	}
}

// C4: an attack that her shield absorbs completely still counts as being attacked.
func TestBeidouC4TriggersOnFullyShieldedHit(t *testing.T) {
	c, idx, c4Hits := newBeidouC4Core(t)

	drains := 0
	c.Events.Subscribe(event.OnPlayerHPDrain, func(args ...any) {
		drains++
	}, "beidou-c4-drains")
	playerHits := 0
	c.Events.Subscribe(event.OnPlayerHit, func(args ...any) {
		playerHits++
	}, "beidou-c4-player-hits")

	c.Player.Shields.Add(&shield.Tmpl{
		ActorIndex: idx,
		Target:     idx,
		Src:        c.F,
		ShieldType: shield.BeidouThunderShield,
		Name:       "test shield",
		HP:         1e9,
		Ele:        attributes.Electro,
		Expires:    c.F + 600,
	})
	// an enemy attack on the player
	ap := combat.NewSingleTargetHit(c.Combat.Player().Key())
	ap.SkipTargets[info.TargettablePlayer] = false
	ap.SkipTargets[info.TargettableEnemy] = true
	c.QueueAttackEvent(&info.AttackEvent{
		Info: info.AttackInfo{
			Abil:        "test enemy attack",
			SourceIsSim: true,
			Element:     attributes.Physical,
			FlatDmg:     1000,
		},
		Pattern: ap,
	}, 0)
	advanceCoreFrame(c)
	if playerHits != 1 {
		t.Fatalf("expecting the test attack to hit the player once, got %v", playerHits)
	}
	if drains != 0 {
		t.Fatalf("expecting the shield to absorb the whole hit, got %v HP drains", drains)
	}

	beidouNormalAttack(t, c)
	if *c4Hits != 1 {
		t.Errorf("expecting 1 %v hit on the Normal Attack after a fully shielded hit, got %v", beidouC4Abil, *c4Hits)
	}
}
