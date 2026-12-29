package kachina

import (
	"math"

	"github.com/genshinsim/gcsim/pkg/core/construct"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// The independent Turbo Twirly is a Geo Construct; the ridden one is not. That
// it does not count toward the 3-construct limit is an assumption.

type twirlyConstruct struct {
	key int
	dir info.Point
	pos info.Point
}

func (t *twirlyConstruct) OnDestruct() {}
func (t *twirlyConstruct) Key() int    { return t.key }
func (t *twirlyConstruct) Type() construct.GeoConstructType {
	return construct.GeoConstructKachinaSkill
}
func (t *twirlyConstruct) Expiry() int           { return twirlyExpiry }
func (t *twirlyConstruct) IsLimited() bool       { return false }
func (t *twirlyConstruct) Count() int            { return 1 }
func (t *twirlyConstruct) Direction() info.Point { return t.dir }
func (t *twirlyConstruct) Pos() info.Point       { return t.pos }

// twirlyExpiry: never reached, so .construct.duration.kachina stays above 0
// until Turbo Twirly is destroyed by key.
const twirlyExpiry = math.MaxInt

// consKeyBase keeps these keys apart from other constructs' creation frames.
const consKeyBase = -1_000_000

func (c *char) addConstruct(src int, pos info.Point) {
	c.consKey = consKeyBase - c.Index() - 4*src // unique per party slot and Turbo Twirly
	c.Core.Constructs.NewNoLimitCons(&twirlyConstruct{
		key: c.consKey,
		dir: c.Core.Combat.Player().Direction(),
		pos: pos,
	}, false)
}

func (c *char) dropConstruct() {
	if c.consKey == 0 {
		return
	}
	c.Core.Constructs.Destroy(c.consKey)
	c.consKey = 0
}
