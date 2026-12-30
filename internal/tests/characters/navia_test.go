package characters

import (
	"errors"
	"testing"
	"time"

	_ "github.com/genshinsim/gcsim/internal/characters/navia"
	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// An opponent between the Rosula Shardshots receives no attack.
func TestNaviaShardshotOnlyHitsOpponentsHit(t *testing.T) {
	c, _ := core.New(core.Opt{
		Seed:  time.Now().Unix(),
		Debug: true,
	})
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))

	// second enemy: inside the 4.07 x 11.55 area but outside all 5 Shardshots at 0 stacks
	var trgs []*enemy.Enemy
	for _, pos := range []info.Coord{{X: 0, Y: 1, R: 0.5}, {X: 1.6, Y: 3, R: 0.5}} {
		e := enemy.New(c, info.EnemyProfile{
			Level:  100,
			Resist: make(map[attributes.Element]float64),
			Pos:    pos,
		})
		trgs = append(trgs, e)
		c.Combat.AddEnemy(e)
	}

	prof := testhelper.DefaultProfile(keys.Navia, testhelper.TestWeaponKey)
	idx, err := c.AddChar(prof)
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trgs[0].Key()
	advanceCoreFrame(c)

	hits := make(map[info.TargetKey]int)
	dmg := make(map[info.TargetKey]float64)
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		e, ok := args[0].(*enemy.Enemy)
		if !ok {
			return
		}
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if ae.Info.Abil != "Rosula Shardshot" {
			return
		}
		hits[e.Key()]++
		dmg[e.Key()] += args[2].(float64)
	}, "navia-shardshot-count")

	p := make(map[string]int)
	for {
		err := c.Player.Exec(action.ActionSkill, keys.Navia, p)
		if err == nil {
			break
		}
		if errors.Is(err, player.ErrActionNotReady) || errors.Is(err, player.ErrPlayerNotReady) || errors.Is(err, player.ErrActionNoOp) {
			advanceCoreFrame(c)
			continue
		}
		t.Fatalf("encountered unexpected error: %v", err)
	}
	for range 120 {
		advanceCoreFrame(c)
	}

	if hits[trgs[0].Key()] != 1 || dmg[trgs[0].Key()] <= 0 {
		t.Fatalf("test setup: expected the enemy in front to take 1 Rosula Shardshot hit with damage, got %v hits for %v damage", hits[trgs[0].Key()], dmg[trgs[0].Key()])
	}
	if hits[trgs[1].Key()] != 0 {
		t.Errorf("expected no Rosula Shardshot attack on an enemy that no Shardshot hits, got %v (total damage %v)", hits[trgs[1].Key()], dmg[trgs[1].Key()])
	}
}
