package venti

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	stormeyeKey          = "venti-stormeye"
	stormeyeDuration     = 8 * 60
	stormeyeTickInterval = 24
	stormeyeExtICDKey    = "venti-hexerei-stormeye-extend-icd"
	stormeyeExt          = 60
	stormeyeExtCD        = 30
	stormeyeExtICD       = 6
	stormeyeExtMax       = 2
	hexDmgKey            = "venti-hexerei-dmg"
	hexStormeyeBoostKey  = "venti-hexerei-stormeye-boost"
	hexSwirlDuration     = 4 * 60
	hexDmgBonus          = 0.5
	hexStormeyeMult      = 1.35
)

// secretRite reports whether Hexerei: Secret Rite is active for Venti.
func (c *char) secretRite() bool {
	return c.IsHexerei && c.Core.Player.GetHexereiCount() >= 2
}

// Hexerei: Secret Rite:
// While the Stormeye created by Wind's Grand Ode is active, for 4s after a nearby active character
// triggers a Swirl or Stellar Swirl reaction, that character's DMG is increased by 50%, and Venti's
// Stormeye deals 135% of its original DMG.
//
// Assumed: the 50% is a DMG Bonus on the character's hitlag-affected timer and outlasts the
// Stormeye; the 135% ignores hitlag; Venti's own swirls count while he is active; only swirls
// on enemies count. "Nearby" is not checked.
func (c *char) hexInit() {
	if !c.secretRite() {
		return
	}
	c.hexDmgBuff = make([]float64, attributes.EndStatType)
	c.hexDmgBuff[attributes.DmgP] = hexDmgBonus

	onSwirl := func(args ...any) {
		if _, ok := args[0].(*enemy.Enemy); !ok {
			return
		}
		atk := args[1].(*info.AttackEvent)
		if !c.StatusIsActive(stormeyeKey) {
			return
		}
		if atk.Info.ActorIndex != c.Core.Player.Active() {
			return
		}
		char := c.Core.Player.ByIndex(atk.Info.ActorIndex)
		char.AddAttackMod(character.AttackMod{
			Base: modifier.NewBaseWithHitlag(hexDmgKey, hexSwirlDuration),
			Amount: func(_ *info.AttackEvent, _ info.Target) []float64 {
				return c.hexDmgBuff
			},
		})
		c.AddStatus(hexStormeyeBoostKey, hexSwirlDuration, false)
	}
	for _, evt := range []event.Event{
		event.OnSwirlPyro,
		event.OnSwirlHydro,
		event.OnSwirlElectro,
		event.OnSwirlCryo,
		event.OnStellarSwirl,
	} {
		c.Core.Events.Subscribe(evt, onSwirl, hexDmgKey)
	}
}

// stormeyeBoost applies Secret Rite's 135% to a Stormeye tick. Including the absorbed element's
// DoT is an assumption.
func (c *char) stormeyeBoost(ai info.AttackInfo) info.AttackInfo {
	if c.StatusIsActive(hexStormeyeBoostKey) {
		ai.Mult *= hexStormeyeMult
	}
	return ai
}

// hexAttack fires the Normal Attack's arrows under Secret Rite: an arrow released while the Stormeye
// is up becomes a Windsunder Arrow, otherwise it is the usual Physical arrow.
//
// Assumption: the conversion is decided when each arrow is released, not when the attack starts
// or lands.
func (c *char) hexAttack(ai info.AttackInfo, travel int) {
	counter := c.NormalCounter
	ap := combat.NewBoxHit(
		c.Core.Combat.Player(),
		c.Core.Combat.PrimaryTarget(),
		info.Point{Y: -0.5},
		0.1,
		1,
	)
	for i, mult := range attack[counter] {
		c.Core.Tasks.Add(func() {
			if c.StatusIsActive(stormeyeKey) {
				c.windsunderArrow(counter, mult, travel)
				return
			}
			ai.Mult = mult[c.TalentLvlAttack()]
			c.Core.QueueAttack(ai, ap, 0, travel)
		}, attackHitmarks[counter][i])
	}
}

