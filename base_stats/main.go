// Command basestats prints the engine's own base stats: every character and
// weapon in the catalog, at every level of every ascension phase the catalog
// defines, computed by the same functions a simulation calls
// (character.AvatarBaseStat and character.WeaponBaseStat,
// pkg/core/player/character/basestat.go).
//
// It is a standalone tool and edits no existing file. compare.py checks its
// output against the game's data tables.
//
// Usage: basestats [-o file]   (JSON on stdout by default)
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"runtime/debug"
	"sort"

	"github.com/genshinsim/gcsim/pkg/catalog"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/model"
)

const (
	schema = 1
	// Character growth curves stop at level 100; AvatarBaseStat clamps there.
	charTopLevel = 100
)

// Row is one (level, max level) point. Stats holds every non-zero entry of
// the engine's stat vector, keyed by attributes.StatTypeString ("n/a" is a
// promotion property the engine could not map).
type Row struct {
	Level    int                `json:"level"`
	MaxLevel int                `json:"max_level"`
	Stats    map[string]float64 `json:"stats"`
}

type Entry struct {
	Key       string `json:"key"`
	ID        uint32 `json:"id"`
	SubID     uint32 `json:"sub_id,omitempty"`
	MaxLevels []int  `json:"promo_max_levels"`
	Rows      []Row  `json:"rows"`
}

type Dump struct {
	Schema     int     `json:"schema"`
	Revision   string  `json:"revision"`
	Modified   bool    `json:"modified"`
	Characters []Entry `json:"characters"`
	Weapons    []Entry `json:"weapons"`
}

// grid lists every (level, max level) pair the promotion table defines.
// Phase i covers levels from the previous phase's cap (1 for phase 0) up to
// its own cap. Past the last cap (characters only, up to top) the max level
// equals the level.
func grid(maxLevels []int, top int) [][2]int {
	var out [][2]int
	lo := 1
	for _, m := range maxLevels {
		for l := lo; l <= m; l++ {
			out = append(out, [2]int{l, m})
		}
		lo = m
	}
	if n := len(maxLevels); n > 0 {
		for l := maxLevels[n-1] + 1; l <= top; l++ {
			out = append(out, [2]int{l, l})
		}
	}
	return out
}

func promoLevels(p []*model.PromotionData) []int {
	out := make([]int, 0, len(p))
	for _, v := range p {
		out = append(out, int(v.MaxLevel))
	}
	return out
}

func statMap(v []float64) map[string]float64 {
	m := make(map[string]float64)
	for i, x := range v {
		if x != 0 {
			m[attributes.StatTypeString[i]] = x
		}
	}
	return m
}

func characters() ([]Entry, error) {
	var out []Entry
	for _, data := range catalog.CharacterMap {
		if data.Stats == nil {
			return nil, fmt.Errorf("character %v has no stats", data.Key)
		}
		e := Entry{Key: data.Key, ID: data.Id, SubID: data.SubId, MaxLevels: promoLevels(data.Stats.PromoData)}
		for _, p := range grid(e.MaxLevels, charTopLevel) {
			res, err := character.AvatarBaseStat(info.CharacterBase{Level: p[0], MaxLevel: p[1]}, data)
			if err != nil {
				return nil, fmt.Errorf("character %v level %d/%d: %w", data.Key, p[0], p[1], err)
			}
			e.Rows = append(e.Rows, Row{Level: p[0], MaxLevel: p[1], Stats: statMap(res)})
		}
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out, nil
}

func weapons() ([]Entry, error) {
	var out []Entry
	for _, data := range catalog.WeaponMap {
		if data.BaseStats == nil {
			return nil, fmt.Errorf("weapon %v has no stats", data.Key)
		}
		e := Entry{Key: data.Key, ID: data.Id, MaxLevels: promoLevels(data.BaseStats.PromoData)}
		// A weapon stops at its last cap (70 for 1-2 stars, 90 otherwise).
		for _, p := range grid(e.MaxLevels, 0) {
			res, err := character.WeaponBaseStat(info.WeaponProfile{Level: p[0], MaxLevel: p[1]}, data)
			if err != nil {
				return nil, fmt.Errorf("weapon %v level %d/%d: %w", data.Key, p[0], p[1], err)
			}
			e.Rows = append(e.Rows, Row{Level: p[0], MaxLevel: p[1], Stats: statMap(res)})
		}
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out, nil
}

func build() (*Dump, error) {
	d := &Dump{Schema: schema}
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, s := range bi.Settings {
			switch s.Key {
			case "vcs.revision":
				d.Revision = s.Value
			case "vcs.modified":
				d.Modified = s.Value == "true"
			}
		}
	}
	var err error
	if d.Characters, err = characters(); err != nil {
		return nil, err
	}
	if d.Weapons, err = weapons(); err != nil {
		return nil, err
	}
	return d, nil
}

func main() {
	out := flag.String("o", "", "write the JSON here instead of stdout")
	flag.Parse()
	d, err := build()
	if err != nil {
		fmt.Fprintln(os.Stderr, "basestats:", err)
		os.Exit(1)
	}
	b, err := json.Marshal(d)
	if err != nil {
		fmt.Fprintln(os.Stderr, "basestats:", err)
		os.Exit(1)
	}
	if *out == "" {
		os.Stdout.Write(b)
		return
	}
	if err := os.WriteFile(*out, b, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "basestats:", err)
		os.Exit(1)
	}
}
