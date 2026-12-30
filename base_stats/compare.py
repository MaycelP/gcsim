#!/usr/bin/env python3
"""Check gcsim's base stats against the game's data tables.

    python compare.py <dump.json> <datamine folder>

<dump.json> is the output of the basestats tool (main.go next to this file).
<datamine folder> holds ExcelBinOutput/ with the six tables listed in TABLES.

For every character and weapon in the dump, at every level of every ascension
phase, the engine's values must equal the values computed from the game data:

- character: base HP / ATK / DEF = the avatar's base value x its growth curve
  at that level, plus the ascension phase's bonuses; CRIT Rate, CRIT DMG,
  Energy Recharge and Elemental Mastery from the avatar row plus the phase.
- weapon: every weapon property = its initial value x its curve at that level,
  plus the phase's bonus.
- the engine's level caps must be the data's, and the engine must cover exactly
  the same levels (characters to level 100, weapons to their last cap).

Only floating-point noise is allowed (relative and absolute 1e-9).
Exit: 0 ALL PASS; 1 a FAIL or an ERROR; 2 nothing was checked.
Standard library only.
"""
import json
import sys
from pathlib import Path

REL_TOL = 1e-9
ABS_TOL = 1e-9
DUMP_SCHEMA = 1
CHAR_TOP_LEVEL = 100  # the engine's character curves stop at 100
EXIT_PASS, EXIT_FAIL, EXIT_NOTHING = 0, 1, 2

TABLES = ("AvatarExcelConfigData", "AvatarCurveExcelConfigData", "AvatarPromoteExcelConfigData",
          "WeaponExcelConfigData", "WeaponCurveExcelConfigData", "WeaponPromoteExcelConfigData")

# Some versions of the data mirror write a column under an obfuscated name.
# Elemental Mastery in the avatar table: 7.2.0 and 7.3.0 spellings.
AVATAR_ALIASES = {"AOBCHLDFLOD": "elementMastery", "CGFALOILBML": "elementMastery"}

# Data property -> the engine's stat name (attributes.StatTypeString).
STAT_NAME = {
    "FIGHT_PROP_BASE_HP": "base_hp", "FIGHT_PROP_HP": "hp", "FIGHT_PROP_HP_PERCENT": "hp%",
    "FIGHT_PROP_BASE_ATTACK": "base_atk", "FIGHT_PROP_ATTACK": "atk",
    "FIGHT_PROP_ATTACK_PERCENT": "atk%", "FIGHT_PROP_BASE_DEFENSE": "base_def",
    "FIGHT_PROP_DEFENSE": "def", "FIGHT_PROP_DEFENSE_PERCENT": "def%",
    "FIGHT_PROP_CRITICAL": "cr", "FIGHT_PROP_CRITICAL_HURT": "cd",
    "FIGHT_PROP_CHARGE_EFFICIENCY": "er", "FIGHT_PROP_HEAL_ADD": "heal",
    "FIGHT_PROP_ELEMENT_MASTERY": "em", "FIGHT_PROP_PHYSICAL_ADD_HURT": "phys%",
    "FIGHT_PROP_FIRE_ADD_HURT": "pyro%", "FIGHT_PROP_ELEC_ADD_HURT": "electro%",
    "FIGHT_PROP_WATER_ADD_HURT": "hydro%", "FIGHT_PROP_GRASS_ADD_HURT": "dendro%",
    "FIGHT_PROP_WIND_ADD_HURT": "anemo%", "FIGHT_PROP_ROCK_ADD_HURT": "geo%",
    "FIGHT_PROP_ICE_ADD_HURT": "cryo%",
}
# Avatar-row fields that are stats in their own right (not grown by a curve).
AVATAR_FLAT = {"critical": "cr", "criticalHurt": "cd", "chargeEfficiency": "er",
               "elementMastery": "em"}


class CheckError(RuntimeError):
    """An input is missing, or holds something this check does not model."""


def read_json(path):
    if not path.is_file():
        raise CheckError(f"missing input file: {path}")
    try:
        return json.loads(path.read_text(encoding="utf-8"))
    except ValueError as e:
        raise CheckError(f"cannot read {path}: {e}") from e


def stat(prop):
    if prop not in STAT_NAME:
        raise CheckError(f"data property {prop} has no engine stat")
    return STAT_NAME[prop]


def curves(rows):
    """curve type -> level -> multiplier. Any arithmetic other than a
    multiplication is refused, not guessed."""
    out = {}
    for r in rows:
        for c in r.get("curveInfos", []):
            if c.get("arith") != "ARITH_MULTI":
                raise CheckError(f"curve {c.get('type')} level {r.get('level')} uses "
                                 f"{c.get('arith')!r}, not ARITH_MULTI")
            out.setdefault(c["type"], {})[int(r["level"])] = float(c.get("value", 0))
    return out


