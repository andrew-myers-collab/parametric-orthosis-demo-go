package main

import (
	"sort"
	"strconv"
)

// Num is a parameter number. Float records how the original stores it:
// true for a decimal value such as 3.0, false for a whole-number value such as 170.
// The flag only changes how the value is written to the preset files and error text.
type Num struct {
	V     float64
	Float bool
}

// I and F make whole-number and decimal parameter values.
func I(v int) Num            { return Num{V: float64(v)} }
func F(v float64) Num        { return Num{V: v, Float: true} }
func (n Num) String() string { return pyRepr(n) }

// Set is one raw parameter set: name -> Num, string, bool or nil.
// Raw sets can hold wrong types, so validation can report them.
type Set map[string]any

// NamedSet keeps the name of a set. Slices of NamedSet keep the order of the original.
type NamedSet struct {
	Name string
	Set  Set
}

// rangeRule is the allowed range of one numeric parameter. Lengths in mm, angles in degrees.
type rangeRule struct {
	Name     string
	Lo, Hi   int
	WholeNum bool
}

var ranges = []rangeRule{
	{"foot_length", 120, 320, false},
	{"forefoot_width", 50, 120, false},
	{"heel_width", 40, 90, false},
	{"ankle_width", 40, 100, false},
	{"calf_circumference", 150, 450, false},
	{"shell_height", 120, 450, false},
	{"wall_thickness", 2, 6, false},
	{"trimline_height", 10, 60, false},
	{"strap_slot_count", 0, 4, true},
	{"strap_slot_width", 15, 50, false},
	{"ankle_angle", -15, 15, false},
	{"rim_flare", 0, 10, false},
	{"edge_radius", 0, 10, false},
	{"vent_rows", 0, 4, true},
	{"vent_cols", 0, 4, true},
	{"vent_diameter", 4, 12, false},
	{"plate_end_wall", 0, 10, false},
	{"rim_round", 0, 3, false},
	{"strap_slot_offset", -10, 10, false},
}

// optionalNames can be left out of a set. Their default is 0, which gives the old shape.
var optionalNames = []string{"plate_end_wall", "rim_round", "strap_slot_offset"}

// choiceRule lists the allowed text values of a parameter. The first value is the default.
type choiceRule struct {
	Name    string
	Options []string
}

var choices = []choiceRule{
	{"side", []string{"right", "left"}},
	{"foot_plate", []string{"full", "three_quarter"}},
}

// paramNames returns all parameter names in report order: ranges, then choices.
func paramNames() []string {
	names := make([]string, 0, len(ranges)+len(choices))
	for _, r := range ranges {
		names = append(names, r.Name)
	}
	for _, c := range choices {
		names = append(names, c.Name)
	}
	return names
}

func isKnown(name string) bool {
	for _, n := range paramNames() {
		if n == name {
			return true
		}
	}
	return false
}

// withDefaults returns a copy of s with the optional parameters filled in.
func withDefaults(s Set) Set {
	out := Set{}
	for _, n := range optionalNames {
		out[n] = I(0)
	}
	for k, v := range s {
		out[k] = v
	}
	return out
}

// copySet returns a copy of s with the given changes.
func copySet(s Set, changes Set) Set {
	out := Set{}
	for k, v := range s {
		out[k] = v
	}
	for k, v := range changes {
		out[k] = v
	}
	return out
}

// orderedKeys returns the keys of s: known names in report order, then unknown names sorted.
func orderedKeys(s Set) []string {
	var keys, extra []string
	for _, n := range paramNames() {
		if _, ok := s[n]; ok {
			keys = append(keys, n)
		}
	}
	for k := range s {
		if !isKnown(k) {
			extra = append(extra, k)
		}
	}
	sort.Strings(extra)
	return append(keys, extra...)
}

