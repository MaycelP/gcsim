package daybreakchronicles

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	naICDKey    = "daybreak-chronicles-normal-icd"
	skillICDKey = "daybreak-chronicles-skill-icd"
	burstICDKey = "daybreak-chronicles-burst-icd"
)

type Weapon struct {
	Index       int
	naStacks    int
	naSrc       int
	skillStacks int
	skillSrc    int
	burstStacks int
	burstSrc    int
	// unique timer sources, so same-frame hits do not stack timers
	lastSrc int
}

func (w *Weapon) SetIndex(idx int) { w.Index = idx }
func (w *Weapon) Init() error      { return nil }

func NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	w := &Weapon{}
	r := p.Refine
	w.naStacks = 6
	w.skillStacks = 6
	w.burstStacks = 6

	m := make([]float64, attributes.EndStatType)
	char.AddAttackMod(character.AttackMod{
		Base: modifier.NewBase("stirring-dawn-breeze", -1),
		Amount: func(atk *info.AttackEvent, t info.Target) []float64 {
			dmgPerStack := 0.075 + float64(r)*0.025
			switch atk.Info.AttackTag {
			case attacks.AttackTagNormal:
				m[attributes.DmgP] = dmgPerStack * float64(w.naStacks)
			case attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold:
				m[attributes.DmgP] = dmgPerStack * float64(w.skillStacks)
			case attacks.AttackTagElementalBurst:
				m[attributes.DmgP] = dmgPerStack * float64(w.burstStacks)
			default:
				return nil
			}

			return m
		},
	})

	c.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		atk, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if atk.Info.ActorIndex != char.Index() {
			return
		}
		var stacks, stacksSrc *int
		var name, icdKey string
		switch atk.Info.AttackTag {
		case attacks.AttackTagNormal:
			stacks, stacksSrc, name, icdKey = &w.naStacks, &w.naSrc, "normal", naICDKey
		case attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold:
			stacks, stacksSrc, name, icdKey = &w.skillStacks, &w.skillSrc, "skill", skillICDKey
		case attacks.AttackTagElementalBurst:
			stacks, stacksSrc, name, icdKey = &w.burstStacks, &w.burstSrc, "burst", burstICDKey
		default:
			return
		}
		// can be triggered once every 0.1s for each attack type
		if char.StatusIsActive(icdKey) {
			return
		}
		char.AddStatus(icdKey, 6, true)

		if c.Player.GetHexereiCount() >= 2 {
			// Hexerei: Secret Rite: the bonus for all these DMG types is increased instead
			w.daybreakAddBuff(c, char, &w.naStacks, &w.naSrc, 2)
			w.daybreakAddBuff(c, char, &w.skillStacks, &w.skillSrc, 2)
			w.daybreakAddBuff(c, char, &w.burstStacks, &w.burstSrc, 2)
		} else {
			w.daybreakAddBuff(c, char, stacks, stacksSrc, 1)
		}
		c.Log.NewEvent("daybreak-chronicles-"+name, glog.LogWeaponEvent, char.Index()).
			Write("stacks", *stacks).
			Write("normal_stacks", w.naStacks).
			Write("skill_stacks", w.skillStacks).
			Write("burst_stacks", w.burstStacks)
	}, fmt.Sprintf("daybreak-chronicles-buff-refresh-%v", char.Base.Key.String()))

	char.QueueCharTask(w.decreaseStacks(c, char, c.F, &w.naStacks, &w.naSrc), 60)
	char.QueueCharTask(w.decreaseStacks(c, char, c.F, &w.skillStacks, &w.skillSrc), 60)
	char.QueueCharTask(w.decreaseStacks(c, char, c.F, &w.burstStacks, &w.burstSrc), 60)

	return w, nil
}

func (w *Weapon) decreaseStacks(c *core.Core, char *character.CharWrapper, src int, stacks, stacksSrc *int) func() {
	return func() {
		if *stacks == 0 {
			return
		}

		if src != *stacksSrc {
			return
		}

		*stacks--

		if *stacks != 0 {
			char.QueueCharTask(w.decreaseStacks(c, char, src, stacks, stacksSrc), 60)
		}
	}
}

func (w *Weapon) daybreakAddBuff(c *core.Core, char *character.CharWrapper, stacks, stacksSrc *int, addStacks int) {
	w.lastSrc++
	*stacksSrc = w.lastSrc
	char.QueueCharTask(w.decreaseStacks(c, char, w.lastSrc, stacks, stacksSrc), 60)

	*stacks = min(*stacks+addStacks, 6)
}
