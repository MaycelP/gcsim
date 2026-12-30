package mualani

import (
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const (
	a1Delay        = 20
	a4StackDur     = 20 * 60
	a4MaxStackSize = 3
)

func (c *char) a1cb() info.AttackCBFunc {
	if c.Base.Ascension < 1 {
		return nil
	}
	done := false
	return func(a info.AttackCB) {
		if c.a1Count >= 2 {
			return
		}
		if done {
			return
		}
		if a.Target.Type() != info.TargettableEnemy {
			return
		}
		done = true
		c.a1Count++
		c.QueueCharTask(func() {
			if c.nightsoulState.HasBlessing() {
				c.nightsoulState.GeneratePoints(20)
				c.c2puffer()
				c.c4puffer()
			}
		}, a1Delay)
	}
}

func (c *char) a4() {
	if c.Base.Ascension < 4 {
		return
	}
	c.Core.Events.Subscribe(event.OnNightsoulBurst, func(args ...any) {
		// each stack lasts 20s on its own; at max stacks the oldest is replaced
		c.a4Stacks = append(c.a4Stacks, c.Core.F+a4StackDur)
		if len(c.a4Stacks) > a4MaxStackSize {
			c.a4Stacks = c.a4Stacks[1:]
		}
	}, "maulani-a4-nightsoul")
}

// a4ConsumeStacks returns the number of active Wavechaser's Exploits stacks and clears them
func (c *char) a4ConsumeStacks() int {
	count := 0
	for _, expiry := range c.a4Stacks {
		if expiry > c.Core.F {
			count++
		}
	}
	c.a4Stacks = nil
	return count
}
