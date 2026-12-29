package artifacts_test

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/internal/artifacts/adventurer"
	"github.com/genshinsim/gcsim/internal/artifacts/luckydog"
	"github.com/genshinsim/gcsim/internal/artifacts/travelingdoctor"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	_ "github.com/genshinsim/gcsim/pkg/simulation"
)

func newCore(t *testing.T) *core.Core {
	t.Helper()
	c, err := core.New(core.Opt{Seed: 1, DamageMode: true})
	if err != nil {
		t.Fatal(err)
	}
	// the heal must land on the wearer, who sits in the second slot
	for _, k := range []keys.Char{keys.Amber, keys.Barbara} {
		p := info.CharacterProfile{}
		p.Base.Key = k
		p.Base.Level = 90
		p.Base.MaxLevel = 90
		p.Base.Ascension = 6
		p.Talents = info.TalentProfile{Attack: 1, Skill: 1, Burst: 1}
		p.Stats = make([]float64, attributes.EndStatType)
		p.StatsByLabel = make(map[string][]float64)
		p.Params = make(map[string]int)
		p.Sets = make(info.Sets)
		p.SetParams = make(map[keys.Set]map[string]int)
		p.Weapon.Params = make(map[string]int)
		p.Weapon.Key = keys.HuntersBow
		p.Weapon.Level = 1
		p.Weapon.MaxLevel = 20
		p.Weapon.Refine = 1
		if k == keys.Barbara {
			p.Weapon.Key = keys.ApprenticesNotes
		}
		if _, err := c.AddChar(p); err != nil {
			t.Fatal(err)
		}
	}
	if err := c.Init(); err != nil {
		t.Fatal(err)
	}
	c.Player.SetActive(1)
	return c
}

func lowStarNear(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

func TestAdventurerAndLuckyDogFlatStats(t *testing.T) {
	c := newCore(t)
	ch := c.Player.ByIndex(1)
	hp, def := ch.MaxHP(), ch.TotalDef(false)
	if _, err := adventurer.NewSet(c, ch, 1, nil); err != nil {
		t.Fatal(err)
	}
	if !lowStarNear(ch.MaxHP(), hp) {
		t.Error("1 piece of Adventurer must give nothing")
	}
	if _, err := adventurer.NewSet(c, ch, 2, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := luckydog.NewSet(c, ch, 2, nil); err != nil {
		t.Fatal(err)
	}
	if got := ch.MaxHP() - hp; !lowStarNear(got, 1000) {
		t.Errorf("Adventurer 2pc HP: got %v want 1000", got)
	}
	if got := ch.TotalDef(false) - def; !lowStarNear(got, 100) {
		t.Errorf("Lucky Dog 2pc DEF: got %v want 100", got)
	}
}

func TestTravelingDoctorHealsTheWearerOnBurst(t *testing.T) {
	for _, tc := range []struct {
		count int
		want  float64
	}{{2, 0}, {4, 0.2 * 1.2}} {
		c := newCore(t)
		ch := c.Player.ByIndex(1)
		if _, err := travelingdoctor.NewSet(c, ch, tc.count, nil); err != nil {
			t.Fatal(err)
		}
		other := c.Player.ByIndex(0)
		ch.SetHPByRatio(0.5)
		other.SetHPByRatio(0.5)
		c.Events.Emit(event.OnBurst)
		if got := ch.CurrentHPRatio() - 0.5; !lowStarNear(got, tc.want) {
			t.Errorf("%dpc wearer healed %v of max HP, want %v", tc.count, got, tc.want)
		}
		if !lowStarNear(other.CurrentHPRatio(), 0.5) {
			t.Error("a teammate was healed")
		}
		// someone else's burst must not trigger it
		ch.SetHPByRatio(0.5)
		c.Player.SetActive(0)
		c.Events.Emit(event.OnBurst)
		if !lowStarNear(ch.CurrentHPRatio(), 0.5) {
			t.Error("healed on a teammate's burst")
		}
	}
}
