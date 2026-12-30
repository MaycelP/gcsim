package kinich

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/gcs/validation"
)

// The skill reads the C6 bounce travel time from the param "c6_travel", so
// that is the key the param validation has to accept.
func TestKinichC6TravelParam(t *testing.T) {
	const c6Travel = 10

	err := validation.ValidateCharParamKeys(keys.Kinich, action.ActionSkill, []string{"c6_travel"})
	if err != nil {
		t.Errorf("the param the skill reads is rejected: %v", err)
	}

	// the accepted param must move the C6 bounce
	c, k := makeKinichWithCons(t, 6)
	cannonF, bounceF := -1, -1
	c.Events.Subscribe(event.OnApplyAttack, func(args ...any) {
		ae, ok := args[0].(*info.AttackEvent)
		if !ok {
			return
		}
		switch ae.Info.Abil {
		case "Scalespiker Cannon":
			cannonF = c.F
		case c6Abil:
			bounceF = c.F
		}
	}, "kinich-c6-travel-test")
	e := enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 0, Y: 2, R: 1},
	})
	c.Combat.AddEnemy(e)
	c.Combat.DefaultTarget = e.Key()

	k.nightsoulState.EnterBlessing(k.nightsoulState.MaxPoints)
	if _, err := k.ScalespikerCannon(map[string]int{"c6_travel": c6Travel}); err != nil {
		t.Fatalf("error firing the cannon: %v", err)
	}
	advanceFrames(c, 300)
	if cannonF == -1 || bounceF == -1 {
		t.Fatalf("expected a cannon hit and a C6 bounce, got frames %v and %v", cannonF, bounceF)
	}
	if got := bounceF - cannonF; got != c6Travel {
		t.Errorf("expected the C6 bounce %v frames after the cannon, got %v", c6Travel, got)
	}
}
