package player

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/task"
)

type dewTest struct {
	f     int
	tasks *task.Handler
	h     *Handler
}

func newDewTest() *dewTest {
	d := &dewTest{}
	d.tasks = task.New(&d.f)
	d.h = New(Opt{
		F:      &d.f,
		Log:    glog.New(&d.f, 10),
		Events: event.New(),
		Tasks:  d.tasks,
	})
	return d
}

// framesToDew runs frames until a dew is gained and returns how many it took.
func (d *dewTest) framesToDew() int {
	start := d.f
	prev := d.h.Dew()
	for d.f-start < 400 {
		d.f++
		d.h.verdantDewTick()
		d.tasks.Run()
		if d.h.Dew() > prev {
			return d.f - start
		}
	}
	return -1
}

func TestVerdantDewClock(t *testing.T) {
	// a Lunar-Bloom opens a 149 frame window (from the next frame); 146
	// frames in it make a dew
	d := newDewTest()
	d.h.OnLunarBloom()
	if got := d.framesToDew(); got != 1+maxPartialDew {
		t.Errorf("dew after %v frames, want %v", got, 1+maxPartialDew)
	}
	// nothing outside the window
	d.h.SetVerdantDew(0)
	if got := d.framesToDew(); got != -1 {
		t.Errorf("dew gained %v frames after the window closed", got)
	}
}

func TestVerdantDewRateMod(t *testing.T) {
	d := newDewTest()
	on := true
	d.h.AddVerdantDewRateMod("test", func() float64 {
		if on {
			return 0.25
		}
		return 0
	})
	d.h.OnLunarBloom()
	// 146 / 1.25 = 116.8 -> 117 frames
	if got := d.framesToDew(); got != 1+117 {
		t.Errorf("dew after %v frames with +25%%, want %v", got, 1+117)
	}
	// a mod does nothing without a source
	d.h.SetVerdantDew(0)
	if got := d.framesToDew(); got != -1 {
		t.Errorf("rate mod alone gave dew after %v frames", got)
	}
	// adding the same key replaces it
	on = false
	d.h.AddVerdantDewRateMod("test", func() float64 { return 1 })
	if len(d.h.verdantDewRateMods) != 1 {
		t.Errorf("%v rate mods after re-adding a key, want 1", len(d.h.verdantDewRateMods))
	}
}

func TestVerdantDewSource(t *testing.T) {
	d := newDewTest()
	on := true
	d.h.AddVerdantDewSource("test", func() float64 {
		if on {
			return 0.5
		}
		return 0
	})
	// works with no Lunar-Bloom: 146 / 0.5 = 292 frames
	if got := d.framesToDew(); got != 292 {
		t.Errorf("dew after %v frames from a 0.5 source, want 292", got)
	}
	// adds to the base window, and rate mods apply to it
	d.h.AddVerdantDewRateMod("test", func() float64 { return 0.25 })
	d.h.OnLunarBloom()
	// (1 + 0.5) x 1.25 = 1.875 per frame: 78 frames; the window opens a
	// frame late, so the first frame gains 0.625
	if got := d.framesToDew(); got != 79 {
		t.Errorf("dew after %v frames, want 79", got)
	}
	on = false
	d.h.SetVerdantDew(0)
	d.h.partialDew = 0
	d.f += 200
	if got := d.framesToDew(); got != -1 {
		t.Errorf("switched-off source gave dew after %v frames", got)
	}
}

func TestVerdantDewOverflowCarries(t *testing.T) {
	// 1.75 per frame: the carried partial makes two dews take ceil(2 x 146 / 1.75) = 167 frames
	d := newDewTest()
	d.h.AddVerdantDewSource("test", func() float64 { return 1.75 })
	if got := d.framesToDew(); got != 84 {
		t.Errorf("first dew after %v frames, want 84", got)
	}
	if got := d.h.PartialVerdantDew(); got != 1 {
		t.Errorf("%v partial dew carried, want 1", got)
	}
	if got := d.framesToDew(); got != 83 {
		t.Errorf("second dew after %v frames, want 83", got)
	}

	// the base clock alone leaves nothing over
	d = newDewTest()
	d.h.OnLunarBloom()
	d.framesToDew()
	if got := d.h.PartialVerdantDew(); got != 0 {
		t.Errorf("%v partial dew left by the base clock, want 0", got)
	}
}
