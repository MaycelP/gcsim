package characters

import (
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/yelan"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// yelanThrowTravel returns the frames from queuing an Exquisite Throw to its first hit.
func yelanThrowTravel(t *testing.T, burstParams map[string]int) int {
	t.Helper()
	c, trg := makeCore(1)
	idx, err := c.AddChar(testhelper.DefaultProfile(keys.Yelan, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	advanceCoreFrame(c)

	queued := -1
	hit := -1
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if ae.Info.Abil == "Exquisite Throw" && hit < 0 {
			hit = c.F
			queued = ae.SourceFrame
		}
	}, "yelan-throw-frames")

	c.Player.ByIndex(idx).AddEnergy("test", 1000)
	if err := c.Player.Exec(action.ActionBurst, keys.Yelan, burstParams); err != nil {
		t.Fatalf("error executing burst: %v", err)
	}
	for range 100 {
		advanceCoreFrame(c)
	}
	execWhenReady(t, c, action.ActionAttack, keys.Yelan, nil)
	for range 200 {
		advanceCoreFrame(c)
	}
	if hit < 0 {
		t.Fatal("expected an Exquisite Throw hit")
	}
	return hit - queued
}

// A travel param given to one burst must not change the default of a later sim.
func TestYelanBurstTravelDoesNotLeakBetweenSims(t *testing.T) {
	def := yelanThrowTravel(t, nil)
	if def != 20 {
		t.Fatalf("expected the default Exquisite Throw travel of 20 frames, got %v", def)
	}
	custom := yelanThrowTravel(t, map[string]int{"travel": 60})
	if custom != 60 {
		t.Fatalf("expected travel=60 to take 60 frames, got %v", custom)
	}
	again := yelanThrowTravel(t, nil)
	if again != 20 {
		t.Errorf("expected the default travel of 20 frames after another sim used travel=60, got %v", again)
	}
}
