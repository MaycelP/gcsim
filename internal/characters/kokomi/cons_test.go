package kokomi

import (
	"math"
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
	testhelper.RegisterTestCharacter()
	testhelper.RegisterTestWeapon()
}

// makeKokomi returns a core with one enemy, Kokomi on field and a second party member.
func makeKokomi(t *testing.T, cons int) (*core.Core, *char) {
	t.Helper()
	c, err := core.New(core.Opt{
		Seed:  time.Now().Unix(),
		Debug: true,
	})
	if err != nil {
		t.Fatalf("error creating core: %v", err)
	}
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
	e := enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 0, Y: 2, R: 1},
	})
	c.Combat.AddEnemy(e)
	c.Combat.DefaultTarget = e.Key()

	prof := testhelper.DefaultProfile(keys.SangonomiyaKokomi, testhelper.TestWeaponKey)
	prof.Base.Cons = cons
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	if _, err := c.AddChar(testhelper.DefaultProfile(testhelper.TestCharKey, testhelper.TestWeaponKey)); err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	k, ok := c.Player.ByIndex(idx).Character.(*char)
	if !ok {
		t.Fatalf("character is not kokomi")
	}
	return c, k
}

func advanceFrames(c *core.Core, n int) {
	for range n {
		c.F++
		c.Tick()
	}
}

// C6: 40% Hydro DMG Bonus for 4s.
func TestKokomiC6Duration(t *testing.T) {
	c, err := core.New(core.Opt{
		Seed:  time.Now().Unix(),
		Debug: true,
	})
	if err != nil {
		t.Fatalf("error creating core: %v", err)
	}
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
	prof := testhelper.DefaultProfile(keys.SangonomiyaKokomi, testhelper.TestWeaponKey)
	prof.Base.Cons = 6
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	k, ok := c.Player.ByIndex(idx).Character.(*char)
	if !ok {
		t.Fatalf("character is not kokomi")
	}

	k.c6()
	advanceFrames(c, 4*60-1)
	if !k.StatModIsActive("kokomi-c6") {
		t.Fatalf("expected kokomi-c6 to be active before 4s")
	}
	advanceFrames(c, 2)
	if k.StatModIsActive("kokomi-c6") {
		t.Errorf("expected kokomi-c6 to end after 4s")
	}
}

// C4: Normal Attack hits restore 0.8 Energy, once every 0.2s.
func TestKokomiC4EnergyOnlyFromNormalAttacks(t *testing.T) {
	c, k := makeKokomi(t, 4)
	c.Status.Add(burstKey, 10*60)
	k.Energy = 0

	// only count C4 energy: hits also have a random chance to restore 1 energy
	c4Energy := 0.0
	c.Events.Subscribe(event.OnEnergyChange, func(args ...any) {
		if src, ok := args[3].(string); ok && src == "kokomi-c4" {
			c4Energy += args[2].(float64)
		}
	}, "kokomi-c4-energy-test")

	// a Normal Attack that hits restores 0.8 energy
	if _, err := k.Attack(nil); err != nil {
		t.Fatalf("error on attack: %v", err)
	}
	advanceFrames(c, 60)
	if math.Abs(c4Energy-0.8) > 0.0001 {
		t.Fatalf("expected a Normal Attack hit to restore 0.8 energy, got %v", c4Energy)
	}

	// a Charged Attack that hits restores nothing
	if _, err := k.ChargeAttack(nil); err != nil {
		t.Fatalf("error on charge attack: %v", err)
	}
	advanceFrames(c, 100)
	if math.Abs(c4Energy-0.8) > 0.0001 {
		t.Errorf("expected a Charged Attack hit to restore no C4 energy, got %v more", c4Energy-0.8)
	}
}

// C4 attack speed ends with the Ceremonial Garment, which is cleared once
// Kokomi leaves the field.
func TestKokomiC4AttackSpeedEndsOnSwap(t *testing.T) {
	c, k := makeKokomi(t, 4)

	if _, err := k.Burst(nil); err != nil {
		t.Fatalf("error on burst: %v", err)
	}
	advanceFrames(c, 120)
	if got := k.Stat(attributes.AtkSpd); math.Abs(got-0.1) > 0.0001 {
		t.Fatalf("expected 10%% attack speed in the Ceremonial Garment, got %v", got)
	}

	// Kokomi leaves the field and comes back inside the 10s
	other := 1 - k.Index()
	c.Player.SetActive(other)
	c.Events.Emit(event.OnCharacterSwap, k.Index(), other)
	advanceFrames(c, 60)
	c.Player.SetActive(k.Index())
	c.Events.Emit(event.OnCharacterSwap, other, k.Index())

	if c.Status.Duration(burstKey) != 0 {
		t.Fatalf("expected the Ceremonial Garment to end when Kokomi leaves the field")
	}
	if got := k.Stat(attributes.AtkSpd); math.Abs(got) > 0.0001 {
		t.Errorf("expected no C4 attack speed without the Ceremonial Garment, got %v", got)
	}
}
