package epochaladvent

import (
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	maxSparks = 2
	lossEvery = 3 * 60
	cr        = 0.2
	stellarCR = 0.2
)

type Set struct {
	Index int
	Count int

	core   *core.Core
	char   *character.CharWrapper
	sparks int
	// src is bumped whenever the on-field loss timer is restarted or removed
	src int
}

func (s *Set) SetIndex(idx int) { s.Index = idx }
func (s *Set) GetCount() int    { return s.Count }
func (s *Set) Init() error      { return nil }

func NewSet(c *core.Core, char *character.CharWrapper, count int, param map[string]int) (info.Set, error) {
	s := &Set{
		Count: count,
		core:  c,
		char:  char,
	}

	if count >= 2 {
		m := make([]float64, attributes.EndStatType)
		m[attributes.ATKP] = 0.18
		char.AddStatMod(character.StatMod{
			Base:         modifier.NewBase("epochal-advent-2pc", -1),
			AffectedStat: attributes.ATKP,
			Amount: func() []float64 {
				return m
			},
		})
	}

	if count < 4 {
		return s, nil
	}

	onSkillOrBurst := func(args ...any) {
		if c.Player.Active() != char.Index() {
			return
		}
		s.gainSpark()
	}
	c.Events.Subscribe(event.OnSkill, onSkillOrBurst, "epochal-advent-4pc-skill-"+char.Base.Key.String())
	c.Events.Subscribe(event.OnBurst, onSkillOrBurst, "epochal-advent-4pc-burst-"+char.Base.Key.String())

	// Estimate: each Normal Attack action gives 1 Starspark.
	c.Events.Subscribe(event.OnActionExec, func(args ...any) {
		idx, ok := args[0].(int)
		if !ok || idx != char.Index() {
			return
		}
		if a, ok := args[1].(action.Action); !ok || a != action.ActionAttack {
			return
		}
		s.gainSpark()
	}, "epochal-advent-4pc-attack-"+char.Base.Key.String())

	// The loss timer runs only on-field; coming back with a Starspark starts a new one.
	c.Events.Subscribe(event.OnCharacterSwap, func(args ...any) {
		prev, ok := args[0].(int)
		if !ok {
			return
		}
		next, ok := args[1].(int)
		if !ok {
			return
		}
		switch char.Index() {
		case prev:
			s.src++
		case next:
			if s.sparks > 0 {
				s.startLossTimer()
			}
		}
	}, "epochal-advent-4pc-swap-"+char.Base.Key.String())

	// Undying Radiance holds while there is a Starspark, on-field or off-field.
	m := make([]float64, attributes.EndStatType)
	char.AddAttackMod(character.AttackMod{
		Base: modifier.NewBase("epochal-advent-4pc", -1),
		Amount: func(atk *info.AttackEvent, _ info.Target) []float64 {
			if s.sparks == 0 {
				return nil
			}
			if atk.Info.Element != attributes.Cryo {
				return nil
			}
			// Stellar Swirl reaction DMG never reaches AttackMods (ApplyAttackMods skips
			// non-direct reaction tags); it is handled per contribution below.
			m[attributes.CR] = cr
			if atk.Info.AttackTag.IsStellarDirect() {
				m[attributes.CR] += stellarCR
			}
			return m
		},
	})
	// Each contribution carries the reaction's element: the first Stellar Swirl hit is Anemo and
	// only the Stellar Swirl Detonation is Cryo, so only detonation contributions get it.
	c.Events.Subscribe(event.OnSpecialReactionContrib, func(args ...any) {
		atk, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if atk.Info.ActorIndex != char.Index() {
			return
		}
		if s.sparks == 0 {
			return
		}
		if atk.Info.Element != attributes.Cryo {
			return
		}
		if !atk.Info.AttackTag.IsStellarReact() {
			return
		}
		atk.Snapshot.Stats[attributes.CR] += cr + stellarCR
	}, "epochal-advent-4pc-contrib-"+char.Base.Key.String())

	return s, nil
}

// gainSpark adds a Starspark. The loss timer starts when the first Starspark is gained on-field; a
// second Starspark does not restart it.
func (s *Set) gainSpark() {
	had := s.sparks
	s.sparks = min(s.sparks+1, maxSparks)
	if had == 0 && s.core.Player.Active() == s.char.Index() {
		s.startLossTimer()
	}
}

// startLossTimer removes 1 Starspark every 3s until none is left. It runs only on-field, as a
// timer on the wearer, so their hitlag extends it.
func (s *Set) startLossTimer() {
	s.src++
	src := s.src
	var tick func()
	tick = func() {
		if s.src != src || s.sparks == 0 {
			return
		}
		s.sparks--
		if s.sparks > 0 {
			s.char.QueueCharTask(tick, lossEvery)
		}
	}
	s.char.QueueCharTask(tick, lossEvery)
}
