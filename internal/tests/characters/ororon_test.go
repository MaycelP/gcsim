package characters

import (
	"errors"
	"testing"
	"time"

	_ "github.com/genshinsim/gcsim/internal/characters/beidou"
	_ "github.com/genshinsim/gcsim/internal/characters/ororon"
	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// ororonMakeCore: enemies 3m apart, Ororon in slot 0, Beidou in slot 1.
func ororonMakeCore(t *testing.T, trgCount, cons int) (*core.Core, []*enemy.Enemy) {
	t.Helper()
	c, _ := core.New(core.Opt{
		Seed:  time.Now().Unix(),
		Debug: true,
	})
	a := avatar.New(c, info.Point{X: 0, Y: 0}, 1)
	c.Combat.SetPlayer(a)
	var trgs []*enemy.Enemy
	for i := range trgCount {
		e := enemy.New(c, info.EnemyProfile{
			Level:  100,
			Resist: make(map[attributes.Element]float64),
			Pos: info.Coord{
				X: float64(3 * i),
				Y: 0,
				R: 1,
			},
		})
		trgs = append(trgs, e)
		c.Combat.AddEnemy(e)
	}

	prof := testhelper.DefaultProfile(keys.Ororon, testhelper.TestWeaponKey)
	prof.Base.Cons = cons
	if _, err := c.AddChar(prof); err != nil {
		t.Fatalf("error adding ororon: %v", err)
	}
	if _, err := c.AddChar(testhelper.DefaultProfile(keys.Beidou, testhelper.TestWeaponKey)); err != nil {
		t.Fatalf("error adding beidou: %v", err)
	}
	c.Player.SetActive(0)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trgs[0].Key()
	advanceCoreFrame(c)
	return c, trgs
}

// ororonOtherHit makes the party member in slot 1 hit the given enemy.
func ororonOtherHit(c *core.Core, trg *enemy.Enemy, ele attributes.Element, nightsoul bool) {
	ai := info.AttackInfo{
		ActorIndex: 1,
		Abil:       "test hit",
		AttackTag:  attacks.AttackTagNone,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    ele,
		Durability: 0,
		Mult:       1,
	}
	if nightsoul {
		ai.AdditionalTags = []attacks.AttackTag{attacks.AttackTagNightsoul}
	}
	c.QueueAttack(ai, combat.NewCircleHitOnTarget(trg, nil, 0.5), 0, 0)
}

// A1: Hypersense hits at most 4 opponents.
func TestOroronHypersenseHitsAtMostFour(t *testing.T) {
	for _, tc := range []struct {
		targets int
		want    int
	}{
		{targets: 3, want: 3},
		{targets: 4, want: 4},
		{targets: 5, want: 4},
	} {
		c, trgs := ororonMakeCore(t, tc.targets, 0)
		hits := make(map[info.TargetKey]int)
		c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
			e, ok := args[0].(*enemy.Enemy)
			if !ok {
				return
			}
			ae := args[1].(*info.AttackEvent)
			if ae.Info.Abil == "Hypersense" {
				hits[e.Key()]++
			}
		}, "test-hypersense-count")

		// a party member's Nightsoul Burst gives Ororon 40 points
		c.Events.Emit(event.OnNightsoulBurst)
		ororonOtherHit(c, trgs[0], attributes.Physical, true)
		for range 60 {
			advanceCoreFrame(c)
		}

		total := 0
		for _, n := range hits {
			if n != 1 {
				t.Errorf("%v targets: expected each target to be hit at most once, got %v", tc.targets, hits)
			}
			total += n
		}
		if total != tc.want {
			t.Errorf("%v targets: expected Hypersense to hit %v targets, got %v", tc.targets, tc.want, total)
		}
	}
}

func ororonExec(t *testing.T, c *core.Core, a action.Action, p map[string]int) {
	t.Helper()
	for range 2000 {
		err := c.Player.Exec(a, keys.Ororon, p)
		if err == nil {
			return
		}
		if errors.Is(err, player.ErrActionNotReady) || errors.Is(err, player.ErrPlayerNotReady) || errors.Is(err, player.ErrActionNoOp) {
			advanceCoreFrame(c)
			continue
		}
		t.Fatalf("encountered unexpected error: %v", err)
	}
	t.Fatalf("action %v never became ready", a)
}

func ororonPoints(t *testing.T, c *core.Core) float64 {
	t.Helper()
	v, err := c.Player.ByIndex(0).Condition([]string{"nightsoul", "points"})
	if err != nil {
		t.Fatalf("error reading nightsoul points: %v", err)
	}
	return v.(float64)
}

// A1: the limit of 10 Nightsoul point gains is per Skill use.
func TestOroronA1GainLimitResetsOnSkill(t *testing.T) {
	c, trgs := ororonMakeCore(t, 1, 0)

	electroHits := func(n int) {
		for range n {
			ororonOtherHit(c, trgs[0], attributes.Electro, false)
			for range 30 {
				advanceCoreFrame(c)
			}
		}
	}

	ororonExec(t, c, action.ActionSkill, nil)
	electroHits(12)
	if got := ororonPoints(t, c); got != 50 {
		t.Fatalf("expected 50 points after the first Skill window (10 gains), got %v", got)
	}

	// wait out the 15s skill cooldown, then use the Skill again
	for range 15 * 60 {
		advanceCoreFrame(c)
	}
	ororonExec(t, c, action.ActionSkill, nil)
	electroHits(3)
	if got := ororonPoints(t, c); got != 65 {
		t.Errorf("expected 3 more gains (65 points) in the second Skill window, got %v", got)
	}
}
