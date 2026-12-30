package parser

import (
	"fmt"
	"strings"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/gcs/ast"
)

// parses a character with the same +params on its char, weapon and set lines
func parseParams(char, weapon, set string) (*info.ActionList, error) {
	cfg := fmt.Sprintf(`kazuha char lvl=90/90 cons=0 talent=9,9,9 +params=[%v];
kazuha add weapon="favoniussword" refine=1 lvl=90/90 +params=[%v];
kazuha add set="viridescentvenerer" count=4 +params=[%v];
kazuha add stats hp=4780 atk=311;
active kazuha;
target lvl=100 resist=0.1;
`, char, weapon, set)
	res, _, err := New(ast.NewFile(), cfg).Parse()
	return res, err
}

func TestParamsWholeNumber(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		{"40", 40},
		{"40.0", 40},
		{"0.0", 0},
		{"-1", -1},
		{"-3.0", -3},
		{"80/2.0", 40},
		{"true", 1},
	}
	for _, test := range tests {
		s := "start_energy=" + test.input
		res, err := parseParams(s, s, s)
		if err != nil {
			t.Errorf("%v: %v", test.input, err)
			continue
		}
		c := res.Characters[0]
		if v := c.Params["start_energy"]; v != test.expected {
			t.Errorf("%v: expected char param %v, got %v", test.input, test.expected, v)
		}
		if v := c.Weapon.Params["start_energy"]; v != test.expected {
			t.Errorf("%v: expected weapon param %v, got %v", test.input, test.expected, v)
		}
		if v := c.SetParams[keys.ViridescentVenerer]["start_energy"]; v != test.expected {
			t.Errorf("%v: expected set param %v, got %v", test.input, test.expected, v)
		}
	}
}

func TestParamsFractionIsError(t *testing.T) {
	const ok = "a=1"
	for _, input := range []string{"40.5", "0.5", "-0.5"} {
		s := "start_energy=" + input
		for _, lines := range [][3]string{{s, ok, ok}, {ok, s, ok}, {ok, ok, s}} {
			_, err := parseParams(lines[0], lines[1], lines[2])
			if err == nil {
				t.Errorf("%v: expected an error for %v", input, lines)
				continue
			}
			if !strings.Contains(err.Error(), "start_energy") {
				t.Errorf("%v: error does not name the param: %v", input, err)
			}
		}
	}
}
