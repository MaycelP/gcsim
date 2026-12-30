package characters

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"

	_ "github.com/genshinsim/gcsim/internal/characters/mona"
)

// Mona C6: the first Illusory Torrent of a fight grants stacks, with and without Hexerei.
func TestMonaC6StacksOnFirstDash(t *testing.T) {
	cases := []struct {
		name    string
		hexerei int
	}{
		{"not hexerei", 0},
		{"hexerei", 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, trg := makeCore(1)
			prof := testhelper.DefaultProfile(keys.Mona, testhelper.TestWeaponKey)
			prof.Base.Cons = 6
			prof.Params["hexerei"] = tc.hexerei
			idx, err := c.AddChar(prof)
			if err != nil {
				t.Fatalf("error adding char: %v", err)
			}
			c.Player.SetActive(idx)
			if err := c.Init(); err != nil {
				t.Fatalf("error initializing core: %v", err)
			}
			c.Combat.DefaultTarget = trg[0].Key()
			advanceCoreFrame(c)

			// stay in Illusory Torrent for 200 more frames
			if err := c.Player.Exec(action.ActionDash, keys.Mona, map[string]int{"f": 200}); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			for range 190 {
				advanceCoreFrame(c)
			}

			v, err := c.Player.ByIndex(idx).Condition([]string{"c6-stacks"})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			// 3 stacks after 3s in Illusory Torrent
			if v.(int) != 3 {
				t.Errorf("expected 3 C6 stacks after 3s of the first Illusory Torrent, got %v", v)
			}
		})
	}
}
