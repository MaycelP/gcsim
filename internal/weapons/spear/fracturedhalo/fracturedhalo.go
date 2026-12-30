package fracturedhalo

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	AtkpBuff = "fracturedhalo-atkp"
	LcBuff   = "fracturedhalo-lc-buff"
)

type Weapon struct {
	Index int
	core  *core.Core
}

func lcBonus(refine int) float64 { return 0.30 + float64(refine)*0.10 }

func (w *Weapon) SetIndex(idx int) { w.Index = idx }
func (w *Weapon) Init() error {
	// added in Init so that party members in later slots also get the buff
	//
	// Copies share one mod key and only the last one's mod remains, so it checks every wearer.
	// TODO: How does buff from a different refine fractured halo work? Two
	// active Electrifying Edicts do not stack here; the highest one applies.
	for _, ch := range w.core.Player.Chars() {
		ch.AddReactBonusMod(character.ReactBonusMod{
			Base: modifier.NewBase("fracturedhalo-lc-dmg", -1),
			Amount: func(ai info.AttackInfo) float64 {
				switch ai.AttackTag {
				case attacks.AttackTagDirectLunarCharged:
				case attacks.AttackTagReactionLunarCharge:
				default:
					return 0
				}
				bonus := 0.0
				for _, wearer := range w.core.Player.Chars() {
					if wearer.Weapon.Key != keys.FracturedHalo {
						continue
					}
					if !wearer.StatusIsActive(LcBuff) {
						continue
					}
					bonus = max(bonus, lcBonus(wearer.Weapon.Refine))
				}
				return bonus
			},
		})
	}
	return nil
}

// After an Elemental Skill or Elemental Burst is used, ATK is increased by 24%/30%/36%/42%/48% for 20s.
// If the equipping character creates a Shield while this effect is active, they will
// gain the Electrifying Edict effect for 20s: All nearby party members
// deal 40%/50%/60%/70%/80% more Lunar-Charged DMG.
func NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	r := p.Refine
	w := &Weapon{
		core: c,
	}

	mAtk := make([]float64, attributes.EndStatType)
	mAtk[attributes.ATKP] = 0.18 + float64(r)*0.06

	atkBuffHook := func(args ...any) {
		if c.Player.Active() != char.Index() {
			return
		}

		char.AddStatMod(character.StatMod{
			Base: modifier.NewBaseWithHitlag(AtkpBuff, 20*60),
			Amount: func() []float64 {
				return mAtk
			},
		})
	}

	c.Events.Subscribe(event.OnBurst, atkBuffHook, fmt.Sprintf("fracturedhalo-burst-%v", char.Base.Key.String()))
	c.Events.Subscribe(event.OnSkill, atkBuffHook, fmt.Sprintf("fracturedhalo-skill-%v", char.Base.Key.String()))

	c.Events.Subscribe(event.OnShielded, func(args ...any) {
		shd := args[0].(shield.Shield)
		if shd.ShieldOwner() != char.Index() {
			return
		}
		if !char.StatModIsActive(AtkpBuff) {
			return
		}
		char.AddStatus(LcBuff, 20*60, true)
	}, fmt.Sprintf("fracturedhalo-shield-%v", char.Base.Key.String()))

	return w, nil
}
