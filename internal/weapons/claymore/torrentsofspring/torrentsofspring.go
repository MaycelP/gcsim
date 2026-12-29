package torrentsofspring

import (
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	atkKey     = "torrents-of-spring-atk"
	reactKey   = "torrents-of-spring-stellar-conduct-"
	measureKey = "torrents-of-spring-attendants-measure"
	measureDur = 15 * 60
)

type Weapon struct {
	Index int
	core  *core.Core
	char  *character.CharWrapper
	dmg   float64

	// kept for the rest of the fight once set (inferred, not in the text)
	enhanced bool
}

func (w *Weapon) SetIndex(idx int) { w.Index = idx }

// Init adds the Stellar-Conduct bonus to every party member. Two wielders' bonuses add
// (assumed).
func (w *Weapon) Init() error {
	key := reactKey + w.char.Base.Key.String()
	for _, ch := range w.core.Player.Chars() {
		idx := ch.Index()
		ch.AddReactBonusMod(character.ReactBonusMod{
			Base: modifier.NewBase(key, -1),
			Amount: func(ai info.AttackInfo) float64 {
				if ai.AttackTag != attacks.AttackTagDirectStellarConduct {
					return 0
				}
				if w.core.Player.Active() != idx {
					return 0
				}
				if !w.char.StatusIsActive(measureKey) {
					return 0
				}
				if w.enhanced {
					return 2 * w.dmg
				}
				return w.dmg
			},
		})
	}
	return nil
}

func NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	r := float64(p.Refine)
	w := &Weapon{
		core: c,
		char: char,
		dmg:  0.15 + 0.05*r,
	}
	atk := 0.12 + 0.04*r

	m := make([]float64, attributes.EndStatType)
	char.AddStatMod(character.StatMod{
		Base:         modifier.NewBase(atkKey, -1),
		AffectedStat: attributes.ATKP,
		Amount: func() []float64 {
			m[attributes.ATKP] = atk
			if w.isEnhanced() {
				m[attributes.ATKP] = 2 * atk
			}
			return m
		},
	})

	// hits from the wielder's attacks that trigger Stellar-Conduct, of any element. The reaction
	// is handled before OnEnemyDamage below grants the Measure, so a hit that both triggers
	// Stellar-Conduct and gives the first Measure does not enhance it (estimate).
	c.Events.Subscribe(event.OnStellarConduct, func(args ...any) {
		atk, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if atk.Info.ActorIndex != char.Index() {
			return
		}
		if !char.StatusIsActive(measureKey) {
			return
		}
		w.enhanced = true
	}, "torrents-of-spring-trigger-"+char.Base.Key.String())

	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		atk, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if atk.Info.ActorIndex != char.Index() {
			return
		}
		tag := atk.Info.AttackTag
		// hits that are considered to deal Stellar-Conduct reaction DMG, of any element. The
		// Measure is checked before this hit grants it (estimate, as above).
		if tag == attacks.AttackTagDirectStellarConduct && char.StatusIsActive(measureKey) {
			w.enhanced = true
		}
		if atk.Info.Element != attributes.Electro {
			return
		}
		// transformative reaction DMG is not an attack of the wielder
		if tag.IsReaction() && !tag.IsDirect() {
			return
		}
		// a buff on the wielder: extended by their hitlag
		char.AddStatus(measureKey, measureDur, true)
	}, "torrents-of-spring-measure-"+char.Base.Key.String())

	return w, nil
}

// isEnhanced: the further ATK and DMG bonus still need an active Measure.
func (w *Weapon) isEnhanced() bool {
	return w.enhanced && w.char.StatusIsActive(measureKey)
}
