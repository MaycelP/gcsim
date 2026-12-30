package characters

import (
	"errors"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/albedo"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func albedoExec(t *testing.T, c *core.Core, a action.Action) {
	t.Helper()
	for {
		err := c.Player.Exec(a, keys.Albedo, nil)
		if err == nil {
			return
		}
		if errors.Is(err, player.ErrActionNotReady) || errors.Is(err, player.ErrPlayerNotReady) || errors.Is(err, player.ErrActionNoOp) {
			advanceCoreFrame(c)
			continue
		}
		t.Errorf("encountered unexpected error: %v", err)
		t.FailNow()
	}
}

// "Tectonic Tide DMG and Fatal Blossom DMG will not generate Transient Blossoms."
func TestAlbedoBurstDoesNotGenerateTransientBlossom(t *testing.T) {
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Albedo, testhelper.TestWeaponKey)
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Errorf("error adding char: %v", err)
		t.FailNow()
	}
	c.Player.SetActive(idx)
	err = c.Init()
	if err != nil {
		t.Errorf("error initializing core: %v", err)
		t.FailNow()
	}
	c.Combat.DefaultTarget = trg[0].Key()
	c.QueueParticle("system", 1000, attributes.NoElement, 0)
	advanceCoreFrame(c)

	blossoms := 0
	burstHits := 0
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		switch ae.Info.Abil {
		case "Abiogenesis: Solar Isotoma (Tick)":
			blossoms++
		case "Rite of Progeniture: Tectonic Tide", "Rite of Progeniture: Tectonic Tide (Blossom)":
			burstHits++
		}
	}, "albedo-blossom-count")

	// Solar Isotoma field; its own initial hit does not generate a blossom
	albedoExec(t, c, action.ActionSkill)
	for range 60 {
		advanceCoreFrame(c)
	}
	albedoExec(t, c, action.ActionBurst)
	for range 300 {
		advanceCoreFrame(c)
	}

	if burstHits == 0 {
		t.Errorf("expected burst hits inside the Solar Isotoma field, got none")
	}
	if blossoms != 0 {
		t.Errorf("expected no Transient Blossoms from Albedo's own burst, got %v", blossoms)
	}
}