def promotions(rows, key):
    """promote id -> its rows, ascension phase 0 first."""
    out = {}
    for r in rows:
        if key in r:
            out.setdefault(r[key], []).append(r)
    return {k: sorted(v, key=lambda r: r.get("promoteLevel", 0)) for k, v in out.items()}


def level_grid(caps, top):
    """Every (level, max level) the game allows: phase i spans the previous cap
    (1 for phase 0) to its own cap; past the last cap (up to `top`) the max
    level is the level itself."""
    out, lo = [], 1
    for m in caps:
        out += [(lvl, m) for lvl in range(lo, m + 1)]
        lo = m
    if caps:
        out += [(lvl, lvl) for lvl in range(caps[-1] + 1, top + 1)]
    return out


def phase_for(phases, max_level):
    caps = [int(p.get("unlockMaxLevel", 0)) for p in phases]
    if max_level in caps:
        return phases[caps.index(max_level)]
    if caps and max_level > caps[-1]:
        return phases[-1]
    raise CheckError(f"max level {max_level} is not an ascension cap {caps}")


def add_props(out, phase):
    for p in phase.get("addProps", []):
        if "propType" in p and p.get("value"):
            name = stat(p["propType"])
            out[name] = out.get(name, 0.0) + float(p["value"])


class Expected:
    """Base stats computed straight from the data tables."""

    def __init__(self, folder):
        base = folder / "ExcelBinOutput"
        t = {name: read_json(base / f"{name}.json") for name in TABLES}
        avatars = [{AVATAR_ALIASES.get(k, k): v for k, v in r.items()}
                   for r in t["AvatarExcelConfigData"]]
        self.avatars = {r["id"]: r for r in avatars if "id" in r}
        self.weapons = {r["id"]: r for r in t["WeaponExcelConfigData"] if "id" in r}
        self.avatar_curves = curves(t["AvatarCurveExcelConfigData"])
        self.weapon_curves = curves(t["WeaponCurveExcelConfigData"])
        self.avatar_promos = promotions(t["AvatarPromoteExcelConfigData"], "avatarPromoteId")
        self.weapon_promos = promotions(t["WeaponPromoteExcelConfigData"], "weaponPromoteId")

    @staticmethod
    def curve(table, kind, level):
        if kind not in table or level not in table[kind]:
            raise CheckError(f"the data has no {kind} value at level {level}")
        return table[kind][level]

    def character_phases(self, avatar_id):
        a = self.avatars.get(avatar_id)
        if a is None:
            raise CheckError(f"the data has no avatar {avatar_id}")
        promos = self.avatar_promos.get(a.get("avatarPromoteId"))
        if not promos:
            raise CheckError(f"avatar {avatar_id} has no promotion rows")
        return promos

    def character(self, avatar_id, level, max_level):
        a = self.avatars[avatar_id]
        base = {"FIGHT_PROP_BASE_HP": a.get("hpBase", 0.0),
                "FIGHT_PROP_BASE_ATTACK": a.get("attackBase", 0.0),
                "FIGHT_PROP_BASE_DEFENSE": a.get("defenseBase", 0.0)}
        out = {}
        for grow in a.get("propGrowCurves", []):
            prop = grow["type"]
            if prop not in base:
                raise CheckError(f"avatar {avatar_id} grows {prop}, which this check does not model")
            out[stat(prop)] = float(base[prop]) * self.curve(
                self.avatar_curves, grow["growCurve"], level)
        for fld, name in AVATAR_FLAT.items():
            if a.get(fld):
                out[name] = out.get(name, 0.0) + float(a[fld])
        add_props(out, phase_for(self.character_phases(avatar_id), max_level))
        return out

    def weapon_phases(self, weapon_id):
        w = self.weapons.get(weapon_id)
        if w is None:
            raise CheckError(f"the data has no weapon {weapon_id}")
        promos = self.weapon_promos.get(w.get("weaponPromoteId"))
        if not promos:
            raise CheckError(f"weapon {weapon_id} has no promotion rows")
        return promos

    def weapon(self, weapon_id, level, max_level):
        w = self.weapons[weapon_id]
        out = {}
        for prop in w.get("weaponProp", []):
            if not prop.get("propType") or not prop.get("initValue"):
                continue  # an empty slot (no secondary stat)
            name = stat(prop["propType"])
            out[name] = out.get(name, 0.0) + float(prop["initValue"]) * self.curve(
                self.weapon_curves, prop["type"], level)
        add_props(out, phase_for(self.weapon_phases(weapon_id), max_level))
        return out


