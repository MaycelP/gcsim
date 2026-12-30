package shield

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/attributes"
)

// The 150% absorption rule belongs to Geo shields, not incoming Geo DMG; other elemental
// shields get 250% only against their own element.
func TestTmplOnDamageAbsorption(t *testing.T) {
	tests := []struct {
		name   string
		shield attributes.Element
		dmg    attributes.Element
		wantHP float64 // 1000 HP shield after a 300 dmg hit
	}{
		{"geo shield vs pyro", attributes.Geo, attributes.Pyro, 800},
		{"geo shield vs physical", attributes.Geo, attributes.Physical, 800},
		{"geo shield vs geo", attributes.Geo, attributes.Geo, 800},
		{"cryo shield vs geo", attributes.Cryo, attributes.Geo, 700},
		{"cryo shield vs cryo", attributes.Cryo, attributes.Cryo, 880},
		{"cryo shield vs pyro", attributes.Cryo, attributes.Pyro, 700},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := &Tmpl{Ele: tc.shield, HP: 1000}
			taken, ok := s.OnDamage(300, tc.dmg, 0)
			if taken != 0 || !ok {
				t.Errorf("expecting the shield to absorb the whole hit and survive, got taken %v, alive %v", taken, ok)
			}
			if math.Abs(s.HP-tc.wantHP) > 1e-9 {
				t.Errorf("expecting shield hp %v after the hit, got %v", tc.wantHP, s.HP)
			}
		})
	}
}

// OnDamage must break the shield at exactly the strength ShieldStrength reports.
func TestTmplOnDamageMatchesShieldStrength(t *testing.T) {
	eles := []attributes.Element{attributes.Geo, attributes.Cryo, attributes.Pyro, attributes.Physical}
	for _, shd := range eles {
		for _, dmg := range eles {
			strength := (&Tmpl{Ele: shd, HP: 1000}).ShieldStrength(dmg, 0.2)
			s := &Tmpl{Ele: shd, HP: 1000}
			taken, _ := s.OnDamage(strength+100, dmg, 0.2)
			if math.Abs(taken-100) > 1e-9 {
				t.Errorf("%v shield vs %v dmg: strength %v, expecting 100 dmg to leak, got %v", shd, dmg, strength, taken)
			}
		}
	}
}
