package valeriy

import (
	"math"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/enemy"
)

// TODO: Burst frames are estimates. The first shell hit (75f after the Burst
// hit, no travel time) is not settled: shells may be about 1.3s early.
//
// The funnel fires 7 volleys, one every 2s, of 3 strikes each, also after a
// swap. A strike picks a random enemy within 10m and marks it for 0.9s; if that
// enemy is already marked, it lands at a random point 2-10m from the funnel.
// Estimates: funnel at the player, Burst hit radius. Unknown whether the last
// volley's late strikes fire (here they do).
var burstFrames []int

const (
	burstHitmark   = 49
	burstCancels   = 60
	burstCD        = 15 * 60
	funnelAfterHit = 6   // estimate
	funnelDelay    = 60  // 1s
	handlerLife    = 750 // the funnel's 12s + 0.5s
	volleyEvery    = 120 // 2s
	volleys        = 7
	strikeLag      = 9  // 0.15s
	markFrames     = 54 // 0.9s
	markKey        = "valeriy-shell-mark"
	strikeRange    = 10.0
	strikeMinRange = 2.0 // when the target is marked
	strikeScatter  = 1.2
	strikeRadius   = 3.0
)

// volleyPatterns are the frames from each strike to the next.
var volleyPatterns = [6][2]int{{28, 31}, {40, 28}, {29, 41}, {37, 37}, {22, 55}, {43, 37}}

func init() {
	burstFrames = frames.InitAbilSlice(burstCancels)
}

func (c *char) Burst(p map[string]int) (action.Info, error) {
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Focused Fire: Lightning Salvo",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       burst[c.TalentLvlBurst()],
	}
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 6.5), burstHitmark, burstHitmark)

	// a new Burst removes the old funnel
	c.funnelGen++
	gen := c.funnelGen
	c.Core.Tasks.Add(func() { c.funnelHandler(gen) }, burstHitmark+funnelAfterHit+funnelDelay)

	c.ConsumeEnergy(5)
	c.SetCD(action.ActionBurst, burstCD)
	c.Core.Tasks.Add(c.openNAMortar, burstCancels)

	return action.Info{
		Frames:          frames.NewAbilFunc(burstFrames),
		AnimationLength: burstFrames[action.InvalidAction],
		CanQueueAfter:   burstFrames[action.ActionSwap],
		State:           action.BurstState,
	}, nil
}

func (c *char) funnelHandler(gen int) {
	if gen != c.funnelGen {
		return
	}
	c.a1Gained = 0
	c.a1From = c.Core.F
	c.a1Until = c.Core.F + handlerLife
	for i := range volleys {
		c.Core.Tasks.Add(func() { c.volley(gen) }, i*volleyEvery)
	}
}

func (c *char) volley(gen int) {
	if gen != c.funnelGen {
		return
	}
	pat := volleyPatterns[c.volleyPattern()]
	c.shellStrike(gen)
	c.Core.Tasks.Add(func() { c.shellStrike(gen) }, pat[0])
	c.Core.Tasks.Add(func() { c.shellStrike(gen) }, pat[0]+pat[1])
}

// volleyPattern: 66% one of the first four patterns, 34% one of the last two.
func (c *char) volleyPattern() int {
	r := c.Core.Rand
	half := func() int {
		if r.Float64() < 0.5 {
			return 0
		}
		return 1
	}
	if r.Float64() < 0.66 {
		return 2*half() + half()
	}
	return 4 + half()
}

// randomAround is a point at a random angle around p, at a distance uniform in [lo, hi].
func (c *char) randomAround(p info.Point, lo, hi float64) info.Point {
	ang := c.Core.Rand.Float64() * 2 * math.Pi
	rad := lo + c.Core.Rand.Float64()*(hi-lo)
	return info.Point{X: p.X + rad*math.Cos(ang), Y: p.Y + rad*math.Sin(ang)}
}

func (c *char) shellStrike(gen int) {
	if gen != c.funnelGen {
		return
	}
	funnel := c.Core.Combat.Player().Pos()
	pos := c.randomAround(funnel, strikeMinRange, strikeRange)
	near := c.Core.Combat.EnemiesWithinArea(combat.NewCircleHitOnTarget(funnel, nil, strikeRange), nil)
	if len(near) > 0 {
		if e, ok := near[c.Core.Rand.Intn(len(near))].(*enemy.Enemy); ok && !e.StatusIsActive(markKey) {
			e.AddStatus(markKey, markFrames, false)
			pos = e.Pos()
		}
	}
	pos = c.randomAround(pos, 0, strikeScatter)

	mult := shell[c.TalentLvlBurst()]
	if c.Base.Cons >= 6 {
		// C6: +100% DMG, read as a multiplier on the talent value
		mult *= 2
	}
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Thunderburst Shell",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagValeriyBurst,
		ICDGroup:   attacks.ICDGroupValeriyBurst,
		StrikeType: attacks.StrikeTypePierce,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       mult,
	}
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(pos, nil, strikeRadius), strikeLag, strikeLag, c.c6CB)
}
