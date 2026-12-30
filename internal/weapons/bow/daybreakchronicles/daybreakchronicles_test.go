package daybreakchronicles

import (
	"testing"
	"time"

	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func init() {
	testhelper.RegisterTestCharacter()
	testhelper.RegisterTestWeapon()
}

// setup: the first member wields the weapon, in a team of max(hexerei, 1) with
// hexerei Hexerei members, against n enemies.
func setup(t *testing.T, hexerei, n int) (*core.Core, *Weapon, int, []*enemy.Enemy) {
	t.Helper()
	c, _ := core.New(core.Opt{
		Seed:  time.Now().Unix(),
		Debug: true,
	})
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
	var trgs []*enemy.Enemy
	for range n {
		trg := enemy.New(c, info.EnemyProfile{
			Level:  100,
			Resist: make(map[attributes.Element]float64),
			Pos:    info.Coord{X: 0, Y: 0, R: 1},
		})
		c.Combat.AddEnemy(trg)
		trgs = append(trgs, trg)
	}

	prof := testhelper.DefaultProfile(testhelper.TestCharKey, keys.TheDaybreakChronicles)
	prof.Weapon.Refine = 1
	wielder, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding wielder: %v", err)
	}
	for range max(hexerei, 1) - 1 {
		if _, err := c.AddChar(testhelper.DefaultProfile(testhelper.TestCharKey, testhelper.TestWeaponKey)); err != nil {
			t.Fatalf("error adding char: %v", err)
		}
	}
	for i := range hexerei {
		c.Player.ByIndex(i).IsHexerei = true
	}
	c.Player.SetActive(wielder)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	w, ok := c.Player.ByIndex(wielder).Equip.Weapon.(*Weapon)
	if !ok {
		t.Fatalf("wielder weapon is not The Daybreak Chronicles")
	}
	return c, w, wielder, trgs
}

func advance(c *core.Core, frames int) {
	for range frames {
		c.F++
		c.Tick()
	}
}

func hit(c *core.Core, idx int, tag attacks.AttackTag, trgs ...*enemy.Enemy) {
	for _, trg := range trgs {
		atk := info.AttackEvent{
			Info: info.AttackInfo{
				ActorIndex: idx,
				AttackTag:  tag,
			},
		}
		c.Events.Emit(event.OnEnemyHit, trg, &atk)
	}
}

func checkStacks(t *testing.T, when string, w *Weapon, na, skill, burst int) {
	t.Helper()
	if w.naStacks != na || w.skillStacks != skill || w.burstStacks != burst {
		t.Errorf("%v: stacks (na, skill, burst) = (%v, %v, %v), want (%v, %v, %v)",
			when, w.naStacks, w.skillStacks, w.burstStacks, na, skill, burst)
	}
}

// With Secret Rite (2+ Hexerei members) one hit raises all three bonuses by 2 steps.
func TestSecretRiteHitRaisesAllTypes(t *testing.T) {
	c, w, idx, trgs := setup(t, 2, 1)
	// the out-of-combat bonus decays to 0 after 6s in combat
	advance(c, 7*60)
	checkStacks(t, "after the opening decay", w, 0, 0, 0)

	hit(c, idx, attacks.AttackTagNormal, trgs[0])
	checkStacks(t, "after a Normal Attack hit", w, 2, 2, 2)
}

// Without Secret Rite a hit raises only the bonus of its own type, by 1 step.
func TestNoSecretRiteHitRaisesOwnType(t *testing.T) {
	c, w, idx, trgs := setup(t, 1, 1)
	advance(c, 7*60)
	checkStacks(t, "after the opening decay", w, 0, 0, 0)

	hit(c, idx, attacks.AttackTagElementalArt, trgs[0])
	checkStacks(t, "after a Skill hit", w, 0, 1, 0)
}

// Once every 0.1s per attack type: one AoE hit adds one step, other types are unaffected.
func TestTriggerOncePer0_1sPerType(t *testing.T) {
	c, w, idx, trgs := setup(t, 1, 3)
	advance(c, 7*60)
	checkStacks(t, "after the opening decay", w, 0, 0, 0)

	hit(c, idx, attacks.AttackTagElementalArt, trgs...)
	checkStacks(t, "after a Skill hit on 3 enemies", w, 0, 1, 0)

	advance(c, 5)
	hit(c, idx, attacks.AttackTagElementalArt, trgs[0])
	hit(c, idx, attacks.AttackTagNormal, trgs[0])
	checkStacks(t, "after a Skill and a Normal Attack hit 5 frames later", w, 1, 1, 0)

	advance(c, 2)
	hit(c, idx, attacks.AttackTagElementalArt, trgs[0])
	checkStacks(t, "after a Skill hit more than 0.1s after the first", w, 1, 2, 0)
}

// Two hits on the same frame must not start two decay timers for one bonus.
func TestSameFrameHitsDecayOnce(t *testing.T) {
	c, w, idx, trgs := setup(t, 2, 1)
	advance(c, 7*60)
	checkStacks(t, "after the opening decay", w, 0, 0, 0)

	hit(c, idx, attacks.AttackTagNormal, trgs[0])
	hit(c, idx, attacks.AttackTagElementalArt, trgs[0])
	checkStacks(t, "after a Normal Attack and a Skill hit", w, 4, 4, 4)

	advance(c, 60)
	checkStacks(t, "1s later", w, 3, 3, 3)
	advance(c, 60)
	checkStacks(t, "2s later", w, 2, 2, 2)
}
