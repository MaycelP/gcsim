package characters

import (
	"testing"
	"time"

	_ "github.com/genshinsim/gcsim/internal/characters/durin"
	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// Radiant Wingslash is a Charged Attack hit.
func TestDurinChargedAttackIsNotANormalAttack(t *testing.T) {
	c, _ := core.New(core.Opt{
		Seed:  time.Now().Unix(),
		Debug: true,
	})
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
	trg := enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 0, Y: 0, R: 1},
	})
	c.Combat.AddEnemy(trg)

	idx, err := c.AddChar(testhelper.DefaultProfile(keys.Durin, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg.Key()
	advanceCoreFrame(c)

	var tags []attacks.AttackTag
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae := args[1].(*info.AttackEvent)
		tags = append(tags, ae.Info.AttackTag)
	}, "test-durin-ca-tag")

	p := make(map[string]int)
	if err := c.Player.Exec(action.ActionCharge, keys.Durin, p); err != nil {
		t.Fatalf("error executing charge: %v", err)
	}
	for range 60 {
		advanceCoreFrame(c)
	}

	if len(tags) != 1 {
		t.Fatalf("expected the Charged Attack to hit 1 time, got %v", len(tags))
	}
	if tags[0] != attacks.AttackTagExtra {
		t.Errorf("expected the Charged Attack hit to have the charged attack tag (%v), got %v", attacks.AttackTagExtra, tags[0])
	}
}
