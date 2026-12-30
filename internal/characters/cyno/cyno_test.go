package cyno

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/reactable"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func init() {
	testhelper.RegisterTestWeapon()
	testhelper.RegisterTestCharacter()
}

// setup returns a core with Cyno (active, at the given constellation, quest upgrade on by
// default) and one other party member.
func setup(t *testing.T, cons int) (*core.Core, *char, *character.CharWrapper, *enemy.Enemy) {
	t.Helper()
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

	prof := testhelper.DefaultProfile(keys.Cyno, testhelper.TestWeaponKey)
	prof.Base.Cons = cons
	prof.Base.Ascension = 6
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	otherIdx, err := c.AddChar(testhelper.DefaultProfile(testhelper.TestCharKey, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding test char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = e.Key()
	cyno, ok := c.Player.ByIndex(idx).Character.(*char)
	if !ok {
		t.Fatalf("index %v is not cyno", idx)
	}
	other := c.Player.ByIndex(otherIdx)
	other.EnergyMax = 80
	other.Energy = 0
	return c, cyno, other, e
}

func advance(c *core.Core, frames int) {
	for range frames {
		c.F++
		c.Tick()
	}
}

// C4: energy only in the burst's Pactsworn Pathclearer, max 5 times per use.
func TestC4NeedsPactswornFromBurst(t *testing.T) {
	c, cyno, other, e := setup(t, 4)

	overload := func() {
		ae := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: cyno.Index()}}
		c.Events.Emit(event.OnOverload, e, ae)
	}

	// no Pactsworn Pathclearer at all
	overload()
	if other.Energy != 0 {
		t.Errorf("outside Pactsworn Pathclearer: expected no energy for the party, got %v", other.Energy)
	}

	// Pactsworn Pathclearer entered through the skill (quest upgrade), not through the burst
	other.Energy = 0
	if _, err := cyno.Skill(nil); err != nil {
		t.Fatalf("skill: %v", err)
	}
	advance(c, 30)
	if !cyno.StatusIsActive(burstKey) {
		t.Fatalf("skill did not grant Pactsworn Pathclearer")
	}
	overload()
	if other.Energy != 0 {
		t.Errorf("Pactsworn Pathclearer from the skill: expected no energy for the party, got %v", other.Energy)
	}
	advance(c, 600)
	if cyno.StatusIsActive(burstKey) {
		t.Fatalf("Pactsworn Pathclearer from the skill still active")
	}

	// Pactsworn Pathclearer from the burst: 3 energy, 5 times
	other.Energy = 0
	if _, err := cyno.Burst(nil); err != nil {
		t.Fatalf("burst: %v", err)
	}
	advance(c, 30)
	for range 7 {
		overload()
	}
	if other.Energy != 15 {
		t.Errorf("Pactsworn Pathclearer from the burst: expected 15 energy for the party, got %v", other.Energy)
	}

	// after that Pactsworn Pathclearer has ended
	advance(c, 800)
	if cyno.StatusIsActive(burstKey) {
		t.Fatalf("Pactsworn Pathclearer from the burst still active")
	}
	cyno.c4Counter = 0
	other.Energy = 0
	overload()
	if other.Energy != 0 {
		t.Errorf("after Pactsworn Pathclearer ended: expected no energy for the party, got %v", other.Energy)
	}
}

// C6: the Day of the Jackal stacks are canceled once the burst's Pactsworn
// Pathclearer ends.
func TestC6StacksCanceledWhenBurstPactswornEnds(t *testing.T) {
	for _, leave := range []bool{false, true} {
		c, cyno, other, _ := setup(t, 6)

		bolts := 0
		c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
			ae := args[1].(*info.AttackEvent)
			if strings.HasPrefix(ae.Info.Abil, "Raiment: Just Scales (C6)") {
				bolts++
			}
		}, "test-c6-bolts")

		if _, err := cyno.Burst(nil); err != nil {
			t.Fatalf("burst: %v", err)
		}
		advance(c, 90)

		if leave {
			// leaving the field ends the burst's Pactsworn Pathclearer
			c.Player.SetActive(other.Index())
			c.Events.Emit(event.OnCharacterSwap, cyno.Index(), other.Index())
			advance(c, 60)
			c.Player.SetActive(cyno.Index())
			c.Events.Emit(event.OnCharacterSwap, other.Index(), cyno.Index())
			if cyno.StatusIsActive(burstKey) {
				t.Fatalf("Pactsworn Pathclearer still active after leaving the field")
			}
			// the upgraded skill grants a new Pactsworn Pathclearer
			if _, err := cyno.Skill(nil); err != nil {
				t.Fatalf("skill: %v", err)
			}
			advance(c, 45)
			if !cyno.StatusIsActive(burstKey) {
				t.Fatalf("skill did not grant Pactsworn Pathclearer")
			}
		}

		if _, err := cyno.Attack(nil); err != nil {
			t.Fatalf("attack: %v", err)
		}
		advance(c, 60)

		if !leave && bolts != 1 {
			t.Errorf("in the burst's Pactsworn Pathclearer: expected 1 C6 bolt from a normal attack, got %v", bolts)
		}
		if leave && bolts != 0 {
			t.Errorf("after the burst's Pactsworn Pathclearer ended: expected no C6 bolt from the burst's stacks, got %v", bolts)
		}
	}
}

