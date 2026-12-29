package empyreansojourn

import (
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

type Set struct {
	Index int
	Count int
}

func (s *Set) SetIndex(idx int) { s.Index = idx }
func (s *Set) GetCount() int    { return s.Count }
func (s *Set) Init() error      { return nil }

func NewSet(c *core.Core, char *character.CharWrapper, count int, param map[string]int) (info.Set, error) {
	s := &Set{Count: count}

	if count >= 2 {
		m := make([]float64, attributes.EndStatType)
		m[attributes.ER] = 0.20
		char.AddStatMod(character.StatMod{
			Base:         modifier.NewBase("empyrean-sojourn-2pc", -1),
			AffectedStat: attributes.ER,
			Amount: func() []float64 {
				return m
			},
		})
	}

	if count < 4 {
		return s, nil
	}

	// Only the first sentence of the 4pc text states an effect; the second promises a later one.
	m := make([]float64, attributes.EndStatType)
	m[attributes.DmgP] = 0.25
	char.AddAttackMod(character.AttackMod{
		Base: modifier.NewBase("empyrean-sojourn-4pc", -1),
		Amount: func(atk *info.AttackEvent, _ info.Target) []float64 {
			switch atk.Info.AttackTag {
			case attacks.AttackTagElementalArt,
				attacks.AttackTagElementalArtHold,
				attacks.AttackTagElementalBurst:
				return m
			}
			return nil
		},
	})

	return s, nil
}
