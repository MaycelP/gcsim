package lohen

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/enemy"
)

// In Masterstroke, other party members' hits (summons too) feed Will to Win by
// their size against Lohen's Base ATK. Whether reaction damage counts is
// unknown; it is not counted (direct Lunar / Stellar hits are). The gates sit on
// each teammate in the game, so Lohen's hitlag must not extend them.
func (c *char) willInit() {
	c.Core.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		if _, ok := args[0].(*enemy.Enemy); !ok {
			return
		}
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		dmg, ok := args[2].(float64)
		if !ok {
			return
		}
		c.willOnDamage(ae, dmg)
	}, "lohen-will-to-win")
}

func willGateKey(tier string, idx int) string {
	return fmt.Sprintf("lohen-will-%v-%v", tier, idx)
}

func (c *char) willOnDamage(ae *info.AttackEvent, dmg float64) {
	idx := ae.Info.ActorIndex
	if idx < 0 || idx == c.Index() || !c.inMode() {
		return
	}
	tag := ae.Info.AttackTag
	if tag.IsReaction() && !tag.IsDirect() {
		return
	}
	if dmg <= 0 {
		return
	}
	base := c.Stat(attributes.BaseATK)
	gain := 0.0
	if dmg >= willThreshold*base {
		k := willGateKey("success", idx)
		if !c.StatusIsActive(k) {
			c.AddStatus(k, willGate, false)
			gain += willSuccess
		}
	} else {
		k := willGateKey("fail", idx)
		if !c.StatusIsActive(k) {
			c.AddStatus(k, willGate, false)
			gain += willFail
		}
	}
	if c.Base.Ascension >= 1 && dmg >= a1Ratio*base {
		k := willGateKey("a1", idx)
		if !c.StatusIsActive(k) {
			c.AddStatus(k, willGate, false)
			gain += a1Will
		}
	}
	if gain == 0 {
		return
	}
	c.will = min(c.will+gain*c.willEff, c.willMax)
	c.Core.Log.NewEvent("lohen will to win", glog.LogCharacterEvent, c.Index()).
		Write("from", idx).
		Write("dmg", dmg).
		Write("gain", gain*c.willEff).
		Write("will", c.will)
}

// willFactor is the talent % multiplier: 1 + ratio per Will to Win point.
func willFactor(will, ratio float64) float64 {
	return 1 + ratio*will
}