// C6: the talent text does not name the end of a skill-granted Pactsworn
// Pathclearer, so Judication stacks gained in one are only limited by their 8s.
func TestC6StacksKeptWithoutBurst(t *testing.T) {
	c, cyno, _, _ := setup(t, 6)

	if _, err := cyno.Skill(nil); err != nil {
		t.Fatalf("skill: %v", err)
	}
	advance(c, 270)
	if !cyno.StatusIsActive(burstKey) || !cyno.StatusIsActive(a1Key) {
		t.Fatalf("not in the Endseer stance of the skill's Pactsworn Pathclearer")
	}
	// Judication: 4 stacks
	if _, err := cyno.Skill(nil); err != nil {
		t.Fatalf("mortuary rite: %v", err)
	}
	advance(c, 200)
	if cyno.StatusIsActive(burstKey) {
		t.Fatalf("Pactsworn Pathclearer from the skill still active")
	}

	// a new Pactsworn Pathclearer from the skill, less than 8s after the Judication
	if _, err := cyno.Skill(nil); err != nil {
		t.Fatalf("second skill: %v", err)
	}
	advance(c, 45)
	if !cyno.StatusIsActive(burstKey) {
		t.Fatalf("second skill did not grant Pactsworn Pathclearer")
	}
	if cyno.c6Stacks != 4 || !cyno.StatusIsActive(c6Key) {
		t.Errorf("no burst used: expected the 4 stacks to remain, got %v", cyno.c6Stacks)
	}
}

// C2: entering Pactsworn Pathclearer does not remove the stacks.
func TestC2ElectroBonusKeptOnEnteringPactsworn(t *testing.T) {
	c, cyno, _, _ := setup(t, 2)
	base := cyno.Stat(attributes.ElectroP)

	if _, err := cyno.Attack(nil); err != nil {
		t.Fatalf("attack: %v", err)
	}
	advance(c, 30)
	if got := cyno.Stat(attributes.ElectroP) - base; math.Abs(got-0.1) > 1e-9 {
		t.Fatalf("expected +10%% Electro DMG Bonus after one normal attack hit, got %v", got)
	}

	if _, err := cyno.Burst(nil); err != nil {
		t.Fatalf("burst: %v", err)
	}
	advance(c, 1)
	if !cyno.StatModIsActive(c2Key) {
		t.Fatalf("C2 buff not active 31 frames after the hit")
	}
	if got := cyno.Stat(attributes.ElectroP) - base; math.Abs(got-0.1) > 1e-9 {
		t.Errorf("expected the +10%% Electro DMG Bonus to last its 4s through the burst, got %v", got)
	}
}

// Upgraded C2: "Stellar-Conduct DMG dealt is increased by 16%. This effect, which can trigger once every
// 0.1s, will remain active for the remaining duration of Together We Rise. Max 5 stacks."
func TestC2StellarConductBonusEndsWithTogetherWeRise(t *testing.T) {
	c, cyno, _, _ := setup(t, 2)
	ssc := info.AttackInfo{
		ActorIndex: cyno.Index(),
		AttackTag:  attacks.AttackTagDirectStellarConduct,
		Element:    attributes.Electro,
	}
	// Cyno is in a Polestar Field for the whole test
	cyno.AddStatus(reactable.PolestarFieldKey, 10000, false)

	if _, err := cyno.Burst(nil); err != nil {
		t.Fatalf("burst: %v", err)
	}
	advance(c, 90)
	if !cyno.StatusIsActive(c1RevKey) {
		t.Fatalf("Together We Rise not active after the burst")
	}
	for range 3 {
		if _, err := cyno.Attack(nil); err != nil {
			t.Fatalf("attack: %v", err)
		}
		advance(c, 45)
	}
	if got := cyno.ReactBonus(ssc); math.Abs(got-0.48) > 1e-9 {
		t.Fatalf("expected +48%% Stellar-Conduct DMG after 3 normal attack hits, got %v", got)
	}

	// Together We Rise runs out (and the burst comes off cooldown), and the bonus with it
	advance(c, 1000)
	if cyno.StatusIsActive(c1RevKey) {
		t.Fatalf("Together We Rise still active")
	}
	if got := cyno.ReactBonus(ssc); got != 0 {
		t.Errorf("without Together We Rise: expected no Stellar-Conduct DMG bonus, got %v", got)
	}

	// a new Together We Rise starts without the old one's stacks
	if _, err := cyno.Burst(nil); err != nil {
		t.Fatalf("second burst: %v", err)
	}
	advance(c, 1)
	if !cyno.StatusIsActive(c1RevKey) {
		t.Fatalf("Together We Rise not active after the second burst")
	}
	if got := cyno.ReactBonus(ssc); got != 0 {
		t.Errorf("new Together We Rise, no hits yet: expected no Stellar-Conduct DMG bonus, got %v", got)
	}
}
