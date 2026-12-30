package danica

import (
	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
)

// Frames are rough counts with few samples, hitlag removed; borrowed values and estimates are
// marked.

// Names used in the code:
//   - excitement = Will to Cleanse; the shield = Royal Aegis
//   - entry E2 = Will to Protect; on-field E2 = Will to Purge
//   - formGuardian = Maid: Royal Guard; formCombat = Maid: Cleaner

// Entering one form locks out the other until the Anchor ends, except for C2's held attack.
type form int

const (
	formNone form = iota
	formGuardian
	formCombat
)

const (
	excitementCap = 100.0

	skillParticleICDKey = "danica-particle-icd"
	entryCDKey          = "danica-entry-cd"
)

type char struct {
	*tmpl.Character

	anchorSrc    int // frame of the summon or refresh; -1 = no Anchor
	anchorExpiry int

	excitement float64

	form       form
	formSrc    int
	combatUses int
	skipLevel  int
	a4Stacks   int

	windowUntil int
	burstSrc    int  // -1 before the first Burst
	restored    bool // Will to Cleanse was refilled for this Burst

	guardOn  bool
	guardATK float64

	curShield *shield.Tmpl
	c4Aegis   bool // curShield is C4's Cleaner form Aegis, which ends when she leaves the field

	chorus      []int // Raise a Chorus stacks per party index
	c2EntryUsed bool
	edictUntil  int
}

func NewChar(s *core.Core, w *character.CharWrapper, _ info.CharacterProfile) error {
	c := char{anchorSrc: -1, burstSrc: -1}
	c.Character = tmpl.NewWithWrapper(s, w)

	c.EnergyMax = burstEnergy
	c.NormalHitNum = normalHitNum
	c.BurstCon = 3
	c.SkillCon = 5

	w.Character = &c
	return nil
}

func (c *char) Init() error {
	c.chorus = make([]int, len(c.Core.Player.Chars()))
	c.stellarInit()
	c.activeHitsInit()
	c.swapInit()
	c.a1Init()
	c.a4Init()
	c.enhancementInit()
	c.c2Init()
	c.c4Init()
	c.c6Init()
	return nil
}

func (c *char) Condition(fields []string) (any, error) {
	switch fields[0] {
	case "will-to-cleanse":
		return c.excitement, nil
	case "form":
		return int(c.form), nil
	case "anchor":
		return c.anchorLive(), nil
	case "uses":
		return c.combatUses, nil
	case "a4":
		return c.a4Stacks, nil
	case "edict":
		return c.edictLive(), nil
	default:
		return c.Character.Condition(fields)
	}
}

func (c *char) ActionReady(a action.Action, p map[string]int) (bool, action.Failure) {
	// Will to Purge replaces the Skill and has no cooldown of its own
	if a == action.ActionSkill && c.onFieldE2Ready() {
		return true, action.NoFailure
	}
	return c.Character.ActionReady(a, p)
}

func (c *char) addExcitement(v float64, src string) {
	if !c.anchorLive() || v <= 0 {
		return
	}
	c.excitement = min(c.excitement+v, excitementCap)
	c.Core.Log.NewEvent("danica gains will to cleanse", glog.LogCharacterEvent, c.Index()).
		Write("src", src).
		Write("gain", v).
		Write("excitement", c.excitement)
}
