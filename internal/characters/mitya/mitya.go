package mitya

import (
	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/reactable"
)

// Hit radii are estimates. The Normal Attack box and the plunges are Yae Miko's.
const (
	skillRadius  = 5.5 // tap and hold Skill
	coreRadius   = 5   // Core hit, Beacon Consumption and detonation
	burstRadius  = 6.5
	chargeRadius = 3 // plain Charged Attack (not Yae's moving box)
	gdRadius     = 5 // Gradient Detonation and its Beacon hits
	c4Radius     = 5
)

type coreState int

const (
	coreNone coreState = iota
	coreSteady
	coreOverloaded
)

type char struct {
	*tmpl.Character

	// Gradient Beacons: one count and one life timer shared by all Beacons
	beacons   int
	lifeUntil int // frame the Beacon timer ends
	lifeGen   int
	field     *reactable.PolestarField

	// Beacon creation timer, in steps of 0.1s
	progress int // never cleared when the window ends
	toCreate int // steps left in the current window
	chargeOn bool

	// Detection Core
	core        coreState
	coreGen     int
	coreExpiry  int
	tickGen     int
	switchUntil int // end of the 6s window in which the Core's state can be changed

	c4Consumed int // Beacons consumed towards the next C4 hit

	a4Stacks int
	a4Buff   []float64
}

func NewChar(s *core.Core, w *character.CharWrapper, _ info.CharacterProfile) error {
	c := char{}
	c.Character = tmpl.NewWithWrapper(s, w)

	c.EnergyMax = 60
	c.NormalHitNum = normalHitNum
	c.NormalCon = 5
	c.SkillCon = 3
	c.a4Buff = make([]float64, attributes.EndStatType)

	w.Character = &c
	return nil
}

func (c *char) Init() error {
	c.p3Init()
	c.a1Init()
	c.c1Init()
	c.c2Init()
	c.c6Init()
	return nil
}

func (c *char) Condition(fields []string) (any, error) {
	switch fields[0] {
	case "beacons":
		return c.beaconCount(), nil
	case "core":
		return int(c.coreNow()), nil
	default:
		return c.Character.Condition(fields)
	}
}
