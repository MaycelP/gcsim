package vesna

import (
	"errors"
	"fmt"
	"math"

	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/core/stacks"
)

// Frame sources. "counted" values are from gameplay in real time; realToChar
// removes Vesna's own hitlag where an interval includes it. "data" is a
// normalized game data point applied to a counted state length. "estimate" is
// borrowed or judged.

// Sword Essence (no talent row).
const (
	essenceMax      = 90.0
	essencePerStack = 30.0
	essenceSkill    = 60.0 // tap E
	essenceBurst    = 30.0 // burst, in or out of Armed for Action
	essencePinion   = 5.0  // per Wind Pinion summoned
	essenceCost     = 30.0 // per Windborne Sword; also the minimum to use one
)

const (
	modeKey       = "vesna-armed-for-action"
	modeDuration  = skillModeDuration * 60
	skillCDFrames = skillCD * 60

	// Lv. 3 Windborne Sword uses before Armed for Action ends.
	lv3MaxC0 = 3
	lv3MaxC1 = 4
	// The Lv. 3 use-count checker lasts 1.5 s at most; its removal ends the
	// mode at the use cap.
	lv3ExitCap = 90
	// lv3CheckerKey is active while the last Lv. 3's checker is live.
	lv3CheckerKey = "vesna-lv3-checker"

	particleICDKey = "vesna-particle-icd"
	particleCount  = 1
	particleICD    = 150

	// estimate: Odette's.
	xingqiuN0StartDelay = 12

	// A Normal or Charged Attack's element is decided at normalized 0.04 of its
	// state; with the first hit's normalized point this gives the frame.
	attackModeSwitchNorm = 0.04
)

type char struct {
	*tmpl.Character

	// Armed for Action
	essence float64
	modeSrc int // frame the current mode started, -1 outside the mode
	wsLevel int // level of the next Windborne Sword (1-3)
	lv3Uses int
	lv3Max  int
	c1Free  bool

	// C6: the last Normal Attack press was Windborne Sword: Transpose
	transposed bool

	a1 *stacks.MultipleRefreshNoRemove
}

// errChargeAfterTranspose explains a charge right after Transpose, which leaves
// the Normal Attack combo at 0.
var errChargeAfterTranspose = errors.New("vesna: charge must follow a Normal Attack, but at C6 the attack after a Lv. 3 Windborne Sword is Windborne Sword: Transpose; use attack again before charge")

func (c *char) NextQueueItemIsValid(k keys.Char, a action.Action, p map[string]int) error {
	if a == action.ActionCharge && c.transposed && c.NormalCounter == 0 &&
		c.Core.Player.LastAction.Type == action.ActionAttack {
		return errChargeAfterTranspose
	}
	return c.Character.NextQueueItemIsValid(k, a, p)
}

func NewChar(s *core.Core, w *character.CharWrapper, _ info.CharacterProfile) error {
	c := char{}
	c.Character = tmpl.NewWithWrapper(s, w)

	c.EnergyMax = 60
	c.NormalHitNum = normalHitNum
	c.SkillCon = 3
	c.BurstCon = 5

	c.modeSrc = -1
	c.wsLevel = 1
	c.lv3Max = lv3MaxC0
	c.a1 = stacks.NewMultipleRefreshNoRemove(a1MaxStacks, c.QueueCharTask, &s.F)

	w.Character = &c
	return nil
}

func (c *char) Init() error {
	c.stellarInit()
	c.a4Init()
	c.c1Init()
	c.c2Init()
	c.c6Init()
	c.onExitField()
	return nil
}

func (c *char) AnimationStartDelay(k info.AnimationDelayKey) int {
	if k == info.AnimationXingqiuN0StartDelay {
		return xingqiuN0StartDelay
	}
	return c.Character.AnimationStartDelay(k)
}

func (c *char) inMode() bool {
	return c.StatusIsActive(modeKey)
}

// windborneReady: under the Lv. 3 use cap, and either 30 Sword Essence or the
// C1 free first Lv. 3.
func (c *char) windborneReady() bool {
	if c.lv3Uses >= c.lv3Max {
		return false
	}
	return c.essence >= essenceCost || (c.wsLevel == 3 && c.c1Free)
}

