package gestofthemightywolf

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func init() {
	testhelper.RegisterTestCharacter()
	testhelper.RegisterTestWeapon()
}

// Normal Attack hits on 3 opponents in the same frame are one trigger: 1 stack, not 3.
func TestGestNormalAttackMultiTargetStacks(t *testing.T) {
	c, err := core.New(core.Opt{Seed: 1, Debug: true})
	if err != nil {
		t.Fatalf("error creating core: %v", err)
	}
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
	for range 3 {
		c.Combat.AddEnemy(enemy.New(c, info.EnemyProfile{
			Level:  100,
			Resist: make(map[attributes.Element]float64),
			Pos:    info.Coord{X: 0, Y: 0, R: 1},
		}))
	}

	prof := testhelper.DefaultProfile(testhelper.TestCharKey, keys.GestOfTheMightyWolf)
	prof.Weapon.Refine = 1
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.F++
	c.Tick()

	w, ok := c.Player.ByIndex(idx).Equip.Weapon.(*Weapon)
	if !ok {
		t.Fatalf("char weapon is not gest of the mighty wolf")
	}

	hits := 0
	normalHit := func() {
		ai := info.AttackInfo{
			ActorIndex: idx,
			Abil:       "Normal 0",
			AttackTag:  attacks.AttackTagNormal,
			ICDTag:     attacks.ICDTagNormalAttack,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeBlunt,
			Element:    attributes.Physical,
			Mult:       1,
		}
		cb := func(_ info.AttackCB) { hits++ }
		c.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Combat.Player(), nil, 5), 0, 0, cb)
		c.F++
		c.Tick()
	}

	normalHit()
	if hits != 3 {
		t.Fatalf("expecting the normal attack to hit 3 enemies, got %v", hits)
	}
	if w.stacks != 1 {
		t.Errorf("expecting 1 stack after one normal attack hit on 3 enemies, got %v", w.stacks)
	}

	// a later normal attack hit (more than 0.01s later) is a new trigger
	normalHit()
	if hits != 6 {
		t.Fatalf("expecting the second normal attack to hit 3 enemies, got %v total hits", hits)
	}
	if w.stacks != 2 {
		t.Errorf("expecting 2 stacks after two normal attack hits on 3 enemies, got %v", w.stacks)
	}
}
