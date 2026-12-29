package nefer

import (
	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/core/stacks"
	"github.com/genshinsim/gcsim/pkg/reactable"
)

// Frames are from the count credited in config.yml; other values are marked where they are set.

const (
	danceKey       = "nefer-shadow-dance"
	skillLockKey   = "nefer-skill-lock"
	particleICDKey = "nefer-particle-icd"
	veilEMKey      = "nefer-veil-em"
	a4WindowKey    = "nefer-a4-window"
	burstVeilKey   = "nefer-burst-veil"
	lunarbloomKey  = "nefer-lunarbloom-bonus"
	a4Key          = "nefer-a4"
	c4Key          = "nefer-c4"
	c4ShredKey     = "nefer-c4-shred"

	// Moonsign Benediction: Lunar-Bloom Base DMG +0.0175% per EM, max 14%
	benedictionPerEM = 0.000175
	benedictionMax   = 0.14

	skillCD         = 9 * 60
	skillCharges    = 2
	phantasmCharges = 3
	danceDur        = 9 * 60
	burstCD         = 15 * 60

	// longest Slither after the charge completion
	maxHold = 150
)

type char struct {
	*tmpl.Character
	ascendantGleam bool

	// Shadow Dance and Phantasm Performance
	phantasmLeft int
	slithering   bool // in the Slither state of a held Charged Attack
	chargeSrc    int

	// A1
	veil          *stacks.MultipleRefreshNoRemove
	veilCap       int
	veilDur       int
	veilEMBuff    []float64
	seedWindowEnd int
	seeds         []*seed

	// A4
	speedUp  float64
	a4Start  int
	a4Sample int

	// burst
	burstSrc  int
	burstVeil int

	c4Src int
}

func NewChar(s *core.Core, w *character.CharWrapper, _ info.CharacterProfile) error {
	c := char{}
	c.Character = tmpl.NewWithWrapper(s, w)

	c.EnergyMax = 60
	c.NormalHitNum = normalHitNum
	c.SkillCon = 3
	c.BurstCon = 5
	c.SetNumCharges(action.ActionSkill, skillCharges)

	c.chargeSrc = -1
	c.burstSrc = -1
	c.c4Src = -1
	c.a4Sample = -1

	w.Character = &c
	w.Moonsign = 1

	return nil
}

func (c *char) Init() error {
	c.ascendantGleam = c.Core.Player.GetMoonsignLevel() >= 2

	c.lunarbloomInit()
	c.veilInit()
	if err := c.a1Init(); err != nil {
		return err
	}
	c.a4Init()
	c.c4Init()
	c.c6Init()
	c.onSwap()

	return nil
}

// Moonsign Benediction: party Blooms become Lunar-Blooms, and Lunar-Bloom Base
// DMG is increased by her EM. With Lauma in the party both bonuses are added.
func (c *char) lunarbloomInit() {
	c.Core.Flags.Custom[reactable.LunarBloomEnableKey] = 1

	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.AttackTag != attacks.AttackTagDirectLunarBloom {
			return
		}

		bonus := min(c.Stat(attributes.EM)*benedictionPerEM, benedictionMax)
		if c.Core.Flags.LogDebug {
			c.Core.Log.NewEvent("nefer adding lunarbloom base damage", glog.LogCharacterEvent, c.Index()).Write("bonus", bonus)
		}
		atk.Info.BaseDmgBonus += bonus
	}, lunarbloomKey)
}

func (c *char) Condition(fields []string) (any, error) {
	switch fields[0] {
	case "veil":
		return c.veilCount(), nil
	case "phantasm":
		if !c.inDance() {
			return 0, nil
		}
		return c.phantasmLeft, nil
	case "dance":
		if !c.inDance() {
			return 0, nil
		}
		return c.StatusDuration(danceKey), nil
	case "seeds":
		return c.liveSeeds(), nil
	default:
		return c.Character.Condition(fields)
	}
}

// ActionReady: a second Skill cannot be used within 1.15 s of the first, even
// with a charge left.
func (c *char) ActionReady(a action.Action, p map[string]int) (bool, action.Failure) {
	if a == action.ActionSkill && c.StatusIsActive(skillLockKey) {
		return false, action.SkillCD
	}
	return c.Character.ActionReady(a, p)
}

// ActionStam: the cost of the route the press expects; settleStam corrects it later.
func (c *char) ActionStam(a action.Action, p map[string]int) float64 {
	if a == action.ActionCharge {
		if c.phantasmReady() {
			return 0
		}
		return c.normalChargeStam()
	}
	return c.Character.ActionStam(a, p)
}

func (c *char) normalChargeStam() float64 {
	if c.inDance() {
		return 25
	}
	return 50
}

func (c *char) inDance() bool {
	return c.StatusIsActive(danceKey) && c.phantasmLeft > 0
}

func (c *char) phantasmReady() bool {
	return c.inDance() && c.Core.Player.Dew() >= 1
}

func (c *char) endDance(reason string) {
	if !c.StatusIsActive(danceKey) && c.phantasmLeft == 0 {
		return
	}
	c.DeleteStatus(danceKey)
	c.phantasmLeft = 0
	c.Core.Log.NewEvent("nefer shadow dance ended", glog.LogCharacterEvent, c.Index()).Write("reason", reason)
}

// Shadow Dance ends when she leaves the field (exact frame not confirmed in game).
func (c *char) onSwap() {
	c.Core.Events.Subscribe(event.OnCharacterSwap, func(args ...any) {
		prev := args[0].(int)
		if prev != c.Index() {
			return
		}
		c.endDance("swap")
	}, "nefer-swap")
}