// Hexerei: Secret Rite:
// While the Stormeye is active, Venti's Normal Attacks are converted into enemy-piercing Windsunder
// Arrows that deal more Anemo DMG to opponents along the path. The arrow deals the talent's
// "Windsunder Arrow DMG" (a percentage of the Normal Attack hit's DMG).
//
// Each arrow of a multi-arrow hit is converted. Assumed: standard Normal Attack ICD, 1U gauge,
// and the Physical arrows' release frames and travel time.
func (c *char) windsunderArrow(counter int, mult []float64, travel int) {
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       fmt.Sprintf("Windsunder Arrow %v", counter),
		AttackTag:  attacks.AttackTagNormal,
		ICDTag:     attacks.ICDTagNormalAttack,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypePierce,
		Element:    attributes.Anemo,
		Durability: 25,
		Mult:       mult[c.TalentLvlAttack()] * windsunder[c.TalentLvlAttack()],
	}

	// a line from the player through the primary target; estimate: 0.1 wide, 15 long
	dist := c.Core.Combat.Player().Pos().Sub(c.Core.Combat.PrimaryTarget().Pos()).Magnitude()
	ap := combat.NewBoxHit(
		c.Core.Combat.Player(),
		c.Core.Combat.PrimaryTarget(),
		info.Point{Y: -dist},
		0.1,
		15,
	)

	c.Core.QueueAttack(ai, ap, 0, travel, c.stormeyeExtendCB, c.c2HexArrowCB())
	c.c1Hex(ai, travel)
}

// Hexerei: Secret Rite:
// When Venti's Normal Attacks hit opponents, Stormeye's duration is increased by 1s, and its CD is
// increased by 0.5s. This effect can be triggered once every 0.1s and up to 2 times after each use
// of Wind's Grand Ode.
//
// Assumed: arrows that land while Venti is off-field do not trigger it, nor do C1's tracking
// arrows or Physical arrows; the 0.1s is hitlag-affected.
func (c *char) stormeyeExtendCB(a info.AttackCB) {
	if a.Target.Type() != info.TargettableEnemy {
		return
	}
	if !c.StatusIsActive(stormeyeKey) {
		return
	}
	if c.Core.Player.Active() != c.Index() {
		return
	}
	if c.stormeyeExtensions >= stormeyeExtMax {
		return
	}
	if c.StatusIsActive(stormeyeExtICDKey) {
		return
	}
	c.AddStatus(stormeyeExtICDKey, stormeyeExtICD, true)
	c.stormeyeExtensions++

	c.ExtendStatus(stormeyeKey, stormeyeExt)
	// a negative reduction increases the remaining cooldown
	c.ReduceActionCooldown(action.ActionBurst, -stormeyeExtCD)
	c.queueStormeyeExtraTicks()

	c.Core.Log.NewEvent("venti hexerei: stormeye extended", glog.LogCharacterEvent, c.Index()).
		Write("extensions", c.stormeyeExtensions).
		Write("stormeye_expiry", c.StatusExpiry(stormeyeKey)).
		Write("burst_cd_expiry", c.Cooldown(action.ActionBurst))
}

// queueStormeyeExtraTicks keeps the Stormeye ticking on its 24f grid until its (extended) end.
//
// The absorbed DoT is a fixed series on its own 24f grid, so each extra Stormeye tick adds one
// tick to the end of that series; an absorption after an extension includes those queued so far.
// Assumptions: this tick spacing, and checking for absorption only in the base 8s.
func (c *char) queueStormeyeExtraTicks() {
	end := c.StatusExpiry(stormeyeKey)
	for f := c.stormeyeLastTick + stormeyeTickInterval; f < end; f += stormeyeTickInterval {
		c.Core.Tasks.Add(c.stormeyeExtraTick, f-c.Core.F)
		c.stormeyeLastTick = f
		c.stormeyeExtraTicks++
		if c.qAbsorb != attributes.NoElement {
			c.absorbedLastTick += stormeyeTickInterval
			c.Core.Tasks.Add(c.absorbedTick, c.absorbedLastTick-c.Core.F)
		}
	}
}

// a4AtStormeyeEnd runs A4 once the Stormeye has ended, waiting out any Secret Rite extension.
func (c *char) a4AtStormeyeEnd() {
	if rem := c.StatusDuration(stormeyeKey); rem > 0 {
		c.Core.Tasks.Add(c.a4AtStormeyeEnd, rem)
		return
	}
	c.a4()
}
