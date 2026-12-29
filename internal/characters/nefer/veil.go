package nefer

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/core/stacks"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

// Veil of Falsehood (A1): each stack lasts 9 s (C2: 14 s), cap 3 (C2: 5), a new stack at the
// cap refreshing the oldest. In Ascendant Gleam, adding a stack at the cap gives EM +100 for
// 8 s (C2: +200, at 5 only). Phantasm hits gain 8% per stack. Stacks need no Moonsign.

func (c *char) veilInit() {
	c.veilCap = a1VeilMax
	c.veilDur = a1VeilDur * 60
	if c.Base.Cons >= 2 {
		c.veilCap += c2Stacks
		c.veilDur += c2Dur * 60
	}
	c.veil = stacks.NewMultipleRefreshNoRemove(c.veilCap, c.QueueCharTask, &c.Core.F)
	c.veilEMBuff = make([]float64, attributes.EndStatType)
}

func (c *char) veilCount() int {
	if c.veil == nil {
		return 0
	}
	return c.veil.Count()
}

func (c *char) addVeil(n int, src string) {
	if c.Base.Ascension < 1 {
		return
	}
	for range n {
		c.veil.Add(c.veilDur)
		count := c.veil.Count()
		c.Core.Log.NewEvent("nefer veil", glog.LogCharacterEvent, c.Index()).
			Write("stacks", count).
			Write("src", src)
		if !c.ascendantGleam || count != c.veilCap {
			continue
		}
		em := float64(a1VeilEM)
		if c.Base.Cons >= 2 {
			em = c2EM
		}
		c.veilEMBuff[attributes.EM] = em
		c.AddStatMod(character.StatMod{
			Base:         modifier.NewBaseWithHitlag(veilEMKey, a1VeilEMDur*60),
			AffectedStat: attributes.EM,
			Amount: func() []float64 {
				return c.veilEMBuff
			},
		})
	}
}

// consumeVeil removes every stack and returns how many there were.
func (c *char) consumeVeil() int {
	n := c.veilCount()
	c.veil = stacks.NewMultipleRefreshNoRemove(c.veilCap, c.QueueCharTask, &c.Core.F)
	c.Core.Log.NewEvent("nefer veil", glog.LogCharacterEvent, c.Index()).
		Write("stacks", 0).
		Write("src", "burst")
	return n
}
