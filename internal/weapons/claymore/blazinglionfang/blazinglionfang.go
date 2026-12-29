package blazinglionfang

import (
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	atkKey = "blazing-lionfang-atk"
	icdKey = "blazing-lionfang-icd"
	icdDur = 14 * 60
	// off-field time needed to gain Revitalizing Spark, in one stay
	gainAfter = 5 * 60
	// on-field time after which Revitalizing Spark is removed, in one stay
	loseAfter = 10 * 60
)

type Weapon struct {
	Index int
	core  *core.Core
	char  *character.CharWrapper
	mult  float64

	spark bool
	// src is bumped on every swap in or out of the wielder so that the pending gain or loss
	// of the previous stay is ignored
	src int
}

func (w *Weapon) SetIndex(idx int) { w.Index = idx }

// Init starts the off-field timer of a wielder who starts off-field.
func (w *Weapon) Init() error {
	w.startTimer()
	return nil
}

func NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	r := float64(p.Refine)
	w := &Weapon{
		core: c,
		char: char,
		mult: 2.1 + 0.7*r,
	}

	m := make([]float64, attributes.EndStatType)
	m[attributes.ATKP] = 0.15 + 0.05*r
	char.AddStatMod(character.StatMod{
		Base:         modifier.NewBase(atkKey, -1),
		AffectedStat: attributes.ATKP,
		Amount: func() []float64 {
			if !w.spark {
				return nil
			}
			return m
		},
	})

	c.Events.Subscribe(event.OnCharacterSwap, func(args ...any) {
		prev, ok := args[0].(int)
		if !ok {
			return
		}
		next, ok := args[1].(int)
		if !ok {
			return
		}
		if prev != char.Index() && next != char.Index() {
			return
		}
		w.startTimer()
		if next != char.Index() {
			return
		}
		// the DMG is part of the Revitalizing Spark effect: switching in without it deals
		// nothing. A sim is always in combat.
		if !w.spark {
			return
		}
		if char.StatusIsActive(icdKey) {
			return
		}
		char.AddStatus(icdKey, icdDur, false)
		w.attack()
	}, "blazing-lionfang-"+char.Base.Key.String())

	return w, nil
}

// startTimer starts the timer of the place the wielder is in now: off-field without the Spark it
// gains it after 5s; on-field with the Spark it loses it after 10s.
func (w *Weapon) startTimer() {
	w.src++
	src := w.src
	onField := w.core.Player.Active() == w.char.Index()

	var delay int
	switch {
	case !w.spark && !onField:
		delay = gainAfter
	case w.spark && onField:
		delay = loseAfter
	default:
		return
	}

	f := func() {
		if w.src != src {
			return
		}
		w.spark = !w.spark
		w.startTimer()
	}
	// the on-field timer is extended by the wielder's hitlag; off-field there is none
	if onField {
		w.char.QueueCharTask(f, delay)
		return
	}
	w.core.Tasks.Add(f, delay)
}

func (w *Weapon) attack() {
	ai := info.AttackInfo{
		ActorIndex: w.char.Index(),
		Abil:       "Song of Our Covenant",
		AttackTag:  attacks.AttackTagWeaponSkill,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Physical,
		Durability: 100,
		Mult:       w.mult,
	}
	w.core.QueueAttack(ai, combat.NewCircleHitOnTarget(w.core.Combat.Player(), nil, 3), 1, 1)
}
