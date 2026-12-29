package player

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/glog"
)

const (
	MaxVerdantDew      = 3
	verdantDewEndFrame = 149
	maxPartialDew      = 146
)

// verdantDewMod is a Verdant Dew rate modifier or an extra source of dew.
// amount is read every frame; 0 means the modifier is currently off.
type verdantDewMod struct {
	key    string
	amount func() float64
}

func addVerdantDewMod(mods []verdantDewMod, key string, amount func() float64) []verdantDewMod {
	for i := range mods {
		if mods[i].key == key {
			mods[i].amount = amount
			return mods
		}
	}
	return append(mods, verdantDewMod{key: key, amount: amount})
}

// AddVerdantDewRateMod adds (or replaces, by key) a Verdant Dew generation
// rate modifier: the dew gained each frame is multiplied by 1 + the sum of
// every modifier's amount (e.g. 0.25 for 25% faster).
func (h *Handler) AddVerdantDewRateMod(key string, amount func() float64) {
	h.verdantDewRateMods = addVerdantDewMod(h.verdantDewRateMods, key, amount)
}

// AddVerdantDewSource adds (or replaces, by key) a source of Verdant Dew that needs no recent
// Lunar-Bloom. amount is partial dew per frame: the base is 1 (12 per 0.1 s in game) and 146
// partials make a dew.
func (h *Handler) AddVerdantDewSource(key string, amount func() float64) {
	h.verdantDewSources = addVerdantDewMod(h.verdantDewSources, key, amount)
}

// PartialVerdantDew returns the partial dew gathered toward the next dew.
func (h *Handler) PartialVerdantDew() float64 {
	return h.partialDew
}

// this has to be checked after the animation handler, since the task is set by the handler
func (h *Handler) verdantDewTick() {
	if h.verdantDew >= 3 {
		return
	}

	gain := 0.0
	if h.verdantDewExpiryFrame >= *h.F {
		if h.verdantDewExpiryFrame == *h.F {
			h.Log.NewEvent("verdant dew generation stopped", glog.LogElementEvent, -1)
		}
		gain = 1
	}
	for _, s := range h.verdantDewSources {
		if v := s.amount(); v > 0 {
			gain += v
		}
	}
	if gain <= 0 {
		return
	}
	if len(h.verdantDewRateMods) > 0 {
		mult := 1.0
		for _, m := range h.verdantDewRateMods {
			mult += m.amount()
		}
		gain *= mult
	}

	// The overflow above a full dew carries over, so modifiers change the long-run rate by
	// exactly their amount. Whether the game keeps the overflow is not known.
	h.partialDew += gain
	if h.partialDew >= maxPartialDew {
		h.AddVerdantDew()
		h.partialDew -= maxPartialDew
	}
}

func (h *Handler) OnLunarBloom() {
	verdantDewEnd := *h.F + verdantDewEndFrame
	h.Tasks.Add(func() { h.verdantDewExpiryFrame = verdantDewEnd }, 1)
}

// sets verdant dew to an amt between 0 and 3, inclusive.
func (h *Handler) SetVerdantDew(amt int) {
	h.verdantDew = max(min(amt, 3), 0)
	h.Log.NewEvent(fmt.Sprintf("verdant dew set to %v", h.verdantDew), glog.LogElementEvent, -1)
}

func (h *Handler) AddVerdantDew() {
	if h.verdantDew >= MaxVerdantDew {
		return
	}
	h.verdantDew++

	h.Log.NewEvent(fmt.Sprintf("verdant dew gained: %v", h.verdantDew), glog.LogElementEvent, -1).Write("max", MaxVerdantDew)
}

// returns the number of verdant and moonridge dew the player has
func (h *Handler) Dew() int {
	return h.verdantDew + h.moonridgeDew
}

func (h *Handler) ConsumeDew(amt int) int {
	consumed := 0

	if h.verdantDew > 0 {
		consumed += h.consumeVerdantDew(amt)
	}

	if amt == consumed {
		return consumed
	}

	if h.moonridgeDew > 0 {
		consumed += h.consumeMoonridgeDew(amt - consumed)
	}

	return consumed
}

// returns the number of verdant  dew the player has
func (h *Handler) VerdantDew() int {
	return h.verdantDew
}

func (h *Handler) consumeVerdantDew(amt int) int {
	consumed := min(amt, h.verdantDew)
	h.verdantDew -= consumed
	h.Log.NewEvent(fmt.Sprintf("%v verdant dew consumed: %v", consumed, h.verdantDew), glog.LogElementEvent, -1).Write("max", MaxVerdantDew)
	return consumed
}

// Moonridge Dew, Columbina A4 special resource for lunar bloom

// sets moonridge dew to an amt between 0 and 3, inclusive.
func (h *Handler) SetMoonridgeDew(amt int) {
	h.moonridgeDew = max(min(amt, 3), 0)
	h.Log.NewEvent(fmt.Sprintf("moonridge dew set to %v", h.moonridgeDew), glog.LogElementEvent, -1)
}

// returns the number of moonridge dew the player has
func (h *Handler) MoonridgeDew() int {
	return h.moonridgeDew
}

func (h *Handler) AddMoonridgeDew() {
	if h.moonridgeDew >= MaxVerdantDew {
		return
	}
	h.moonridgeDew++
	h.Log.NewEvent(fmt.Sprintf("moonridge dew gained: %v", h.moonridgeDew), glog.LogElementEvent, -1).Write("max", MaxVerdantDew)
}

func (h *Handler) consumeMoonridgeDew(amt int) int {
	consumed := min(amt, h.moonridgeDew)
	h.moonridgeDew -= consumed
	h.Log.NewEvent(fmt.Sprintf("%v moonridge dew consumed: %v", consumed, h.moonridgeDew), glog.LogElementEvent, -1).Write("max", MaxVerdantDew)
	return consumed
}
