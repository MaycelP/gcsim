package adventurer

import (
	"github.com/genshinsim/gcsim/pkg/core"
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

// 2-Piece Bonus: Max HP increased by 1,000.
// 4-Piece Bonus: Opening a chest regenerates 30% Max HP over 5s. No effect in the sim.
func NewSet(c *core.Core, char *character.CharWrapper, count int, param map[string]int) (info.Set, error) {
	s := Set{Count: count}

	if count >= 2 {
		m := make([]float64, attributes.EndStatType)
		m[attributes.HP] = 1000
		char.AddStatMod(character.StatMod{
			Base:         modifier.NewBase("adventurer-2pc", -1),
			AffectedStat: attributes.HP,
			Amount: func() []float64 {
				return m
			},
		})
	}

	return &s, nil
}
