package anastasya

import (
	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
)

// Every animation length is an estimate, counted or borrowed from the named character (see config.yml).

// blessing: she holds the Blessing of Love whenever she does not hold the Blessing of Honor.
type blessing int

const (
	blessLove blessing = iota
	blessHonor
)

type char struct {
	*tmpl.Character

	// Blessing of Honor: a timer The Evernight Yields to Dawn pauses
	honorActive bool
	honorRemain int // frames left when the timer last stopped or started
	honorFrom   int // frame the timer last started running
	honorSrc    int

	// Palestar Crown: a timer To the New World pauses
	crownActive bool
	crownRemain int
	crownFrom   int
	crownSrc    int

	// To the New World
	tnwUntil   int
	mercyUntil int // while F < mercyUntil, leaving the field Seals her; Triumph ends it

	// The Evernight Yields to Dawn
	evernightOn  bool
	evernightEnd int

	// Seals (seal.go)
	selfSealUntil int
	selfSealSrc   int
	selfGaugeAt   int // frame her Seal gauge is full
	sealWinStart  int // start of the current 2s window of gauge gains from hits
	sealWinHits   int
	othersGaugeAt int // frame the others' Seal gauge is full
	othersUntil   int
	othersSrc     int
	triumphUntil  int
	doomUntil     int
	doomStage     int
	doomPending   []bool // members whose first selection is still a Doom stage

	// A1: how long the Accolades of a Seal stay shared after it ends
	selfShareUntil   int
	othersShareUntil int
	accoladeUntil    int

	// C6
	c6HonorUntil int // Honor's effects (her Elevation, the pending Doom hit) run until this frame
	c6HonorArmed bool
	c6LoveUntil  int // Love's effects (the party's Elevation, the pending Triumph) run until this frame
	c6LoveArmed  bool
}

func NewChar(s *core.Core, w *character.CharWrapper, _ info.CharacterProfile) error {
	c := char{}
	c.Character = tmpl.NewWithWrapper(s, w)

	c.EnergyMax = 50
	c.NormalHitNum = normalHitNum
	c.BurstCon = 3
	c.SkillCon = 5

	w.Character = &c
	return nil
}

func (c *char) Init() error {
	c.sealInit()
	c.stellarInit()
	c.a1Init()
	c.a4Init()
	c.tnwInit()
	c.c2Init()
	c.c6Init()
	return nil
}

func (c *char) Condition(fields []string) (any, error) {
	switch fields[0] {
	case "blessing":
		return int(c.blessing()), nil
	case "crown":
		return c.crownLive(), nil
	case "sealed":
		return c.selfSealed(), nil
	case "others-sealed":
		return c.othersSealed(), nil
	case "doom":
		return c.doomReady(), nil
	case "doom-stage":
		return c.doomStage, nil
	case "triumph":
		return c.triumphReady(), nil
	case "new-world":
		return c.tnwLive(), nil
	case "evernight":
		return c.evernightOn, nil
	default:
		return c.Character.Condition(fields)
	}
}

// ActionReady: a pending Doom stage is used by the Skill, whatever its cooldown.
func (c *char) ActionReady(a action.Action, p map[string]int) (bool, action.Failure) {
	if a == action.ActionSkill && c.doomReady() {
		return true, action.NoFailure
	}
	return c.Character.ActionReady(a, p)
}

func (c *char) blessing() blessing {
	if c.honorLive() {
		return blessHonor
	}
	return blessLove
}