def close(a, b):
    return abs(a - b) <= max(ABS_TOL, REL_TOL * max(abs(a), abs(b)))


def compare_row(engine, expected):
    """(mismatch descriptions, worst relative difference) for one row."""
    bad, worst = [], 0.0
    for name in sorted(set(engine) | set(expected)):
        e, x = float(engine.get(name, 0.0)), float(expected.get(name, 0.0))
        if x or e:
            worst = max(worst, abs(e - x) / max(abs(x), abs(e)))
        if not close(e, x):
            bad.append(f"{name} engine {e:.9g} data {x:.9g}")
    return bad, worst


def check_entry(kind, entry, phases_fn, value_fn, top):
    res = {"kind": kind, "key": entry.get("key", "?"), "id": int(entry.get("id", 0)),
           "rows": 0, "worst": 0.0, "mismatches": [], "error": ""}
    bad_list = res["mismatches"]
    try:
        phases = phases_fn(res["id"])
        caps = [int(p.get("unlockMaxLevel", 0)) for p in phases]
        engine_caps = [int(x) for x in entry.get("promo_max_levels", [])]
        if engine_caps != caps:
            bad_list.append(f"ascension caps: engine {engine_caps} data {caps}")
        grid = level_grid(caps, top if top is not None else (caps[-1] if caps else 0))
        rows = {(int(r["level"]), int(r["max_level"])): r.get("stats", {})
                for r in entry.get("rows", [])}
        missing = [p for p in grid if p not in rows]
        extra = [p for p in rows if p not in set(grid)]
        if missing:
            bad_list.append(f"engine lacks {len(missing)} level(s), e.g. "
                            + ", ".join(f"{a}/{b}" for a, b in missing[:3]))
        if extra:
            bad_list.append(f"engine has {len(extra)} level(s) the game does not, e.g. "
                            + ", ".join(f"{a}/{b}" for a, b in extra[:3]))
        for lvl, mx in grid:
            if (lvl, mx) not in rows:
                continue
            bad, worst = compare_row(rows[(lvl, mx)], value_fn(res["id"], lvl, mx))
            res["rows"] += 1
            res["worst"] = max(res["worst"], worst)
            bad_list.extend(f"Lv{lvl}/{mx}: {b}" for b in bad)
    except CheckError as e:
        res["error"] = str(e)
    return res


def status(res):
    return "ERROR" if res["error"] else ("FAIL" if res["mismatches"] else "PASS")


def run(dump_path, folder):
    dump = read_json(dump_path)
    if dump.get("schema") != DUMP_SCHEMA:
        raise CheckError(f"dump schema {dump.get('schema')!r}, expected {DUMP_SCHEMA}")
    exp = Expected(folder)
    results = [check_entry("character", e, exp.character_phases, exp.character, CHAR_TOP_LEVEL)
               for e in dump.get("characters") or []]
    results += [check_entry("weapon", e, exp.weapon_phases, exp.weapon, None)
                for e in dump.get("weapons") or []]

    print(f"engine commit {dump.get('revision') or 'unknown'}"
          f"{' (working tree had uncommitted or new files)' if dump.get('modified') else ''}")
    print(f"data folder {folder.name}")
    kinds_missing = []
    for kind in ("character", "weapon"):
        rs = [r for r in results if r["kind"] == kind]
        if not rs:
            kinds_missing.append(kind)
        passed = sum(status(r) == "PASS" for r in rs)
        rows = sum(r["rows"] for r in rs)
        worst = max((r["worst"] for r in rs), default=0.0)
        print(f"{kind}s: {len(rs)} checked, {rows} level rows, {passed} PASS, "
              f"{len(rs) - passed} not; worst relative difference {worst:.2g}")
    bad = [r for r in results if status(r) != "PASS"]
    for r in bad:
        print(f"  {status(r)} {r['kind']} {r['key']} (id {r['id']})")
        if r["error"]:
            print(f"      {r['error']}")
        for m in r["mismatches"][:6]:
            print(f"      {m}")
        if len(r["mismatches"]) > 6:
            print(f"      ... {len(r['mismatches']) - 6} more")
    if bad:
        print(f"FAIL: {len(bad)} not passing")
        return EXIT_FAIL
    if kinds_missing:
        missing = " or ".join(k + "s" for k in kinds_missing)
        print(f"NOTHING CHECKED: the dump holds no {missing}")
        return EXIT_NOTHING
    print("ALL PASS")
    return EXIT_PASS


def main(argv):
    if len(argv) != 2:
        print(__doc__)
        return EXIT_NOTHING
    try:
        return run(Path(argv[0]), Path(argv[1]))
    except CheckError as e:
        print(f"ERROR: {e}")
        return EXIT_FAIL


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
