package characters

import (
	"slices"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/traveler/anemo/aether"
	_ "github.com/genshinsim/gcsim/internal/characters/traveler/anemo/lumine"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// The first Gust Surge hit is at 96f for Aether and at 94f for Lumine (burstHitmarks), then there is
// one hit every 30f. The burst status is as long as the time until the last hit. The absorbed hits
// come with the Anemo hits.
func TestTravelerAnemoBurstHitmarks(t *testing.T) {
	for _, tc := range []struct {
		char  keys.Char
		first int
	}{
		{keys.AetherAnemo, 96},
		{keys.LumineAnemo, 94},
	} {
		t.Run(tc.char.String(), func(t *testing.T) {
			c, trg := makeCore(1)
			idx, err := c.AddChar(testhelper.DefaultProfile(tc.char, testhelper.TestWeaponKey))
			if err != nil {
				t.Fatalf("error adding char: %v", err)
			}
			c.Player.SetActive(idx)
			if err := c.Init(); err != nil {
				t.Fatalf("error initializing core: %v", err)
			}
			c.Combat.DefaultTarget = trg[0].Key()
			c.Player.ActiveChar().Energy = c.Player.ActiveChar().EnergyMax
			advanceCoreFrame(c)

			var hits, absorbed []int
			start := c.F
			c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
				ae, ok := args[1].(*info.AttackEvent)
				if !ok {
					return
				}
				switch ae.Info.Abil {
				case "Gust Surge":
					hits = append(hits, c.F-start)
				case "Gust Surge (Absorbed)":
					absorbed = append(absorbed, c.F-start)
				}
			}, "gust-surge-hits")

			// the burst absorbs Pyro from the enemy
			trg[0].AttachOrRefill(&info.AttackEvent{Info: info.AttackInfo{Element: attributes.Pyro, Durability: 50}})

			if err := c.Player.Exec(action.ActionBurst, tc.char, make(map[string]int)); err != nil {
				t.Fatalf("error using burst: %v", err)
			}
			duration := c.Status.Duration("amcburst")
			for range 500 {
				advanceCoreFrame(c)
			}

			want := make([]int, 9)
			for i := range want {
				want[i] = tc.first + 30*i
			}
			if !slices.Equal(hits, want) {
				t.Errorf("expected Gust Surge hits at %v, got %v", want, hits)
			}
			if !slices.Equal(absorbed, want) {
				t.Errorf("expected absorbed Gust Surge hits at %v, got %v", want, absorbed)
			}
			if last := want[len(want)-1]; duration != last {
				t.Errorf("expected a burst status duration of %v, got %v", last, duration)
			}
		})
	}
}
