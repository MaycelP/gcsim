package escoffier

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func TestHasArkhe(t *testing.T) {
	testhelper.RegisterTestWeapon()
	c, err := core.New(core.Opt{Seed: 1})
	if err != nil {
		t.Fatalf("error creating core: %v", err)
	}
	idx, err := c.AddChar(testhelper.DefaultProfile(keys.Escoffier, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	if !c.Player.ByIndex(idx).HasArkhe {
		t.Error("expected escoffier to have an arkhe (Ousia)")
	}
}
