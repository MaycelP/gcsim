package travelingdoctor

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/event"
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

// 2-Piece Bonus: Increases incoming healing by 20%.
// 4-Piece Bonus: Using Elemental Burst restores 20% HP.
func NewSet(c *core.Core, char *character.CharWrapper, count int, param map[string]int) (info.Set, error) {
	s := Set{Count: count}

	if count >= 2 {
		char.AddHealBonusMod(character.HealBonusMod{
			Base: modifier.NewBase("travelingdoctor-2pc", -1),
			Amount: func() float64 {
				return 0.2
			},
		})
	}
	if count >= 4 {
		c.Events.Subscribe(event.OnBurst, func(args ...any) {
			if c.Player.Active() != char.Index() {
				return
			}
			c.Player.Heal(info.HealInfo{
				Caller:  char.Index(),
				Target:  char.Index(),
				Type:    info.HealTypePercent,
				Message: "Traveling Doctor (4pc)",
				Src:     0.2,
			})
		}, fmt.Sprintf("travelingdoctor-4pc-%v", char.Base.Key.String()))
	}

	return &s, nil
}