// ActionReady: in Armed for Action, skill is gated by Sword Essence and the
// Lv. 3 cap instead of a cooldown.
func (c *char) ActionReady(a action.Action, p map[string]int) (bool, action.Failure) {
	if a == action.ActionSkill {
		if c.transposeReady() {
			return true, action.NoFailure
		}
		if c.inMode() {
			if c.windborneReady() {
				return true, action.NoFailure
			}
			return false, action.SkillCD
		}
	}
	return c.Character.ActionReady(a, p)
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (c *char) Condition(fields []string) (any, error) {
	switch fields[0] {
	case "mode":
		return boolToInt(c.inMode()), nil
	case "essence":
		return c.essence, nil
	case "essence-stacks":
		return int(c.essence / essencePerStack), nil
	case "ws-level":
		if !c.inMode() {
			return 0, nil
		}
		return c.wsLevel, nil
	case "lv3-uses":
		if !c.inMode() {
			return 0, nil
		}
		return c.lv3Uses, nil
	case "lv3-left":
		if !c.inMode() {
			return 0, nil
		}
		return max(c.lv3Max-c.lv3Uses, 0), nil
	case "a1-stacks":
		return c.a1.Count(), nil
	case "c1-free":
		return boolToInt(c.inMode() && c.c1Free), nil
	case "transpose":
		return boolToInt(c.transposeReady()), nil
	default:
		return c.Character.Condition(fields)
	}
}

func (c *char) addEssence(src string, v float64) {
	pre := c.essence
	c.essence = min(c.essence+v, essenceMax)
	c.Core.Log.NewEvent(fmt.Sprintf("+%.0f sword essence", v), glog.LogEnergyEvent, c.Index()).
		Write("pre", pre).
		Write("post", c.essence).
		Write("source", src)
}

func (c *char) spendEssence(src string, v float64) {
	pre := c.essence
	c.essence = max(c.essence-v, 0)
	c.Core.Log.NewEvent(fmt.Sprintf("-%.0f sword essence", v), glog.LogEnergyEvent, c.Index()).
		Write("pre", pre).
		Write("post", c.essence).
		Write("source", src)
}

// exitMode ends Armed for Action if src is still the live mode, and clears
// Sword Essence.
func (c *char) exitMode(src int, reason string) {
	if c.modeSrc < 0 || src != c.modeSrc {
		return
	}
	c.modeSrc = -1
	c.DeleteStatus(modeKey)
	c.DeleteStatus(lv3CheckerKey)
	c.c1Free = false
	c.essence = 0
	c.Core.Log.NewEvent("vesna exits armed for action", glog.LogCharacterEvent, c.Index()).
		Write("reason", reason).
		Write("lv3_uses", c.lv3Uses)
}

// Leaving the field ends Armed for Action and clears all A1 stacks. Essence
// gained outside the mode is kept.
func (c *char) onExitField() {
	c.Core.Events.Subscribe(event.OnCharacterSwap, func(args ...any) {
		prev := args[0].(int)
		if prev != c.Index() {
			return
		}
		c.exitMode(c.modeSrc, "swap")
		c.a1Clear("swap")
		// estimate: the C6 Transpose window also ends (cons.go)
		c.DeleteStatus(c6WindowKey)
	}, "vesna-exit-field")
}

func modeCheckFrame(hitmark int, norm float64) int {
	return int(math.Round(float64(hitmark) * attackModeSwitchNorm / norm))
}

// hitlagFrames is Vesna's freeze for one of her own hits, default options.
func hitlagFrames(haltSec, factor float64, defHalt bool) int {
	dur := haltSec * 60
	if defHalt {
		dur += 3.6
	}
	return int(math.Ceil(dur * (1 - factor)))
}

// realToChar removes Vesna's own hitlag from a counted real-time interval.
func realToChar(realFrames int, frozen ...int) int {
	for _, f := range frozen {
		realFrames -= f
	}
	return realFrames
}

// earliestCancel returns the smallest entry of a frames slice.
func earliestCancel(f []int) int {
	m := f[0]
	for _, v := range f[1:] {
		m = min(m, v)
	}
	return m
}
