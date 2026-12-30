package tighnari

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// C2: needs an opponent in the field; Tighnari's own position does not matter.
func TestTighnariC2NeedsOpponentsInFieldNotPlayer(t *testing.T) {
	testhelper.RegisterTestWeapon()
	c, _ := core.New(core.Opt{
		Seed:  1,
		Debug: true,
	})
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
	// the field has a radius of 6 around the target; the player stands outside of it
	e := enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 0, Y: 8, R: 1},
	})
	c.Combat.AddEnemy(e)

	prof := testhelper.DefaultProfile(keys.Tighnari, testhelper.TestWeaponKey)
	prof.Base.Cons = 2
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = e.Key()

	tighnari, ok := c.Player.ByIndex(idx).Character.(*char)
	if !ok {
		t.Fatalf("character is not tighnari")
	}

	before := tighnari.Stat(attributes.DendroP)
	if _, err := tighnari.Skill(map[string]int{}); err != nil {
		t.Fatalf("error using skill: %v", err)
	}
	for range 60 {
		c.F++
		c.Tick()
	}

	if !e.IsWithinArea(tighnari.skillArea) {
		t.Fatalf("test setup: the opponent should be inside the Vijnana-Khanda Field")
	}
	if !tighnari.StatModIsActive("tighnari-c2") {
		t.Errorf("expected tighnari-c2 to be active with an opponent inside the field")
	}
	if got := tighnari.Stat(attributes.DendroP) - before; got < 0.2-1e-9 || got > 0.2+1e-9 {
		t.Errorf("expected 20%% Dendro DMG Bonus from C2, got %v", got)
	}
}
