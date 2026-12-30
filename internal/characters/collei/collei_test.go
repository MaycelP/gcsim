package collei

import (
	"testing"
	"time"

	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func init() {
	testhelper.RegisterTestWeapon()
}

func advance(c *core.Core, frames int) {
	for range frames {
		c.F++
		c.Tick()
	}
}

// A4: the 3s cap is per Trump-Card Kitty, so a later burst can be extended again.
func TestA4ExtensionCapIsPerBurst(t *testing.T) {
	c, _ := core.New(core.Opt{
		Seed:  time.Now().Unix(),
		Debug: true,
	})
	c.Combat.SetPlayer(avatar.New(c, info.Point{X: 0, Y: 0}, 1))
	e := enemy.New(c, info.EnemyProfile{
		Level:  100,
		Resist: make(map[attributes.Element]float64),
		Pos:    info.Coord{X: 0, Y: 0, R: 1},
	})
	c.Combat.AddEnemy(e)
	idx, err := c.AddChar(testhelper.DefaultProfile(keys.Collei, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = e.Key()
	collei := c.Player.ByIndex(idx).Character.(*char)

	bloom := func() {
		ae := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: idx}}
		c.Events.Emit(event.OnBloom, e, ae)
	}

	for burst := 1; burst <= 2; burst++ {
		if _, err := collei.Burst(nil); err != nil {
			t.Fatalf("burst %v: %v", burst, err)
		}
		advance(c, explosionHitmark+5)
		if !collei.StatusIsActive(burstKey) {
			t.Fatalf("burst %v: zone not active", burst)
		}
		for ext := 1; ext <= 4; ext++ {
			before := collei.StatusExpiry(burstKey)
			bloom()
			got := collei.StatusExpiry(burstKey) - before
			want := 60
			if ext > 3 {
				want = 0
			}
			if got != want {
				t.Errorf("burst %v, reaction %v: expected zone extended by %v frames, got %v", burst, ext, want, got)
			}
		}
		// let the zone, its extensions and the burst cooldown run out
		advance(c, 900)
		if collei.StatusIsActive(burstKey) {
			t.Fatalf("burst %v: zone still active", burst)
		}
	}
}
