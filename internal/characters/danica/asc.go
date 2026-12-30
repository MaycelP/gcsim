package danica

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
	"github.com/genshinsim/gcsim/pkg/reactable"
)

// The utility passive (Swift Stride in Sheer Cold) is not implemented: the sim has no Sheer Cold.

const (
	stellarBonusKey = "danica-stellar-bonus"
	a1ElectroKey    = "danica-a1-electro"
	a1CryoKey       = "danica-a1-cryo"
	a4ATKKey        = "danica-a4-atk"
	a4SpdKey        = "danica-a4-atkspd"

	a1Electro      = 0.15
	a1RadianceCryo = 0.30
	a4ATK          = 0.20
	a4Spd          = 0.20
	a4MaxStacks    = 3
)

func (c *char) inRadiance() bool {
	return c.StatusIsActive(reactable.PolestarFieldKey)
}

// When party members trigger Superconduct, it will be changed to Stellar-Conduct, and party
// members' Base Stellar-Conduct DMG will be increased based on Danica's ATK: Every 100 ATK she has
// increases the Base Stellar-Conduct DMG by 0.7%. The maximum increase that can be gained this way
// is 14%.
// How it stacks with other Base Stellar-Conduct bonuses is not stated; it is added on top.
func (c *char) stellarInit() {
	c.Core.Flags.Custom[reactable.StellarConductEnableKey] = 1

	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.AttackTag != attacks.AttackTagDirectStellarConduct {
			return
		}

		bonus := min(c.TotalAtk()/100.0*0.007, 0.14)

		if c.Core.Flags.LogDebug {
			c.Core.Log.NewEvent("danica adding stellar base damage", glog.LogCharacterEvent, c.Index()).Write("bonus", bonus)
		}

		atk.Info.BaseDmgBonus += bonus
	}, stellarBonusKey)
}

// A1: The Storm Anchor also reduces nearby opponents' Electro RES by 15%.
// Radiance: Stellar-Conduct: Opponents near the Storm Anchor have their Electro RES reduced by an
// additional 15% and their Cryo RES reduced by 30%.
// The game refreshes a 1s debuff every 0.3s; here each hit applies it for 1 frame.
func (c *char) a1Init() {
	if c.Base.Ascension < 1 {
		return
	}
	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		t, ok := args[0].(info.Enemy)
		if !ok || !c.anchorLive() || !t.IsWithinArea(c.anchorArea()) {
			return
		}
		electro := a1Electro
		if c.inRadiance() {
			electro += a1Electro
			t.AddResistMod(info.ResistMod{
				Base:  modifier.NewBaseWithHitlag(a1CryoKey, 1),
				Ele:   attributes.Cryo,
				Value: -a1RadianceCryo,
			})
		}
		t.AddResistMod(info.ResistMod{
			Base:  modifier.NewBaseWithHitlag(a1ElectroKey, 1),
			Ele:   attributes.Electro,
			Value: -electro,
		})
	}, "danica-a1-shred")
}

// A4: After using Will to Purge, Danica gains 20% ATK SPD, and her Normal Attacks using the Storm
// Anchor grant her an additional 25 Will to Cleanse when they hit an opponent. The above effects
// can stack up to 3 times. Danica gains 20% ATK after using Will to Protect. Each of these effects
// lasts until its corresponding Attendant Form ends.
func (c *char) a4AddStack() {
	if c.Base.Ascension < 4 {
		return
	}
	c.a4Stacks = min(c.a4Stacks+1, a4MaxStacks)
}

func (c *char) a4Init() {
	if c.Base.Ascension < 4 {
		return
	}
	mATK := make([]float64, attributes.EndStatType)
	mATK[attributes.ATKP] = a4ATK
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBase(a4ATKKey, -1),
		AffectedStat: attributes.ATKP,
		Amount: func() []float64 {
			if c.form != formGuardian {
				return nil
			}
			return mATK
		},
	})
	mSpd := make([]float64, attributes.EndStatType)
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBase(a4SpdKey, -1),
		AffectedStat: attributes.AtkSpd,
		Amount: func() []float64 {
			if c.form != formCombat || c.a4Stacks == 0 {
				return nil
			}
			mSpd[attributes.AtkSpd] = a4Spd * float64(c.a4Stacks)
			return mSpd
		},
	})
}
