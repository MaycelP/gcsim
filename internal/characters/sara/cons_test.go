package sara

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// C1: an Ambush hit reduces the CD even with the active character outside its AoE.
func TestC1OnAmbushHitOutsideBuffRange(t *testing.T) {
	// the Ambush is a 6 m circle on the target, 9 m away from the player
	c, s := newTestSara(t, 90, 90, 1, info.Coord{X: 0, Y: 9, R: 1})
	hits := hitFrames(c)

	if _, err := s.Skill(map[string]int{}); err != nil {
		t.Fatalf("skill failed: %v", err)
	}
	if _, err := s.Aimed(map[string]int{"hold": attacks.AimParamLv1}); err != nil {
		t.Fatalf("aimed shot failed: %v", err)
	}
	for range 300 {
		advanceFrame(c)
	}

	if _, ok := hits["Tengu Juurai: Ambush"]; !ok {
		t.Fatalf("expected Tengu Juurai: Ambush to hit the enemy, hits: %v", hits)
	}
	if s.StatModIsActive("sara-attack-buff") {
		t.Fatalf("test setup: the player should be outside the Ambush AoE")
	}
	// skill CD is 10s starting 7 frames after the cast; C1 takes 1s off
	if got, want := s.Cooldown(action.ActionSkill), 600+7-300-60; got != want {
		t.Errorf("expected skill cooldown %v after C1, got %v", want, got)
	}
}

// C2: the same holds for the Ambush of the weaker Crowfeather.
func TestC1OnC2FeatherHitOutsideBuffRange(t *testing.T) {
	c, s := newTestSara(t, 90, 90, 2, info.Coord{X: 0, Y: 3, R: 1})
	hits := hitFrames(c)

	if _, err := s.Skill(map[string]int{}); err != nil {
		t.Fatalf("skill failed: %v", err)
	}
	advanceFrame(c)
	// the player leaves the area of the feather left at the original position
	c.Combat.SetPlayerPos(info.Point{X: 0, Y: -20})
	for range 299 {
		advanceFrame(c)
	}

	if _, ok := hits["Tengu Juurai: Ambush (C2)"]; !ok {
		t.Fatalf("expected the C2 Crowfeather to hit the enemy, hits: %v", hits)
	}
	if s.StatModIsActive("sara-attack-buff") {
		t.Fatalf("test setup: the player should be outside the feather's AoE")
	}
	if got, want := s.Cooldown(action.ActionSkill), 600+7-300-60; got != want {
		t.Errorf("expected skill cooldown %v after C1, got %v", want, got)
	}
}
