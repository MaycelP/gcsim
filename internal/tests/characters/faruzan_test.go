package characters

import (
	"errors"
	"testing"

	"github.com/genshinsim/gcsim/internal/characters/faruzan"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// One Hurricane Arrow creates one vortex, even when it touches several enemies.
func TestFaruzanOneCollapsePerHurricaneArrow(t *testing.T) {
	c, trg := makeCore(2)
	prof := testhelper.DefaultProfile(keys.Faruzan, testhelper.TestWeaponKey)
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	c.QueueParticle("system", 1000, attributes.NoElement, 0)
	advanceCoreFrame(c)

	arrowHits := 0
	collapseHits := make(map[info.TargetKey]int)
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		switch ae.Info.Abil {
		case "Fully-Charged Aimed Shot (Hurricane Arrow)":
			arrowHits++
		case faruzan.VortexAbilName:
			collapseHits[args[0].(info.Target).Key()]++
		}
	}, "faruzan-collapse-count")

	exec := func(a action.Action, p map[string]int) {
		for {
			err := c.Player.Exec(a, keys.Faruzan, p)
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

	exec(action.ActionSkill, nil)
	// Manifest Gale starts a few frames into the skill
	for range 30 {
		advanceCoreFrame(c)
	}
	exec(action.ActionAim, map[string]int{"hold": 1})
	for range 300 {
		advanceCoreFrame(c)
	}

	if arrowHits != 2 {
		t.Fatalf("expecting the Hurricane Arrow to hit both stacked targets, got %v hits", arrowHits)
	}
	for _, e := range trg {
		if collapseHits[e.Key()] != 1 {
			t.Errorf("expecting target %v to be hit by 1 Pressurized Collapse, got %v", e.Key(), collapseHits[e.Key()])
		}
	}
}

// A shot that is not fully charged does not consume Manifest Gale.
func TestFaruzanUnchargedShotKeepsManifestGale(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Faruzan, testhelper.TestWeaponKey)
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

	hits := make(map[string]int)
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		hits[ae.Info.Abil]++
	}, "faruzan-hit-count")

	exec := func(a action.Action, p map[string]int) {
		for {
			err := c.Player.Exec(a, keys.Faruzan, p)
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

	exec(action.ActionSkill, nil)
	// Manifest Gale starts a few frames into the skill
	for range 30 {
		advanceCoreFrame(c)
	}
	exec(action.ActionAim, map[string]int{"hold": 0})
	for range 40 {
		advanceCoreFrame(c)
	}
	exec(action.ActionAim, map[string]int{"hold": 1})
	for range 300 {
		advanceCoreFrame(c)
	}

	if hits["Aimed Shot"] != 1 {
		t.Fatalf("expecting 1 uncharged Aimed Shot hit, got %v", hits["Aimed Shot"])
	}
	if hits["Fully-Charged Aimed Shot (Hurricane Arrow)"] != 1 {
		t.Errorf("expecting the fully charged shot to be a Hurricane Arrow, got %v Hurricane Arrow hits", hits["Fully-Charged Aimed Shot (Hurricane Arrow)"])
	}
	if hits[faruzan.VortexAbilName] != 1 {
		t.Errorf("expecting 1 Pressurized Collapse hit, got %v", hits[faruzan.VortexAbilName])
	}
}
