package reactable_test

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/reactable"
)

func polestarFields(c *core.Core) []*reactable.PolestarField {
	var r []*reactable.PolestarField
	for _, g := range c.Combat.Gadgets() {
		if p, ok := g.(*reactable.PolestarField); ok {
			r = append(r, p)
		}
	}
	return r
}

func polestarRadius(t *testing.T, p *reactable.PolestarField) float64 {
	t.Helper()
	circle, ok := p.FieldArea().Shape.(*info.Circle)
	if !ok {
		t.Fatalf("field area is %T, want a circle", p.FieldArea().Shape)
	}
	return circle.Radius()
}

func triggerStellarConduct(t *testing.T, flags ...string) (*core.Core, int) {
	t.Helper()
	c, _ := makeCore(1)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Flags.Custom[reactable.StellarConductEnableKey] = 1
	for _, f := range flags {
		c.Flags.Custom[f] = 1
	}
	count := 0
	c.Events.Subscribe(event.OnStellarConduct, func(args ...any) {
		count++
	}, "test-stellar-conduct")

	for _, ele := range []attributes.Element{attributes.Cryo, attributes.Electro} {
		c.QueueAttackEvent(&info.AttackEvent{
			Info: info.AttackInfo{
				Element:    ele,
				Durability: 25,
			},
			Pattern: combat.NewCircleHitOnTarget(info.Point{}, nil, 100),
		}, 0)
		advanceCoreFrame(c)
	}
	return c, count
}

func TestStellarConductCreatesStarlightPrism(t *testing.T) {
	c, count := triggerStellarConduct(t)
	if count != 1 {
		t.Fatalf("expected 1 stellar-conduct, got %v", count)
	}
	fields := polestarFields(c)
	if len(fields) != 1 {
		t.Fatalf("expected 1 polestar field, got %v", len(fields))
	}
	if r := polestarRadius(t, fields[0]); r != 15 {
		t.Errorf("expected radius 15, got %v", r)
	}
}

func TestNoStarlightPrism(t *testing.T) {
	c, count := triggerStellarConduct(t, reactable.NoStarlightPrismKey)
	if count != 1 {
		t.Fatalf("expected 1 stellar-conduct, got %v", count)
	}
	if n := len(polestarFields(c)); n != 0 {
		t.Errorf("expected no polestar field, got %v", n)
	}
}

func TestNewPolestarField(t *testing.T) {
	c, _ := makeCore(1)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	p := reactable.NewPolestarField(c, 30)
	fields := polestarFields(c)
	if len(fields) != 1 || fields[0] != p {
		t.Fatalf("expected the new field to be the only polestar field, got %v", fields)
	}
	if r := polestarRadius(t, p); r != 30 {
		t.Errorf("expected radius 30, got %v", r)
	}
	p.Duration = 10
	for range 10 {
		advanceCoreFrame(c)
	}
	if n := len(polestarFields(c)); n != 0 {
		t.Errorf("expected the field to expire after its duration, got %v fields", n)
	}
}
