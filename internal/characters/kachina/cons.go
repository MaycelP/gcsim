package kachina

import (
	"github.com/genshinsim/gcsim/internal/template/crystallize"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

// C2 is in burst.go; C3 and C5 are talent level increases.

const (
	c1CDKey     = "kachina-c1-cd"
	c1Range     = 10 // assumption: the absorbing wind zone is r10
	c1WindDelay = 42 // the absorption repeats once 0.7 s later

	c4Key      = "kachina-c4"
	c4Interval = 30 // opponents are counted every 0.5 s
	c4Dur      = 60 // the buff lasts 1 s, refreshed by each count

	c6Abil   = "This Time, I've Gotta Win (C6)"
	c6CDKey  = "kachina-c6-cd"
	c6Delay  = 2 // the hit lands 2 f after the shield is lost
	c6Radius = 6.0
)

// C1: 3 Energy, once every 5 s, when a party member picks up a Crystallize
// shard or triggers Lunar-Crystallize. Neither needs Nightsoul's Blessing.
func (c *char) c1Init() {
	if c.Base.Cons < 1 {
		return
	}
	restore := func() {
		if c.StatusIsActive(c1CDKey) {
			return
		}
		c.AddStatus(c1CDKey, c1CD*60, false)
		c.AddEnergy("kachina-c1", c1Energy)
	}
	c.Core.Events.Subscribe(event.OnShielded, func(args ...any) {
		if sh, ok := args[0].(shield.Shield); ok && sh.Type() == shield.Crystallize {
			restore()
		}
	}, "kachina-c1-shard")
	c.Core.Events.Subscribe(event.OnLunarCrystallize, func(args ...any) {
		restore()
	}, "kachina-c1-lcr")
}

// c1Absorb absorbs the Crystallize shards near her, and again 0.7 s later.
func (c *char) c1Absorb() {
	if c.Base.Cons < 1 {
		return
	}
	absorb := func() {
		pos := c.Core.Combat.Player().Pos()
		var shards []*crystallize.Shard
		for _, g := range c.Core.Combat.Gadgets() {
			if g == nil {
				continue
			}
			cs, ok := g.(*crystallize.Shard)
			if !ok || cs.Pos().Distance(pos) > c1Range {
				continue
			}
			shards = append(shards, cs)
		}
		for _, cs := range shards {
			if cs.AddShieldKillShard() {
				c.Core.Log.NewEvent("kachina c1 absorbs a crystallize shard", glog.LogCharacterEvent, c.Index())
			}
		}
	}
	absorb()
	c.Core.Tasks.Add(absorb, c1WindDelay)
}

// C4: while the field lasts and the player is in it, the active character gets
// DEF by the number of opponents in the field. A swapped-out character keeps it
// until it runs out, as with Bennett's burst.
func (c *char) c4Tick(src int) {
	if src != c.fieldSrc || c.fieldLeft() <= 0 {
		return
	}
	area := combat.NewCircleHitOnTarget(c.fieldCenter, nil, fieldRadius)
	n := min(len(c.Core.Combat.EnemiesWithinArea(area, nil)), len(c4Def))
	if n > 0 && c.Core.Combat.Player().Pos().Distance(c.fieldCenter) <= fieldRadius {
		buff := make([]float64, attributes.EndStatType)
		buff[attributes.DEFP] = c4Def[n-1]
		c.Core.Player.ActiveChar().AddStatMod(character.StatMod{
			Base:         modifier.NewBaseWithHitlag(c4Key, c4Dur),
			AffectedStat: attributes.DEFP,
			Amount: func() []float64 {
				return buff
			},
		})
	}
	c.Core.Tasks.Add(func() { c.c4Tick(src) }, c4Interval)
}

// C6: when the active character's shield is replaced or destroyed (broken or
// expired), AoE Geo DMG off her DEF. It is not a Normal, Charged, Skill or Burst
// attack.
type c6Key struct {
	typ    shield.Type
	target int
}

func (c *char) c6Init() {
	if c.Base.Cons < 6 {
		return
	}
	c.Core.Events.Subscribe(event.OnShielded, func(args ...any) {
		sh, ok := args[0].(shield.Shield)
		if !ok {
			return
		}
		k := c6Key{sh.Type(), sh.ShieldTarget()}
		if c.c6Keys[k] {
			c.c6Trigger(sh.ShieldTarget(), "replaced")
		}
		c.c6Keys[k] = true
	}, "kachina-c6-shielded")
	c.Core.Events.Subscribe(event.OnShieldBreak, func(args ...any) {
		sh, ok := args[0].(shield.Shield)
		if !ok {
			return
		}
		delete(c.c6Keys, c6Key{sh.Type(), sh.ShieldTarget()})
		c.c6Trigger(sh.ShieldTarget(), "destroyed")
	}, "kachina-c6-break")
}

func (c *char) c6Trigger(target int, why string) {
	if target != -1 && target != c.Core.Player.Active() {
		return
	}
	if c.StatusIsActive(c6CDKey) {
		return
	}
	c.AddStatus(c6CDKey, c6CD*60, false)
	c.Core.Log.NewEvent("kachina c6: active shield "+why, glog.LogCharacterEvent, c.Index())
	c.Core.Tasks.Add(func() {
		ai := info.AttackInfo{
			ActorIndex:       c.Index(),
			Abil:             c6Abil,
			AttackTag:        attacks.AttackTagNone,
			ICDTag:           attacks.ICDTagNone,
			ICDGroup:         attacks.ICDGroupDefault,
			StrikeType:       attacks.StrikeTypeBlunt,
			Element:          attributes.Geo,
			Durability:       25,
			PoiseDMG:         100,
			Mult:             c6Mult,
			UseDef:           true,
			IgnoreInfusion:   true,
			IsDeployable:     true, // no hitlag on Kachina (an inference)
			HitlagHaltFrames: 0.02 * 60,
			HitlagFactor:     0.01,
		}
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, c6Radius), 0, 0)
	}, c6Delay)
}
