package clorinde

import (
	"testing"
	"time"

	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func init() {
	testhelper.RegisterTestWeapon()
	testhelper.RegisterTestCharacter()
}

func advance(c *core.Core, frames int) {
	for range frames {
		c.F++
		c.Tick()
	}
}

// Skill: "Clorinde will exit the "Night Vigil" state when she leaves the field."
func TestNightVigilEndsOnSwapOut(t *testing.T) {
	c, _ := core.New(core.Opt{
		Seed:  time.Now().Unix(),
		Debug: true,
	})
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
	e := enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 0, Y: 0, R: 1},
	})
	c.Combat.AddEnemy(e)
	idx, err := c.AddChar(testhelper.DefaultProfile(keys.Clorinde, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	other, err := c.AddChar(testhelper.DefaultProfile(testhelper.TestCharKey, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding test char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = e.Key()
	clorinde := c.Player.ByIndex(idx).Character.(*char)

	swap := func(from, to int) {
		c.Player.SetActive(to)
		c.Events.Emit(event.OnCharacterSwap, from, to)
	}

	if _, err := clorinde.Skill(nil); err != nil {
		t.Fatalf("skill: %v", err)
	}
	advance(c, 40)
	if !clorinde.StatusIsActive(skillStateKey) {
		t.Fatalf("Night Vigil not active after the skill")
	}
	// swapping another character out does not end it
	swap(other, idx)
	if !clorinde.StatusIsActive(skillStateKey) {
		t.Fatalf("Night Vigil ended when another character left the field")
	}

	swap(idx, other)
	if clorinde.StatusIsActive(skillStateKey) {
		t.Errorf("Night Vigil still active after Clorinde left the field")
	}
	advance(c, 60)
	swap(other, idx)
	if clorinde.StatusIsActive(skillStateKey) {
		t.Errorf("Night Vigil active again after Clorinde returned to the field")
	}
}
