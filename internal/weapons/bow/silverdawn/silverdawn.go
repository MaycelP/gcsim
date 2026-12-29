package silverdawn

import (
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	bequestKey   = "silverdawn-white-crowns-bequest"
	bequestDur   = 6 * 60
	extendDur    = 3 * 60
	maxExtends   = 8
	extendICDKey = "silverdawn-extend-icd"
	extendICD    = 6 // 0.1s
	energyICDKey = "silverdawn-energy-icd"
	energyICD    = 18 * 60
)

type Weapon struct {
	Index   int
	extends int
}

func (w *Weapon) SetIndex(idx int) { w.Index = idx }
func (w *Weapon) Init() error      { return nil }

func NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	w := &Weapon{}
	r := float64(p.Refine)
	energy := 9.5 + 0.5*r

	mATK := make([]float64, attributes.EndStatType)
	mATK[attributes.ATKP] = 0.28 + 0.12*r
	char.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("silverdawn-atk", -1),
		AffectedStat: attributes.ATKP,
		Amount: func() []float64 {
			if !char.StatusIsActive(bequestKey) {
				return nil
			}
			return mATK
		},
	})

	// Stellar Glimmer reaction CRIT DMG on the wielder's direct Stellar-Conduct and Stellar Swirl
	// hits. Stellar Swirl reaction DMG is handled per contribution below.
	mCD := make([]float64, attributes.EndStatType)
	mCD[attributes.CD] = 0.28 + 0.12*r
	char.AddAttackMod(character.AttackMod{
		Base: modifier.NewBase("silverdawn-cd", -1),
		Amount: func(atk *info.AttackEvent, _ info.Target) []float64 {
			if !char.StatusIsActive(bequestKey) {
				return nil
			}
			if !atk.Info.AttackTag.IsStellarDirect() {
				return nil
			}
			return mCD
		},
	})
	c.Events.Subscribe(event.OnSpecialReactionContrib, func(args ...any) {
		atk, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if atk.Info.ActorIndex != char.Index() {
			return
		}
		if !atk.Info.AttackTag.IsStellarReact() {
			return
		}
		if !char.StatusIsActive(bequestKey) {
			return
		}
		atk.Snapshot.Stats[attributes.CD] += mCD[attributes.CD]
	}, "silverdawn-cd-contrib-"+char.Base.Key.String())

	// a new Skill or Burst replaces the Bequest with a fresh one, with 8 new extensions
	onSkillOrBurst := func(args ...any) {
		if c.Player.Active() != char.Index() {
			return
		}
		w.extends = 0
		// a buff on the wielder: extended by their hitlag
		char.AddStatus(bequestKey, bequestDur, true)
	}
	c.Events.Subscribe(event.OnSkill, onSkillOrBurst, "silverdawn-skill-"+char.Base.Key.String())
	c.Events.Subscribe(event.OnBurst, onSkillOrBurst, "silverdawn-burst-"+char.Base.Key.String())

	proc := func() {
		// the Energy does not need an active Bequest
		if !char.StatusIsActive(energyICDKey) {
			char.AddStatus(energyICDKey, energyICD, false)
			char.AddEnergy("silverdawn", energy)
		}
		if !char.StatusIsActive(bequestKey) {
			return
		}
		if char.StatusIsActive(extendICDKey) {
			return
		}
		if w.extends >= maxExtends {
			return
		}
		char.AddStatus(extendICDKey, extendICD, false)
		w.extends++
		char.ExtendStatus(bequestKey, extendDur)
	}

	// triggers a Stellar Glimmer reaction
	onReaction := func(args ...any) {
		atk, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if atk.Info.ActorIndex != char.Index() {
			return
		}
		proc()
	}
	c.Events.Subscribe(event.OnStellarConduct, onReaction, "silverdawn-stellar-conduct-"+char.Base.Key.String())
	c.Events.Subscribe(event.OnStellarSwirl, onReaction, "silverdawn-stellar-swirl-"+char.Base.Key.String())

	// deals Stellar Glimmer reaction DMG
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		atk, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if atk.Info.ActorIndex != char.Index() {
			return
		}
		if !atk.Info.AttackTag.IsStellar() {
			return
		}
		proc()
	}, "silverdawn-dmg-"+char.Base.Key.String())

	return w, nil
}
