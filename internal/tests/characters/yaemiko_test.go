package characters

import (
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/yaemiko"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

const yaeOldestTotemStatus = "yae_oldest_totem_expiry"

// After a 4th cast replaces the oldest sakura, "yae_oldest_totem_expiry" must run out
// when the next-oldest sakura does.
func TestYaeOldestTotemStatusAfterReplacement(t *testing.T) {
	c, trg := makeCore(1)
	idx, err := c.AddChar(testhelper.DefaultProfile(keys.YaeMiko, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	advanceCoreFrame(c)
	yae := c.Player.ByIndex(idx)

	// the first is placed alone, so the status equals its remaining lifetime
	execWhenReady(t, c, action.ActionSkill, keys.YaeMiko, nil)
	for yae.Tag("totems") != 1 {
		advanceCoreFrame(c)
	}
	lifetime := c.Status.Duration(yaeOldestTotemStatus)
	if lifetime <= 0 {
		t.Fatalf("expected the oldest totem status after the first cast, got %v", lifetime)
	}
	for range 50 {
		advanceCoreFrame(c)
	}
	execWhenReady(t, c, action.ActionSkill, keys.YaeMiko, nil)
	for yae.Tag("totems") != 2 {
		advanceCoreFrame(c)
	}
	second := c.F
	execWhenReady(t, c, action.ActionSkill, keys.YaeMiko, nil)
	for yae.Tag("totems") != 3 {
		advanceCoreFrame(c)
	}
	// let a skill charge come back
	for range 300 {
		advanceCoreFrame(c)
	}

	// the count stays at 3, so wait for the status to be rewritten
	prev := c.Status.Duration(yaeOldestTotemStatus)
	execWhenReady(t, c, action.ActionSkill, keys.YaeMiko, nil)
	replaced := false
	for range 100 {
		advanceCoreFrame(c)
		cur := c.Status.Duration(yaeOldestTotemStatus)
		if cur > prev {
			replaced = true
			break
		}
		prev = cur
	}
	if !replaced {
		t.Fatal("expected the 4th cast to replace the oldest sakura")
	}
	if n := yae.Tag("totems"); n != 3 {
		t.Fatalf("expected 3 sakura after the 4th cast, got %v", n)
	}

	got := c.Status.Duration(yaeOldestTotemStatus)
	want := second + lifetime - c.F
	if got != want {
		t.Errorf("oldest totem status: expected %v frames left (second sakura placed at %v, lifetime %v, now %v), got %v", want, second, lifetime, c.F, got)
	}

	// and the sakura count drops exactly when the status runs out
	for range got - 1 {
		advanceCoreFrame(c)
	}
	if n := yae.Tag("totems"); n != 3 {
		t.Fatalf("expected 3 sakura one frame before the status runs out, got %v", n)
	}
	advanceCoreFrame(c)
	if n := yae.Tag("totems"); n != 2 {
		t.Errorf("expected the oldest sakura to expire when the status runs out, got %v sakura", n)
	}
}
