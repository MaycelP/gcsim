package characters

import (
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/bennett"
	_ "github.com/genshinsim/gcsim/internal/characters/fischl"
	_ "github.com/genshinsim/gcsim/internal/characters/traveler/pyro/aether"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// Scorching Threshold: only DMG from the active character launches the Coordinated Attack.
func TestTravelerPyroScorchingThresholdNeedsActiveCharacterDamage(t *testing.T) {
	c, trg := makeCore(1)
	trav, err := c.AddChar(testhelper.DefaultProfile(keys.AetherPyro, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	onField, err := c.AddChar(testhelper.DefaultProfile(keys.Bennett, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	offField, err := c.AddChar(testhelper.DefaultProfile(keys.Fischl, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(trav)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()

	coordinated := 0
	otherDmg := 0.0
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.Abil == "Scorching Threshold" {
			coordinated++
			return
		}
		if atk.Info.Abil == "test hit" {
			otherDmg += args[2].(float64)
		}
	}, "threshold-check")
	advanceCoreFrame(c)

	hit := func(actor int) {
		ai := info.AttackInfo{
			ActorIndex: actor,
			Abil:       "test hit",
			AttackTag:  attacks.AttackTagElementalArt,
			ICDTag:     attacks.ICDTagNone,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Physical,
			FlatDmg:    1000,
		}
		snap := info.Snapshot{CharLvl: 90}
		c.QueueAttackWithSnap(ai, snap, combat.NewCircleHitOnTarget(c.Combat.Player(), nil, 5), 0)
	}

	// the Threshold's own summoning hit launches one attack, so wait out the 3s interval
	c.Player.Exec(action.ActionSkill, keys.AetherPyro, map[string]int{"hold": 1})
	for range 245 {
		advanceCoreFrame(c)
	}
	// another character takes the field; the threshold follows them
	c.Player.SetActive(onField)
	before := coordinated

	// an off-field party member deals DMG
	hit(offField)
	for range 40 {
		advanceCoreFrame(c)
	}
	if otherDmg == 0 {
		t.Fatalf("expected the off-field test hit to deal damage")
	}
	if coordinated != before {
		t.Errorf("off-field DMG launched %v Scorching Threshold attack(s), want 0 (only the active character's DMG does)", coordinated-before)
	}

	// the active character deals DMG
	before = coordinated
	hit(onField)
	for range 40 {
		advanceCoreFrame(c)
	}
	if coordinated != before+1 {
		t.Errorf("active character's DMG launched %v Scorching Threshold attack(s), want 1", coordinated-before)
	}
}