// Three synthetic sizes. Not taken from any person.
var presets = []NamedSet{
	{"DEMO-S", Set{
		"foot_length": I(170), "forefoot_width": I(66), "heel_width": I(46),
		"ankle_width": I(48), "calf_circumference": I(220), "shell_height": I(200),
		"wall_thickness": F(3.0), "trimline_height": I(20),
		"strap_slot_count": I(1), "strap_slot_width": I(25),
		"ankle_angle": I(0), "rim_flare": I(3), "edge_radius": I(4),
		"vent_rows": I(2), "vent_cols": I(1), "vent_diameter": I(6),
		"side": "left", "foot_plate": "three_quarter",
	}},
	{"DEMO-M", Set{
		"foot_length": I(240), "forefoot_width": I(90), "heel_width": I(62),
		"ankle_width": I(66), "calf_circumference": I(340), "shell_height": I(320),
		"wall_thickness": F(3.5), "trimline_height": I(30),
		"strap_slot_count": I(2), "strap_slot_width": I(30),
		"ankle_angle": I(0), "rim_flare": I(4), "edge_radius": I(5),
		"vent_rows": I(3), "vent_cols": I(2), "vent_diameter": I(8),
		"side": "right", "foot_plate": "full",
	}},
	{"DEMO-L", Set{
		"foot_length": I(290), "forefoot_width": I(108), "heel_width": I(74),
		"ankle_width": I(80), "calf_circumference": I(410), "shell_height": I(390),
		"wall_thickness": F(4.5), "trimline_height": I(40),
		"strap_slot_count": I(3), "strap_slot_width": I(38),
		"ankle_angle": I(5), "rim_flare": I(5), "edge_radius": I(6),
		"vent_rows": I(4), "vent_cols": I(2), "vent_diameter": I(10),
		"side": "right", "foot_plate": "full",
	}},
}

const sweepBase = "DEMO-M"

// sweepSteps change one parameter of the base preset at a time.
var sweepSteps = []struct {
	Name   string
	Values []any
}{
	{"ankle_angle", []any{I(-10), I(10)}},
	{"rim_flare", []any{I(0), I(8)}},
	{"vent_rows", []any{I(0), I(4)}},
	{"foot_plate", []any{"three_quarter"}},
	{"side", []any{"left"}},
}

// materials holds typical handbook densities in g/cm3 for generic polymers.
var materials = map[string]float64{"PP": 0.90, "PA12": 1.01, "PLA": 1.24, "PETG": 1.27}

// materialNames returns the material names sorted, as the command line lists them.
func materialNames() []string {
	names := make([]string, 0, len(materials))
	for n := range materials {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// Size table: foot lengths 160 to 280 mm and fixed width ratios.
// These are demo round numbers, not anthropometric data.
var sizeLengths = []int{160, 180, 200, 220, 240, 260, 280}

var sizeRatios = []struct {
	Name  string
	Ratio float64
}{
	{"forefoot_width", 0.375}, {"heel_width", 0.26}, {"ankle_width", 0.275},
}

func findSet(sets []NamedSet, name string) (Set, bool) {
	for _, ns := range sets {
		if ns.Name == name {
			return ns.Set, true
		}
	}
	return nil, false
}

func presetSet(name string) Set {
	s, _ := findSet(presets, name)
	return s
}

// sweepSets returns the sweep gallery sets. The base set comes first.
func sweepSets() []NamedSet {
	base := presetSet(sweepBase)
	sets := []NamedSet{{"SWEEP-base", copySet(base, nil)}}
	for _, step := range sweepSteps {
		for _, v := range step.Values {
			label := sweepLabel(v)
			sets = append(sets, NamedSet{"SWEEP-" + step.Name + "-" + label, copySet(base, Set{step.Name: v})})
		}
	}
	return sets
}

// sweepLabel writes a value for a set name; a minus sign becomes "m".
func sweepLabel(v any) string {
	var s string
	switch x := v.(type) {
	case Num:
		s = pyRepr(x)
	case string:
		s = x
	}
	out := []rune{}
	for _, r := range s {
		if r == '-' {
			out = append(out, 'm')
		} else {
			out = append(out, r)
		}
	}
	return string(out)
}

// sizeFailure is a size set that did not pass validation.
type sizeFailure struct {
	Name   string
	Errors []string
}

// sizeTable returns the valid size sets and the sets that failed validation.
// Other values come from the base preset.
func sizeTable() ([]NamedSet, []sizeFailure) {
	base := presetSet(sweepBase)
	var valid []NamedSet
	var failed []sizeFailure
	for _, length := range sizeLengths {
		changes := Set{"foot_length": I(length)}
		for _, r := range sizeRatios {
			changes[r.Name] = F(round1(r.Ratio * float64(length)))
		}
		s := copySet(base, changes)
		name := "SIZE-" + strconv.Itoa(length)
		if errs := Validate(s); len(errs) > 0 {
			failed = append(failed, sizeFailure{name, errs})
		} else {
			valid = append(valid, NamedSet{name, s})
		}
	}
	return valid, failed
}

// allSets returns the presets, the sweep sets and the valid size sets.
func allSets() []NamedSet {
	sizes, _ := sizeTable()
	out := append([]NamedSet{}, presets...)
	out = append(out, sweepSets()...)
	return append(out, sizes...)
}
