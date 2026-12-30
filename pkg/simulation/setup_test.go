package simulation

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

func newEventTestSim(t *testing.T, cfg *info.ActionList) *Simulation {
	t.Helper()
	c, err := core.New(core.Opt{Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	return &Simulation{cfg: cfg, C: c}
}

// start == end leaves one interval: the drop is due then, with no panic in rand.Intn(0).
func TestEnergyEveryFixedInterval(t *testing.T) {
	for _, end := range []int{300, 200} {
		cfg := &info.ActionList{}
		cfg.EnergySettings = info.EnergySettings{Active: true, Start: 300, End: end, Amount: 1}
		s := newEventTestSim(t, cfg)
		s.C.F = 300

		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("energy every interval=300,%v panicked: %v", end, r)
				}
			}()
			s.handleEnergy()
		}()

		if got := cfg.EnergySettings.LastEnergyDrop; got != 300 {
			t.Errorf("interval=300,%v: energy drop queued for frame %v, want 300", end, got)
		}
	}
}

// same as above for "hurt every interval=300,300"
func TestHurtEveryFixedInterval(t *testing.T) {
	for _, end := range []int{300, 200} {
		cfg := &info.ActionList{}
		cfg.HurtSettings = info.HurtSettings{
			Active:  true,
			Start:   300,
			End:     end,
			Min:     1,
			Max:     10,
			Element: attributes.Physical,
		}
		s := newEventTestSim(t, cfg)
		s.C.F = 300

		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("hurt every interval=300,%v panicked: %v", end, r)
				}
			}()
			s.handleHurt()
		}()

		if got := cfg.HurtSettings.LastHurt; got != 300 {
			t.Errorf("interval=300,%v: hurt queued for frame %v, want 300", end, got)
		}
	}
}
