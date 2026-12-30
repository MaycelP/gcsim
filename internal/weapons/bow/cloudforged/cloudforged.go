package cloudforged

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

type Weapon struct {
	Index  int
	stacks int
}

const buffKey = "cloudforged-em"

func (w *Weapon) SetIndex(idx int) { w.Index = idx }
func (w *Weapon) Init() error      { return nil }

func NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	var w Weapon
	refine := p.Refine

	m := make([]float64, attributes.EndStatType)
	addStack := func() {
		if !char.StatModIsActive(buffKey) {
			w.stacks = 0
		}
		if w.stacks < 2 {
			w.stacks++
		}
		m[attributes.EM] = (30.0 + 10.0*float64(refine)) * float64(w.stacks)
		char.AddStatMod(character.StatMod{
			Base:         modifier.NewBaseWithHitlag(buffKey, 18*60),
			AffectedStat: attributes.EM,
			Amount: func() []float64 {
				return m
			},
		})
	}

	c.Events.Subscribe(event.OnEnergyChange, func(args ...any) {
		index := args[0].(*character.CharWrapper).Index()
		amount := args[2].(float64)

		if char.Index() != index || amount >= 0 {
			return
		}
		addStack()
	}, fmt.Sprintf("cloudforged-%v", char.Base.Key))

	// the energy drained by an Elemental Burst is also a decrease
	c.Events.Subscribe(event.OnEnergyBurst, func(args ...any) {
		index := args[0].(*character.CharWrapper).Index()
		preEnergy := args[1].(float64)
		amount := args[2].(float64)

		if char.Index() != index || preEnergy <= 0 || amount <= 0 {
			return
		}
		addStack()
	}, fmt.Sprintf("cloudforged-burst-%v", char.Base.Key))

	return &w, nil
}
