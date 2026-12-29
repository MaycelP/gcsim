package nefer

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

// C1: +60% EM on the shade and C6 hits, inside the Veil of Falsehood increase.

// C2: Veil of Falsehood lasts 5 s longer, caps at 5 and gives EM +200 at 5
// (veil.go); every Skill gives 2 stacks. Needs A1.
func (c *char) c2OnSkill() {
	if c.Base.Cons < 2 {
		return
	}
	c.addVeil(c2Stacks, "c2")
}

// C4: Verdant Dew is gained 25% faster while she is on the field in Shadow
// Dance. While in Shadow Dance, enemies within 10 m have Dendro RES -20%,
// renewed every 0.3 s and lasting 4.5 s after the last renewal.
const (
	c4ShredInterval = 18
	c4ShredRadius   = 10.0
)

func (c *char) c4Init() {
	if c.Base.Cons < 4 {
		return
	}
	// includes A4's dew (the talent text does not say)
	c.Core.Player.AddVerdantDewRateMod(c4Key, func() float64 {
		if c.Core.Player.Active() == c.Index() && c.StatusIsActive(danceKey) {
			return c4DewRate
		}
		return 0
	})
}

func (c *char) c4OnSkill() {
	if c.Base.Cons < 4 {
		return
	}
	c.c4Src = c.Core.F
	c.c4ShredTick(c.c4Src)
}

func (c *char) c4ShredTick(src int) {
	if c.c4Src != src || !c.StatusIsActive(danceKey) {
		return
	}
	for _, e := range c.Core.Combat.EnemiesWithinArea(combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, c4ShredRadius), nil) {
		en, ok := e.(*enemy.Enemy)
		if !ok {
			continue
		}
		en.AddResistMod(info.ResistMod{
			Base:  modifier.NewBaseWithHitlag(c4ShredKey, int(c4Linger*60)),
			Ele:   attributes.Dendro,
			Value: -c4Shred,
		})
	}
	c.QueueCharTask(func() { c.c4ShredTick(src) }, c4ShredInterval)
}

// C6: her second Phantasm Performance hit becomes Lunar-Bloom DMG (85% EM),
// and an extra Lunar-Bloom hit (120% EM) follows (charge.go). In Ascendant
// Gleam her Lunar-Bloom DMG is elevated by 15%.
func (c *char) c6Init() {
	if c.Base.Cons < 6 || !c.ascendantGleam {
		return
	}
	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.ActorIndex != c.Index() || atk.Info.AttackTag != attacks.AttackTagDirectLunarBloom {
			return
		}
		if c.Core.Flags.LogDebug {
			c.Core.Log.NewEvent("nefer c6 elevation", glog.LogCharacterEvent, c.Index()).Write("bonus", c6Elevation)
		}
		atk.Info.Elevation += c6Elevation
	}, lunarbloomKey+"-c6")
}
