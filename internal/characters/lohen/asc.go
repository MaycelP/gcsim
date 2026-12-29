package lohen

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	// A3 When the Mood Strikes
	a3Base         = 9 * 60
	a3Extra        = 6 * 60
	a3CD           = 18 * 60
	highSpiritsKey = "lohen-high-spirits"
	a3CDKey        = "lohen-high-spirits-icd"

	a4SelfKey  = "lohen-a4-self"
	a4OtherKey = "lohen-a4"

	// Hexerei: Secret Rite
	hexThreshold = 0.5
	hexDmg       = 0.4
	hexDur       = 6 * 60
	hexKey       = "lohen-secret-rite"
)

// a3OnModeEnter gives High Spirits at Unforeseen Strike.
func (c *char) a3OnModeEnter() {
	if c.StatusIsActive(a3CDKey) {
		return
	}
	c.AddStatus(a3CDKey, a3CD, true)
	dur := a3Base
	if c.a3Qualifies() {
		dur += a3Extra
	}
	c.AddStatus(highSpiritsKey, dur, true)
	c.Core.Log.NewEvent("lohen a3 high spirits", glog.LogCharacterEvent, c.Index()).
		Write("dur", dur)
}

// a3Qualifies: another member has a talent level of at least Lohen's Skill level
// without High Spirits. Constellation levels count on both sides; unknown
// whether the game compares base levels.
func (c *char) a3Qualifies() bool {
	own := c.Character.TalentLvlSkill()
	for _, ch := range c.Core.Player.Chars() {
		if ch.Index() == c.Index() {
			continue
		}
		if ch.TalentLvlAttack() >= own || ch.TalentLvlSkill() >= own || ch.TalentLvlBurst() >= own {
			return true
		}
	}
	return false
}

// a4Init: in Masterstroke, another member's Cryo reaction gives that member and
// Lohen ATK. Stellar Swirl only reacts with Cryo / Frozen auras.
func (c *char) a4Init() {
	if c.Base.Ascension < 4 {
		return
	}
	other := make([]float64, attributes.EndStatType)
	other[attributes.ATKP] = a4Other
	self := make([]float64, attributes.EndStatType)
	self[attributes.ATKP] = a4Self

	f := func(args ...any) {
		if _, ok := args[0].(*enemy.Enemy); !ok {
			return
		}
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		idx := ae.Info.ActorIndex
		if idx < 0 || idx == c.Index() || !c.inMode() {
			return
		}
		c.Core.Player.ByIndex(idx).AddStatMod(character.StatMod{
			Base:         modifier.NewBase(a4OtherKey, a4Dur*60),
			AffectedStat: attributes.ATKP,
			Amount:       func() []float64 { return other },
		})
		c.AddStatMod(character.StatMod{
			Base:         modifier.NewBase(a4SelfKey, a4Dur*60),
			AffectedStat: attributes.ATKP,
			Amount:       func() []float64 { return self },
		})
	}
	for _, ev := range []event.Event{
		event.OnMelt, event.OnFrozen, event.OnSuperconduct, event.OnSwirlCryo,
		event.OnCrystallizeCryo, event.OnStellarConduct, event.OnStellarSwirl,
	} {
		c.Core.Events.Subscribe(ev, f, "lohen-a4")
	}
}

// hexOnConsume: Secret Rite. An Etched's 4th hit or the burst gadget that
// consumed enough Will to Win gives Normal and Charged Attack DMG.
func (c *char) hexOnConsume(consumed float64) {
	if !c.IsHexerei || c.Core.Player.GetHexereiCount() < 2 {
		return
	}
	if consumed < hexThreshold*c.willMax {
		return
	}
	m := make([]float64, attributes.EndStatType)
	m[attributes.DmgP] = hexDmg
	c.AddAttackMod(character.AttackMod{
		Base: modifier.NewBase(hexKey, hexDur),
		Amount: func(atk *info.AttackEvent, t info.Target) []float64 {
			switch atk.Info.AttackTag {
			case attacks.AttackTagNormal, attacks.AttackTagExtra:
				return m
			}
			return nil
		},
	})
	c.Core.Log.NewEvent("lohen hexerei secret rite", glog.LogCharacterEvent, c.Index()).
		Write("consumed", consumed)
}
