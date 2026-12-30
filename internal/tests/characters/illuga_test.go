package characters

import (
	"errors"
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/illuga"
	_ "github.com/genshinsim/gcsim/internal/characters/xingqiu"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/construct"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// makeIllugaCore returns a core with Illuga (active) and Xingqiu, and their indices.
func makeIllugaCore(t *testing.T, cons int) (*core.Core, *enemy.Enemy, int, int) {
	t.Helper()
	c, trg := makeCore(1)
	prof := testhelper.DefaultProfile(keys.Illuga, testhelper.TestWeaponKey)
	prof.Base.Cons = cons
	prof.Base.Ascension = 6
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	partner, err := c.AddChar(testhelper.DefaultProfile(keys.Xingqiu, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	err = c.Init()
	if err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	advanceCoreFrame(c)
	return c, trg[0], idx, partner
}

func illugaExec(t *testing.T, c *core.Core, a action.Action) {
	t.Helper()
	for range 600 {
		err := c.Player.Exec(a, keys.Illuga, nil)
		switch {
		case err == nil:
			return
		case errors.Is(err, player.ErrActionNotReady) || errors.Is(err, player.ErrPlayerNotReady):
			advanceCoreFrame(c)
		default:
			t.Fatalf("encountered unexpected error: %v", err)
		}
	}
	t.Fatalf("action %v never became ready", a)
}

// Lightkeeper's Oath lasts 20s, its CRIT on Lunar-Crystallize contributions included.
func TestIllugaA1LunarCrystallizeCritNeedsOath(t *testing.T) {
	for _, tc := range []struct {
		name   string
		cons   int
		act    action.Action
		cr, cd float64
	}{
		{"c0 skill", 0, action.ActionSkill, 0.05, 0.1},
		{"c0 burst", 0, action.ActionBurst, 0.05, 0.1},
		{"c6 skill", 6, action.ActionSkill, 0.1, 0.3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, trg, idx, partner := makeIllugaCore(t, tc.cons)

			check := func(when string, char int, cr, cd float64) {
				t.Helper()
				ae := &info.AttackEvent{Info: info.AttackInfo{
					ActorIndex: char,
					AttackTag:  attacks.AttackTagReactionLunarCrystallize,
					Element:    attributes.Geo,
				}}
				c.Events.Emit(event.OnSpecialReactionContrib, trg, ae)
				gotCR, gotCD := ae.Snapshot.Stats[attributes.CR], ae.Snapshot.Stats[attributes.CD]
				if math.Abs(gotCR-cr) > 1e-9 || math.Abs(gotCD-cd) > 1e-9 {
					t.Errorf("%v: expected +%v CR and +%v CD, got +%v and +%v", when, cr, cd, gotCR, gotCD)
				}
			}

			check("before Illuga acts", partner, 0, 0)

			c.Player.ByIndex(idx).AddEnergy("test", 100)
			illugaExec(t, c, tc.act)
			for range 60 {
				advanceCoreFrame(c)
			}
			check("during Lightkeeper's Oath", partner, tc.cr, tc.cd)
			check("Illuga himself", idx, 0, 0)

			for range 20 * 60 {
				advanceCoreFrame(c)
			}
			check("after Lightkeeper's Oath", partner, 0, 0)
		})
	}
}

// Vigilant Sentinel: "After Illuga triggers a Geo-related Reaction on the field, he
// will regain 12 Elemental Energy."
func TestIllugaC1GeoReactions(t *testing.T) {
	for _, ele := range []attributes.Element{attributes.Pyro, attributes.Hydro, attributes.Electro, attributes.Cryo} {
		t.Run(ele.String(), func(t *testing.T) {
			c, trg, idx, _ := makeIllugaCore(t, 1)
			char := c.Player.ByIndex(idx)
			char.Energy = 0

			trg.AttachOrRefill(&info.AttackEvent{
				Info: info.AttackInfo{Element: ele, Durability: 25},
			})
			ae := &info.AttackEvent{
				Info: info.AttackInfo{ActorIndex: idx, Element: attributes.Geo, Durability: 25},
			}
			trg.React(ae)
			if !ae.Reacted {
				t.Fatalf("expected Geo to crystallize %v", ele)
			}

			if math.Abs(char.Energy-12) > 1e-9 {
				t.Errorf("expected 12 energy from %v crystallize, got %v", ele, char.Energy)
			}
		})
	}
}

type illugaTestConstruct struct {
	key int
	pos info.Point
}

func (c *illugaTestConstruct) OnDestruct() {}
func (c *illugaTestConstruct) Key() int    { return c.key }
func (c *illugaTestConstruct) Type() construct.GeoConstructType {
	return construct.GeoConstructNingSkill
}
func (c *illugaTestConstruct) Expiry() int           { return math.MaxInt }
func (c *illugaTestConstruct) IsLimited() bool       { return true }
func (c *illugaTestConstruct) Count() int            { return 1 }
func (c *illugaTestConstruct) Direction() info.Point { return info.DefaultDirection() }
func (c *illugaTestConstruct) Pos() info.Point       { return c.pos }

// illugaSongStacks returns how many Nightingale's Song stacks are left after a Burst
// with the given number of constructs created before it and while its effect is active.
func illugaSongStacks(t *testing.T, before, during int, dist float64) int {
	t.Helper()
	c, trg, idx, _ := makeIllugaCore(t, 0)
	key := 0
	spawn := func(count int) {
		for range count {
			key++
			c.Constructs.New(&illugaTestConstruct{key: key, pos: info.Point{Y: dist}}, false)
		}
	}

	spawn(before)
	c.Player.ByIndex(idx).AddEnergy("test", 100)
	illugaExec(t, c, action.ActionBurst)
	for range 70 {
		advanceCoreFrame(c)
	}
	spawn(during)

	// every Geo hit spends one stack for bonus DMG, so count the boosted hits
	for stacks := range 100 {
		ae := &info.AttackEvent{Info: info.AttackInfo{
			ActorIndex: idx,
			AttackTag:  attacks.AttackTagNormal,
			Element:    attributes.Geo,
		}}
		c.Events.Emit(event.OnEnemyHit, trg, ae)
		if ae.Info.FlatDmg == 0 {
			return stacks
		}
	}
	t.Fatal("Nightingale's Song never ran out")
	return 0
}

// Constructs give 5 stacks each, whether present at Burst cast or created during
// Oriole-Song, at most 15 additional stacks.
func TestIllugaBurstConstructStacks(t *testing.T) {
	base := illugaSongStacks(t, 0, 0, 1)
	for _, tc := range []struct {
		name           string
		before, during int
		dist           float64
		want           int
	}{
		{"1 before", 1, 0, 1, 5},
		{"1 during", 0, 1, 1, 5},
		{"1 before and 1 during", 1, 1, 1, 10},
		{"4 during is capped", 0, 4, 1, 15},
		{"1 during, not nearby", 0, 1, 40, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := illugaSongStacks(t, tc.before, tc.during, tc.dist) - base; got != tc.want {
				t.Errorf("expected %v additional stacks, got %v", tc.want, got)
			}
		})
	}
}
