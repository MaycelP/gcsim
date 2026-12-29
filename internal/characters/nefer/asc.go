package nefer

import (
	"sort"

	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/enemy"
)

// A1: in Ascendant Gleam, her Skill turns Dendro Cores into Seeds of Deceit, and for 15 s
// party Lunar-Bloom creates seeds instead of cores (Nilou's Bountiful Cores included).
// Slithering absorbs them for Veil of Falsehood (veil.go).
const (
	convertRadius   = 20.0
	convertPerPass  = 10
	convertInterval = 15
	convertPasses   = 7
	absorbRadius    = 15.0
)

func (c *char) a1Init() error {
	if c.Base.Ascension < 1 || !c.ascendantGleam {
		return nil
	}
	return c.Core.Combat.SetDendroCoreReplacer(func(a *info.AttackEvent) func(info.Point) info.Gadget {
		if c.Core.F >= c.seedWindowEnd {
			return nil
		}
		return func(pos info.Point) info.Gadget {
			c.Core.Log.NewEvent("nefer seed of deceit", glog.LogCharacterEvent, c.Index()).
				Write("from", "reaction").
				Write("actor", a.Info.ActorIndex)
			return c.newSeed(pos)
		}
	})
}

func (c *char) a1OnSkill() {
	if c.Base.Ascension < 1 || !c.ascendantGleam {
		return
	}
	c.seedWindowEnd = c.Core.F + a1SeedWindow*60
	for i := range convertPasses {
		c.Core.Tasks.Add(c.convertCores, i*convertInterval)
	}
}

// convertCores replaces the nearest Dendro Cores with seeds. The cores do not burst.
func (c *char) convertCores() {
	player := c.Core.Combat.Player().Pos()
	type cand struct {
		g info.Gadget
		d float64
	}
	var cs []cand
	for _, g := range c.Core.Combat.Gadgets() {
		if g == nil || g.GadgetTyp() != info.GadgetTypDendroCore || !g.IsAlive() {
			continue
		}
		d := g.Pos().Distance(player)
		if d > convertRadius {
			continue
		}
		cs = append(cs, cand{g, d})
	}
	sort.SliceStable(cs, func(i, j int) bool { return cs[i].d < cs[j].d })
	for i, x := range cs {
		if i >= convertPerPass {
			break
		}
		pos := x.g.Pos()
		c.Core.Combat.RemoveGadget(x.g.Key())
		c.Core.Combat.AddGadget(c.newSeed(pos))
		c.Core.Log.NewEvent("nefer seed of deceit", glog.LogCharacterEvent, c.Index()).
			Write("from", "converted core").
			Write("src", x.g.Src())
	}
}

// absorb gives 1 Veil stack per seed.
func (c *char) absorb() {
	if c.Base.Ascension < 1 || !c.ascendantGleam {
		return
	}
	player := c.Core.Combat.Player().Pos()
	n := 0
	for _, s := range c.seeds {
		if !c.seedOnField(s) || s.Pos().Distance(player) > absorbRadius {
			continue
		}
		c.Core.Combat.RemoveGadget(s.Key())
		n++
	}
	c.liveSeeds()
	if n > 0 {
		c.Core.Log.NewEvent("nefer absorbed seeds", glog.LogCharacterEvent, c.Index()).Write("seeds", n)
		c.addVeil(n, "seed")
	}
}

// A4: for 5 s after a party Lunar-Bloom, while Slithering in Shadow Dance she gains extra
// Verdant Dew at half the base rate, +10% per 100 EM above 500 (max 50%).
const (
	// a Lunar-Bloom in the first 1 s does not count; EM is re-read every 0.5 s
	a4FirstCheck = 60
	a4SampleRate = 30
)

func (c *char) a4Init() {
	if c.Base.Ascension < 4 {
		return
	}
	c.a4Start = c.Core.F + a4FirstCheck
	c.Core.Events.Subscribe(event.OnLunarBloom, func(args ...any) {
		if _, ok := args[0].(*enemy.Enemy); !ok {
			return
		}
		if c.Core.F < c.a4Start {
			return
		}
		fresh := !c.StatusIsActive(a4WindowKey)
		c.AddStatus(a4WindowKey, a4Window*60, true)
		if fresh {
			c.a4Sample = c.Core.F
			c.a4SampleTick(c.a4Sample)
		}
	}, a4Key)

	c.Core.Player.AddVerdantDewSource(a4Key, func() float64 {
		if !c.StatusIsActive(a4WindowKey) || !c.StatusIsActive(danceKey) || !c.slithering {
			return 0
		}
		// a4Speed per 0.1 s; the base clock is 12 per 0.1 s = 1 per frame
		return float64(a4Speed) / 12 * (1 + c.speedUp)
	})
}

func (c *char) a4SampleTick(src int) {
	if c.a4Sample != src {
		return
	}
	if !c.StatusIsActive(a4WindowKey) {
		c.a4Sample = -1
		return
	}
	em := c.Stat(attributes.EM)
	c.speedUp = min(max(a4Factor*em-a4EMMin*a4Factor, 0), a4Max)
	c.QueueCharTask(func() { c.a4SampleTick(src) }, a4SampleRate)
}
